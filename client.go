package timecrowdgo

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

type Client interface {
	Get(ctx context.Context, path string) (*http.Response, error)
	Post(ctx context.Context, path string, body []byte) (*http.Response, error)
	Patch(ctx context.Context, path string, body []byte) (*http.Response, error)
}

type client struct {
	c     *http.Client
	url   string
	token string
}

func (c *client) Get(ctx context.Context, path string) (*http.Response, error) {
	reqUrl := c.url + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqUrl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	return c.c.Do(req)
}

func (c *client) Post(ctx context.Context, path string, body []byte) (*http.Response, error) {
	reqUrl := c.url + path
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqUrl, bytes.NewBuffer(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	return c.c.Do(req)
}

func (c *client) Patch(ctx context.Context, path string, body []byte) (*http.Response, error) {
	reqUrl := c.url + path
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, reqUrl, bytes.NewBuffer(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	return c.c.Do(req)
}

func NewClient(url, token string) Client {
	return &client{
		c:     http.DefaultClient,
		url:   "https://timecrowd.net/api/v1",
		token: token,
	}
}
