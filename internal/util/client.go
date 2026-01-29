package util

import (
	"crypto/tls"
	"fmt"
	"net/http"
)

type HttpClientOption func(*http.Client) error

func WithTLSConfig(config *tls.Config) HttpClientOption {
	return func(c *http.Client) error {
		t, ok := c.Transport.(*http.Transport)
		if !ok {
			return fmt.Errorf("transport not a *http.Transport")
		}

		t.TLSClientConfig = config

		return nil
	}
}

func WithForceAttemptHTTP2(http2 bool) HttpClientOption {
	return func(c *http.Client) error {
		t, ok := c.Transport.(*http.Transport)
		if !ok {
			return fmt.Errorf("transport not a *http.Transport")
		}

		t.ForceAttemptHTTP2 = http2

		return nil
	}
}

// NewHttpClient creates a new HttpClient
func NewHttpClient(options ...HttpClientOption) (*http.Client, error) {
	client := &http.Client{
		Transport: &http.Transport{},
	}

	for _, o := range options {
		if err := o(client); err != nil {
			return nil, err
		}
	}

	return client, nil
}
