package csgoapi

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strings"
)

type Client struct {
	httpClient HTTPClient
	baseURL    string
}

func NewClient(cfg ClientConfig) *Client {
	cfg.setDefaults()

	return &Client{
		httpClient: cfg.HTTPClient,
		baseURL:    cfg.BaseURL,
	}
}

func (c *Client) do(ctx context.Context, path string, out any) error {
	endpoint := c.baseURL + path
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("creating http request: %w", err)
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("doing http request: %w", err)
	}
	defer httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected http status: %v", httpResp.Status)
	}

	if err = json.UnmarshalRead(httpResp.Body, out); err != nil {
		return fmt.Errorf("decoding http body: %w", err)
	}

	return nil
}

type ClientConfig struct {
	// Base URL without the language suffix.
	// The default ByMykel API endpoint is used if empty.
	BaseURL string

	// HTTP client used for requests.
	// http.DefaultClient is used if nil.
	HTTPClient HTTPClient

	// API language. Use predefined constants.
	// LanguageEN is used if empty.
	Language Language
}

func (c *ClientConfig) setDefaults() {
	if c.HTTPClient == nil {
		c.HTTPClient = http.DefaultClient
	}
	if c.BaseURL == "" {
		c.BaseURL = "https://raw.githubusercontent.com/ByMykel/CSGO-API/main/public/api"
	}
	if c.Language == "" {
		c.Language = LanguageEN
	}

	c.BaseURL = strings.TrimRight(c.BaseURL, "/") + "/" + string(c.Language)
}

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Language string

const (
	LanguageEN Language = "en"
	LanguageRU Language = "ru"
)
