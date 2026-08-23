package jitterbreaker

import (
	"context"
	"io"
	"net/http"
	"time"
)

type HTTPClient struct {
	reg    *Registry
	client *http.Client
}

func NewHTTPClient(reg *Registry, timeout time.Duration) *HTTPClient {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &HTTPClient{reg: reg, client: &http.Client{Timeout: timeout}}
}

func (c *HTTPClient) Do(ctx context.Context, target string, req *http.Request) (*http.Response, error) {
	var resp *http.Response
	_, err := c.reg.Execute(ctx, target, func(ctx context.Context) error {
		r := req.Clone(ctx)
		var err error
		resp, err = c.client.Do(r)
		if err != nil {
			return err
		}
		if resp.StatusCode >= 500 {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			return ErrOpen
		}
		return nil
	})
	return resp, err
}

func (c *HTTPClient) Get(ctx context.Context, target, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return c.Do(ctx, target, req)
}
