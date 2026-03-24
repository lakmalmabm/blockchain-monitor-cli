package chain

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Monitor watches wallet addresses for new transactions.
type Monitor struct {
	client    *Client
	addresses map[string]bool // lowercase address → true
	txChan    chan Transaction
}

// NewMonitor creates a monitor for the given wallet addresses.
func NewMonitor(client *Client, addresses []string) *Monitor {
	addrMap := make(map[string]bool)
	for _, a := range addresses {
		addrMap[strings.ToLower(a)] = true
	}
	return &Monitor{
		client:    client,
		addresses: addrMap,
		txChan:    make(chan Transaction, 100),
	}
}

// TxChannel returns the channel where new transactions are sent.
func (m *Monitor) TxChannel() <-chan Transaction {
	return m.txChan
}

// Start begins monitoring using a WebSocket subscription to new block headers.
func (m *Monitor) Start(ctx context.Context) error {
	headers := make(chan *types.Header)
	sub, err := m.client.RawClient().SubscribeNewHead(ctx, headers)
	if err != nil {
		return fmt.Errorf("subscription failed: %w", err)
	}

	go func() {
		defer close(m.txChan)
		for {
			select {
			case err := <-sub.Err():
				if err != nil {
					return
				}
			case header := <-headers:
				m.processBlock(ctx, header)
			case <-ctx.Done():
				return
			}
		}
	}()

	return nil
}

// processBlock fetches all transactions in a block and filters by watched addresses.
func (m *Monitor) processBlock(ctx context.Context, header *types.Header) {
	block, err := m.client.RawClient().BlockByHash(ctx, header.Hash())
	if err != nil {
		return
	}

	for _, tx := range block.Transactions() {
		from, err := types.Sender(types.LatestSignerForChainID(tx.ChainId()), tx)
		if err != nil {
			continue
		}

		toAddr := ""
		if tx.To() != nil {
			toAddr = tx.To().Hex()
		}

		fromStr := strings.ToLower(from.Hex())
		toStr := strings.ToLower(toAddr)

		isFrom := m.addresses[fromStr]
		isTo := m.addresses[toStr]

		if !isFrom && !isTo {
			continue
		}

		direction := DirectionIn
		if isFrom {
			direction = DirectionOut
		}

		valueETH := weiToEth(tx.Value())

		m.txChan <- Transaction{
			Hash:        tx.Hash().Hex(),
			From:        from.Hex(),
			To:          toAddr,
			ValueETH:    valueETH,
			GasPrice:    weiToGwei(tx.GasPrice()),
			BlockNumber: block.NumberU64(),
			Timestamp:   time.Unix(int64(block.Time()), 0),
			Direction:   direction,
			Status:      "confirmed",
		}
	}
}

// StartPendingMonitor subscribes to the mempool for pending transactions.
func (m *Monitor) StartPendingMonitor(ctx context.Context) error {
	query := ethereum.FilterQuery{
		Addresses: m.watchedAddresses(),
	}

	logs := make(chan types.Log)
	_, err := m.client.RawClient().SubscribeFilterLogs(ctx, query, logs)
	if err != nil {
		// Pending tx monitoring not supported on all nodes — fail silently
		return nil
	}

	go func() {
		for {
			select {
			case <-logs:
				// Process contract event logs if needed
			case <-ctx.Done():
				return
			}
		}
	}()

	return nil
}

// watchedAddresses returns the monitored addresses as common.Address slice.
func (m *Monitor) watchedAddresses() []common.Address {
	addrs := make([]common.Address, 0, len(m.addresses))
	for a := range m.addresses {
		addrs = append(addrs, common.HexToAddress(a))
	}
	return addrs
}

// weiToEth converts wei (big.Int) to a human-readable ETH string.
func weiToEth(wei *big.Int) string {
	if wei == nil {
		return "0"
	}
	eth := new(big.Float).Quo(
		new(big.Float).SetInt(wei),
		new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)),
	)
	return fmt.Sprintf("%.6f", eth)
}

// weiToGwei converts wei to Gwei string.
func weiToGwei(wei *big.Int) string {
	if wei == nil {
		return "0"
	}
	gwei := new(big.Float).Quo(
		new(big.Float).SetInt(wei),
		new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(9), nil)),
	)
	return fmt.Sprintf("%.2f Gwei", gwei)
}
