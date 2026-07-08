package service

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type AlistClient struct {
	BaseURL      string
	Token        string
	HTTPClient   *http.Client // For API calls (short timeout)
	StreamClient *http.Client // For file downloads/streaming (no timeout)

	// File list cache
	cacheMu sync.RWMutex
	cache   map[string]*cacheEntry

	// Download URL cache (sign tokens are valid for ~20min)
	dlCacheMu sync.RWMutex
	dlCache   map[string]*dlCacheEntry

	// Singleflight: deduplicate concurrent identical requests
	sfMu sync.Mutex
	sf   map[string]*sfCall
}

type cacheEntry struct {
	data      *AlistFileList
	etag      string
	expiresAt time.Time
}

type dlCacheEntry struct {
	url       string
	expiresAt time.Time
}

type sfCall struct {
	wg  sync.WaitGroup
	val interface{}
	err error
}

const (
	cacheTTL     = 60 * time.Second  // File list cache: 60s (was 30s)
	dlCacheTTL   = 5 * time.Minute   // Download URL cache: 5min (sign valid ~20min)
)

func NewAlistClient(baseURL, token string) *AlistClient {
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        200,
		MaxIdleConnsPerHost: 50,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
		// Write buffer for faster request sending
		WriteBufferSize: 64 * 1024,
		ReadBufferSize:  64 * 1024,
	}
	// Stream transport: larger buffers for file transfers
	streamTransport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 120 * time.Second,
		}).DialContext,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     120 * time.Second,
		DisableCompression:  true, // Skip gzip for raw file streaming
		WriteBufferSize:     256 * 1024,
		ReadBufferSize:      256 * 1024,
	}
	return &AlistClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTPClient: &http.Client{
			Timeout:   30 * time.Second,
			Transport: transport,
		},
		StreamClient: &http.Client{
			Timeout:   0, // No timeout for streaming — large files and video can take hours
			Transport: streamTransport,
		},
		cache:   make(map[string]*cacheEntry),
		dlCache: make(map[string]*dlCacheEntry),
		sf:      make(map[string]*sfCall),
	}
}

// Login authenticates with Alist and returns the JWT token.
func (c *AlistClient) Login(username, password string) (string, error) {
	body := fmt.Sprintf(`{"username":%q,"password":%q}`, username, password)
	data, err := c.doRequestNoAuth("POST", "/api/auth/login", strings.NewReader(body))
	if err != nil {
		return "", err
	}

	var resp struct {
		Code int    `json:"code"`
		Msg  string `json:"message"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	if resp.Code != 200 {
		return "", fmt.Errorf("alist login failed: %s", resp.Msg)
	}
	return resp.Data.Token, nil
}

// SetToken updates the authentication token.
func (c *AlistClient) SetToken(token string) {
	c.Token = token
}

// doRequestNoAuth performs a request without Authorization header (for login).
func (c *AlistClient) doRequestNoAuth(method, path string, body io.Reader) ([]byte, error) {
	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("alist returned status %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

type alistResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type AlistFile struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	IsDir    bool   `json:"is_dir"`
	Modified string `json:"modified"`
	Sign     string `json:"sign"`
	Thumb    string `json:"thumb"`
	Type     int    `json:"type"`
}

type AlistFileList struct {
	Content  []AlistFile `json:"content"`
	Total    int         `json:"total"`
	Readme   string      `json:"readme"`
	Write    bool        `json:"write"`
	Provider string      `json:"provider"`
}

func (c *AlistClient) doRequest(method, path string, body io.Reader) ([]byte, error) {
	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("alist returned status %d: %s", resp.StatusCode, string(data))
	}

	return data, nil
}

// doSingleflight deduplicates concurrent identical calls by key.
func (c *AlistClient) doSingleflight(key string, fn func() (interface{}, error)) (interface{}, error) {
	c.sfMu.Lock()
	if call, ok := c.sf[key]; ok {
		c.sfMu.Unlock()
		call.wg.Wait()
		return call.val, call.err
	}
	call := &sfCall{}
	call.wg.Add(1)
	c.sf[key] = call
	c.sfMu.Unlock()

	call.val, call.err = fn()
	call.wg.Done()

	c.sfMu.Lock()
	delete(c.sf, key)
	c.sfMu.Unlock()

	return call.val, call.err
}

func (c *AlistClient) ListFiles(path string, page, pageSize int) (*AlistFileList, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}

	// Check cache
	cacheKey := fmt.Sprintf("list:%s:%d:%d", path, page, pageSize)
	c.cacheMu.RLock()
	if entry, ok := c.cache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
		c.cacheMu.RUnlock()
		return entry.data, nil
	}
	c.cacheMu.RUnlock()

	// Singleflight: deduplicate concurrent requests for the same path
	result, err := c.doSingleflight(cacheKey, func() (interface{}, error) {
		body := fmt.Sprintf(`{"path":%q,"page":%d,"per_page":%d,"refresh":false}`, path, page, pageSize)
		data, err := c.doRequest("POST", "/api/fs/list", strings.NewReader(body))
		if err != nil {
			return nil, err
		}

		var resp alistResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return nil, err
		}
		if resp.Code != 200 {
			return nil, fmt.Errorf("alist error %d: %s", resp.Code, resp.Message)
		}

		var fileList AlistFileList
		if err := json.Unmarshal(resp.Data, &fileList); err != nil {
			return nil, err
		}

		// Compute ETag for conditional requests
		etag := fmt.Sprintf("%x", sha256.Sum256(data))

		// Store in cache
		c.cacheMu.Lock()
		c.cache[cacheKey] = &cacheEntry{
			data:      &fileList,
			etag:      etag,
			expiresAt: time.Now().Add(cacheTTL),
		}
		c.cacheMu.Unlock()

		return &fileList, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(*AlistFileList), nil
}

// ListFilesETag returns the file list along with its ETag for HTTP caching.
func (c *AlistClient) ListFilesETag(path string, page, pageSize int) (*AlistFileList, string, error) {
	fileList, err := c.ListFiles(path, page, pageSize)
	if err != nil {
		return nil, "", err
	}

	cacheKey := fmt.Sprintf("list:%s:%d:%d", path, page, pageSize)
	c.cacheMu.RLock()
	entry, ok := c.cache[cacheKey]
	etag := ""
	if ok {
		etag = entry.etag
	}
	c.cacheMu.RUnlock()

	return fileList, etag, nil
}

func (c *AlistClient) GetFileDetail(path string) (*AlistFile, error) {
	body := fmt.Sprintf(`{"path":%q,"password":"","page":1,"per_page":1,"refresh":false}`, path)
	data, err := c.doRequest("POST", "/api/fs/get", strings.NewReader(body))
	if err != nil {
		return nil, err
	}

	var resp alistResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("alist error %d: %s", resp.Code, resp.Message)
	}

	var file AlistFile
	if err := json.Unmarshal(resp.Data, &file); err != nil {
		return nil, err
	}
	return &file, nil
}

func (c *AlistClient) GetDownloadURL(path string) (string, error) {
	// Check download URL cache first (sign tokens are valid for ~20min)
	dlKey := path
	c.dlCacheMu.RLock()
	if entry, ok := c.dlCache[dlKey]; ok && time.Now().Before(entry.expiresAt) {
		c.dlCacheMu.RUnlock()
		return entry.url, nil
	}
	c.dlCacheMu.RUnlock()

	// Singleflight: deduplicate concurrent requests for the same path
	result, err := c.doSingleflight("dl:"+dlKey, func() (interface{}, error) {
		body := fmt.Sprintf(`{"path":%q,"password":"","page":1,"per_page":1,"refresh":false}`, path)
		data, err := c.doRequest("POST", "/api/fs/get", strings.NewReader(body))
		if err != nil {
			return nil, err
		}

		var resp alistResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return nil, err
		}
		if resp.Code != 200 {
			return nil, fmt.Errorf("alist error %d: %s", resp.Code, resp.Message)
		}

		var file struct {
			RawURL string `json:"raw_url"`
			Sign   string `json:"sign"`
			Name   string `json:"name"`
		}
		if err := json.Unmarshal(resp.Data, &file); err != nil {
			return nil, err
		}

		var downloadURL string
		if file.Sign != "" {
			relPath := strings.TrimPrefix(path, "/")
			segments := strings.Split(relPath, "/")
			for i, seg := range segments {
				segments[i] = url.PathEscape(seg)
			}
			downloadURL = fmt.Sprintf("%s/p/%s?sign=%s", c.BaseURL, strings.Join(segments, "/"), file.Sign)
		} else if file.RawURL != "" {
			downloadURL = file.RawURL
		} else {
			return nil, fmt.Errorf("no download URL available for %s", path)
		}

		// Cache the download URL
		c.dlCacheMu.Lock()
		c.dlCache[dlKey] = &dlCacheEntry{url: downloadURL, expiresAt: time.Now().Add(dlCacheTTL)}
		c.dlCacheMu.Unlock()

		return downloadURL, nil
	})
	if err != nil {
		return "", err
	}
	return result.(string), nil
}

// ProxyDownload streams a file from Alist, forwarding the request to Alist's download endpoint.
// It supports Range requests for video/audio seeking.
func (c *AlistClient) ProxyDownload(path string, header http.Header) (*http.Response, error) {
	// First get the download URL (sign token)
	downloadURL, err := c.GetDownloadURL(path)
	if err != nil {
		return nil, fmt.Errorf("get download URL: %w", err)
	}

	log.Printf("[DEBUG] ProxyDownload: downloadURL=%s", downloadURL)

	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		return nil, err
	}

	// Forward Range header for video/audio seeking
	if rng := header.Get("Range"); rng != "" {
		req.Header.Set("Range", rng)
	}
	// Always use Alist's own admin token for authentication
	if c.Token != "" {
		req.Header.Set("Authorization", c.Token)
	}

	resp, err := c.StreamClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		// P2-3: Read error body with size limit to prevent memory issues
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		log.Printf("[ERROR] ProxyDownload: Alist returned %d for URL %s, body: %s", resp.StatusCode, downloadURL, string(body))
		// Return a synthetic response so the caller can see the status
		return &http.Response{
			StatusCode: resp.StatusCode,
			Header:     resp.Header,
			Body:       io.NopCloser(strings.NewReader(string(body))),
		}, nil
	}

	return resp, nil
}

func (c *AlistClient) ProxyRequest(method, path string, body io.Reader) (*http.Response, error) {
	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.Token)
	req.Header.Set("Content-Type", "application/json")
	return c.HTTPClient.Do(req)
}
