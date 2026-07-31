package payment

import (
	"crypto/ecdsa"
	"net/http"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"

	"nofx/mcp"
)

// Kurage Crypto Brain is a paid service on the Bankr x402 rail. There is no
// free or self-hosted path: every call is paid per request in USDC on Base,
// signed with the operator's own EVM key, and answered by DeepSeek.
const (
	// DefaultKurageBankrBase is the Bankr x402 service base for Kurage.
	DefaultKurageBankrBase = "https://x402.bankr.bot/0x444fadbd6e1fed0cfbf7613b6c9f91b9021eecbd"
	// DefaultKCBrainPath is the OpenAI-compatible paid chat endpoint.
	DefaultKCBrainPath = "/llm2api/v1/chat/completions"
)

func init() {
	mcp.RegisterProvider(mcp.ProviderKCBrain, func(opts ...mcp.ClientOption) mcp.AIClient {
		return NewKCBrainClientWithOptions(opts...)
	})
}

// KCBrainClient calls the Kurage paid inference rail over x402. The API key is
// an EVM private key (the wallet that pays), not a bearer token.
type KCBrainClient struct {
	*mcp.Client
	privateKey *ecdsa.PrivateKey
}

func (c *KCBrainClient) BaseClient() *mcp.Client { return c.Client }

// NewKCBrainClient creates a Kurage Crypto Brain client with defaults.
func NewKCBrainClient() mcp.AIClient { return NewKCBrainClientWithOptions() }

// NewKCBrainClientWithOptions creates a Kurage Crypto Brain client.
func NewKCBrainClientWithOptions(opts ...mcp.ClientOption) mcp.AIClient {
	baseOpts := []mcp.ClientOption{
		mcp.WithProvider(mcp.ProviderKCBrain),
		mcp.WithModel(mcp.DefaultKCBrainModel),
		mcp.WithBaseURL(mcp.DefaultKCBrainBaseURL),
		mcp.WithTimeout(X402Timeout),
		// disable outer retry — the inner x402 loop retries without double-charging
		mcp.WithMaxRetries(1),
	}
	baseClient := mcp.NewClient(append(baseOpts, opts...)...).(*mcp.Client)
	baseClient.UseFullURL = true
	baseClient.BaseURL = mcp.DefaultKCBrainBaseURL

	c := &KCBrainClient{Client: baseClient}
	baseClient.Hooks = c
	return c
}

// SetAPIKey stores the EVM private key used to pay for calls. customURL may
// point at another x402 rail base; it must still be a paid endpoint.
func (c *KCBrainClient) SetAPIKey(apiKey string, customURL string, customModel string) {
	hexKey := strings.TrimPrefix(apiKey, "0x")
	privKey, err := crypto.HexToECDSA(hexKey)
	if err != nil {
		c.Log.Warnf("⚠️  [MCP] KCBrain: API key must be an EVM private key that pays over x402: %v", err)
	} else {
		c.privateKey = privKey
		c.APIKey = apiKey
		c.Log.Infof("🔧 [MCP] KCBrain x402 wallet: %s", crypto.PubkeyToAddress(privKey.PublicKey).Hex())
	}
	if customURL != "" {
		c.BaseURL = strings.TrimSuffix(customURL, "/")
	}
	if customModel != "" {
		c.Model = customModel
	}
}

func (c *KCBrainClient) SetAuthHeader(h http.Header) { X402SetAuthHeader(h) }

func (c *KCBrainClient) Call(systemPrompt, userPrompt string) (string, error) {
	return X402CallStream(c.Client, c.signPayment, "KCBrain", systemPrompt, userPrompt, nil)
}

func (c *KCBrainClient) CallWithRequestFull(req *mcp.Request) (*mcp.LLMResponse, error) {
	return X402CallFull(c.Client, c.signPayment, "KCBrain", req)
}

// signPayment signs the x402 v2 EIP-712 payment (Base chain, USDC).
func (c *KCBrainClient) signPayment(paymentHeaderB64 string) (string, error) {
	return SignBasePaymentHeader(c.privateKey, paymentHeaderB64, "KCBrain")
}
