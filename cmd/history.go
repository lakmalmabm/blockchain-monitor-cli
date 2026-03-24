package cmd

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/spf13/cobra"
	"github.com/yourname/blockchain-monitor/internal/chain"
)

var historyCmd = &cobra.Command{
	Use:   "history [address]",
	Short: "Fetch recent transactions for an address",
	Args:  cobra.ExactArgs(1),
	RunE:  runHistory,
}

func init() {
	rootCmd.AddCommand(historyCmd)
	historyCmd.Flags().IntP("blocks", "b", 10, "Number of recent blocks to scan")
}

func runHistory(cmd *cobra.Command, args []string) error {
	network, _ := cmd.Flags().GetString("network")
	blocks, _ := cmd.Flags().GetInt("blocks")
	address := strings.ToLower(args[0])

	client, err := chain.NewClient(network)
	if err != nil {
		return fmt.Errorf("connection error: %w", err)
	}
	defer client.Close()

	ctx := context.Background()
	header, err := client.RawClient().HeaderByNumber(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to get latest block: %w", err)
	}

	latest := header.Number.Uint64()
	start := latest - uint64(blocks) + 1

	fmt.Printf("Scanning blocks %d to %d on %s for %s...\n\n", start, latest, network, args[0])

	found := 0
	for i := start; i <= latest; i++ {
		block, err := client.RawClient().BlockByNumber(ctx, new(big.Int).SetUint64(i))
		if err != nil {
			continue
		}

		for _, tx := range block.Transactions() {
			from, err := types.Sender(types.LatestSignerForChainID(tx.ChainId()), tx)
			if err != nil {
				continue
			}

			toAddr := ""
			if tx.To() != nil {
				toAddr = strings.ToLower(tx.To().Hex())
			}
			fromStr := strings.ToLower(from.Hex())

			if fromStr != address && toAddr != address {
				continue
			}

			dir := "IN"
			if fromStr == address {
				dir = "OUT"
			}

			ts := time.Unix(int64(block.Time()), 0).Format("15:04:05")
			fmt.Printf("  %s  %-3s  %s  %s ETH\n", ts, dir, truncateHash(tx.Hash().Hex()), weiToEthStr(tx.Value()))
			found++
		}
	}

	if found == 0 {
		fmt.Println("  No transactions found in the scanned range.")
	} else {
		fmt.Printf("\n  Found %d transaction(s).\n", found)
	}

	return nil
}

func truncateHash(s string) string {
	if len(s) <= 18 {
		return s
	}
	return s[:6] + "..." + s[len(s)-4:]
}

func weiToEthStr(wei *big.Int) string {
	if wei == nil {
		return "0"
	}
	eth := new(big.Float).Quo(
		new(big.Float).SetInt(wei),
		new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)),
	)
	return fmt.Sprintf("%.6f", eth)
}
