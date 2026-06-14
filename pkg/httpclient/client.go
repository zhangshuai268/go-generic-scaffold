package httpclient

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// Options HTTP 客户端配置
type Options struct {
	ConnectTimeout        time.Duration
	KeepAlive             time.Duration
	MaxIdleConns          int
	MaxIdleConnsPerHost   int
	IdleConnTimeout       time.Duration
	ResponseHeaderTimeout time.Duration
	TotalTimeout          time.Duration
	Retry                 int
}

// Client HTTP 客户端封装
type Client struct {
	client *http.Client
	retry  int
}

// New 创建 HTTP 客户端
func New(opts Options) *Client {
	if opts.Retry < 1 {
		opts.Retry = 1
	}

	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   opts.ConnectTimeout,
			KeepAlive: opts.KeepAlive,
		}).DialContext,
		TLSHandshakeTimeout:   opts.ConnectTimeout,
		MaxIdleConns:          opts.MaxIdleConns,
		MaxIdleConnsPerHost:   opts.MaxIdleConnsPerHost,
		IdleConnTimeout:       opts.IdleConnTimeout,
		ResponseHeaderTimeout: opts.ResponseHeaderTimeout,
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: false},
	}

	return &Client{
		client: &http.Client{
			Transport: transport,
			Timeout:   opts.TotalTimeout,
		},
		retry: opts.Retry,
	}
}

// Get 发送 GET 请求
func (c *Client) Get(url string, headers map[string]string) ([]byte, int, error) {
	return c.doWithRetry(http.MethodGet, url, nil, headers)
}

// Post 发送 POST 请求（JSON body）
func (c *Client) Post(url string, body interface{}, headers map[string]string) ([]byte, int, error) {
	return c.doWithRetry(http.MethodPost, url, body, headers)
}

// Put 发送 PUT 请求
func (c *Client) Put(url string, body interface{}, headers map[string]string) ([]byte, int, error) {
	return c.doWithRetry(http.MethodPut, url, body, headers)
}

// Delete 发送 DELETE 请求
func (c *Client) Delete(url string, headers map[string]string) ([]byte, int, error) {
	return c.doWithRetry(http.MethodDelete, url, nil, headers)
}

func (c *Client) doWithRetry(method, url string, body interface{}, headers map[string]string) ([]byte, int, error) {
	var lastErr error
	for i := 0; i < c.retry; i++ {
		if i > 0 {
			time.Sleep(100 * time.Millisecond)
		}
		respBody, statusCode, err := c.do(method, url, body, headers)
		if err == nil {
			return respBody, statusCode, nil
		}
		lastErr = err
	}
	return nil, 0, lastErr
}

func (c *Client) do(method, url string, body interface{}, headers map[string]string) ([]byte, int, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Connection", "keep-alive")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read response: %w", err)
	}

	return respBody, resp.StatusCode, nil
}
