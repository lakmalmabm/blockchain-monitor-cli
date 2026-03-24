package chain

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/ethclient"
)

// SupportedNetworks maps network names to their RPC/WS endpoints.
var SupportedNetworks = map[string]string{
	"ethereum":  "wss://mainnet.infura.io/ws/v3/YOUR_INFURA_KEY",
	"cronos":    "wss://ws.cronos.org",
	"goerli":    "wss://goerli.infura.io/ws/v3/YOUR_INFURA_KEY",
	"localhost": "ws://127.0.0.1:8545",
}

// Client wraps an ethclient connection.
type Client struct {
	eth     *ethclient.Client
	network string
}

// NewClient creates a new WebSocket-connected Ethereum client.
func NewClient(network string) (*Client, error) {
	endpoint, ok := SupportedNetworks[network]
	if !ok {
		return nil, fmt.Errorf("unsupported network: %s", network)
	}

	client, err := ethclient.Dial(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", network, err)
	}

	return &Client{eth: client, network: network}, nil
}

// NewClientWithEndpoint creates a client from a custom RPC endpoint.
func NewClientWithEndpoint(network, endpoint string) (*Client, error) {
	client, err := ethclient.Dial(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", endpoint, err)
	}
	return &Client{eth: client, network: network}, nil
}

// Close disconnects the client.
func (c *Client) Close() {
	c.eth.Close()
}

// RawClient returns the underlying go-ethereum client.
func (c *Client) RawClient() *ethclient.Client {
	return c.eth
}

// Network returns the network name.
func (c *Client) Network() string {
	return c.network
}

// ChainID returns the network chain ID.
func (c *Client) ChainID(ctx context.Context) (uint64, error) {
	id, err := c.eth.ChainID(ctx)
	if err != nil {
		return 0, err
	}
	return id.Uint64(), nil
}
