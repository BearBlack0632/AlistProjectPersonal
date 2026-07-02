package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type AlistClient struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func NewAlistClient(baseURL, token string) *AlistClient {
	return &AlistClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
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

	if file.RawURL != "" {
		return file.RawURL, nil
	}

	return fmt.Sprintf("%s/d/%s?sign=%s", c.BaseURL, strings.TrimPrefix(path, "/"), file.Sign), nil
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
