package service

import (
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
	BaseURL    string
	Token      string
	HTTPClient *http.Client

	// File list cache
	cacheMu sync.RWMutex
	cache   map[string]*cacheEntry
}

type cacheEntry struct {
	data      *AlistFileList
	expiresAt time.Time
}

const cacheTTL = 30 * time.Second

func NewAlistClient(baseURL, token string) *AlistClient {
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
	}
	return &AlistClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTPClient: &http.Client{
			Timeout:   30 * time.Second,
			Transport: transport,
		},
		cache: make(map[string]*cacheEntry),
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

	// Store in cache
	c.cacheMu.Lock()
	c.cache[cacheKey] = &cacheEntry{data: &fileList, expiresAt: time.Now().Add(cacheTTL)}
	c.cacheMu.Unlock()

	return &fileList, nil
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
	body := fmt.Sprintf(`{"path":%q,"password":"","page":1,"per_page":1,"refresh":false}`, path)
	data, err := c.doRequest("POST", "/api/fs/get", strings.NewReader(body))
	if err != nil {
		return "", err
	}

	var resp alistResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	if resp.Code != 200 {
		return "", fmt.Errorf("alist error %d: %s", resp.Code, resp.Message)
	}

	var file struct {
		RawURL string `json:"raw_url"`
		Sign   string `json:"sign"`
		Name   string `json:"name"`
	}
	if err := json.Unmarshal(resp.Data, &file); err != nil {
		return "", err
	}

	// Always use Alist's /d/ endpoint so that Alist handles storage-level
	// authentication (e.g. Baidu Pan cookie/sign). Using raw_url directly
	// causes 403 because the storage provider rejects server-side requests
	// that lack browser-specific headers.
	if file.Sign != "" {
		// Use Alist's /p/ (proxy) endpoint instead of /d/ (direct) endpoint.
		// The /d/ endpoint fails for Baidu Pan files with sign error (31362)
		// because Baidu rejects server-side requests. The /p/ endpoint routes
		// through Alist's internal proxy which handles storage-level auth.
		relPath := strings.TrimPrefix(path, "/")
		segments := strings.Split(relPath, "/")
		for i, seg := range segments {
			segments[i] = url.PathEscape(seg)
		}
		return fmt.Sprintf("%s/p/%s?sign=%s", c.BaseURL, strings.Join(segments, "/"), file.Sign), nil
	}

	if file.RawURL != "" {
		return file.RawURL, nil
	}

	return "", fmt.Errorf("no download URL available for %s", path)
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

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		// Read error body for debugging
		body, _ := io.ReadAll(resp.Body)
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
