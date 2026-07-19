package provider

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"nofx/mcp"
	"nofx/security"
)

const kcbrainAddress = "127.0.0.1:18328"

func init() {
	mcp.RegisterProvider(mcp.ProviderKCBrain, func(opts ...mcp.ClientOption) mcp.AIClient {
		return NewKCBrainClientWithOptions(opts...)
	})
}

type KCBrainClient struct {
	*mcp.Client
}

func (c *KCBrainClient) BaseClient() *mcp.Client { return c.Client }

func NewKCBrainClientWithOptions(opts ...mcp.ClientOption) mcp.AIClient {
	kcbrainOpts := []mcp.ClientOption{
		mcp.WithProvider(mcp.ProviderKCBrain),
		mcp.WithModel(mcp.DefaultKCBrainModel),
		mcp.WithBaseURL(mcp.DefaultKCBrainBaseURL),
		// Gemma 4's 32K context needs room reserved for the decision JSON.
		// The conservative client limit also compensates for mixed text and
		// numeric market data tokenizing more densely than the generic estimate.
		mcp.WithMaxContext(20000),
		mcp.WithHTTPClient(newLocalKCBrainHTTPClient()),
	}
	baseClient := mcp.NewClient(append(kcbrainOpts, opts...)...).(*mcp.Client)
	client := &KCBrainClient{Client: baseClient}
	baseClient.Hooks = client
	return client
}

func (c *KCBrainClient) SetAPIKey(apiKey string, customURL string, customModel string) {
	c.APIKey = apiKey
	if customURL != "" {
		c.BaseURL = customURL
		c.HTTPClient = security.SafeHTTPClient(c.Cfg.Timeout)
		c.Cfg.HTTPClient = c.HTTPClient
	}
	if customModel != "" {
		c.Model = customModel
	}
}

func (c *KCBrainClient) SetAuthHeader(headers http.Header) {
	headers.Set("X-KCBrain-Token", c.APIKey)
}

func newLocalKCBrainHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: mcp.DefaultTimeout}
	transport := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			if network != "tcp" && network != "tcp4" {
				return nil, fmt.Errorf("kcbrain transport only permits TCP")
			}
			if address != kcbrainAddress {
				return nil, fmt.Errorf("kcbrain transport blocked address %s", address)
			}
			return dialer.DialContext(ctx, "tcp4", kcbrainAddress)
		},
	}
	return &http.Client{
		Timeout:   mcp.DefaultTimeout,
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return fmt.Errorf("kcbrain transport does not follow redirects")
		},
	}
}
