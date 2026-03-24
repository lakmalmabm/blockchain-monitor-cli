package cmd

import (
	"context"
	"fmt"
	"math/big"
	"path/filepath"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/spf13/cobra"
	"github.com/yourname/blockchain-monitor/internal/chain"
	"github.com/yourname/blockchain-monitor/internal/export"
)

var exportCmd = &cobra.Command{
	Use:   "export [address] [output-file]",
	Short: "Export recent transactions to JSON or CSV",
	Args:  cobra.ExactArgs(2),
	RunE:  runExport,
}

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.Flags().IntP("blocks", "b", 50, "Number of recent blocks to scan")
}

func runExport(cmd *cobra.Command, args []string) error {
	network, _ := cmd.Flags().GetString("network")
	blocks, _ := cmd.Flags().GetInt("blocks")
	address := strings.ToLower(args[0])
	outFile := args[1]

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

	fmt.Printf("Scanning blocks %d to %d on %s...\n", start, latest, network)

	var transactions []chain.Transaction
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

			direction := chain.DirectionIn
			if fromStr == address {
				direction = chain.DirectionOut
			}

			transactions = append(transactions, chain.Transaction{
				Hash:        tx.Hash().Hex(),
				From:        from.Hex(),
				To:          toAddr,
				ValueETH:    weiToEthStr(tx.Value()),
				GasPrice:    weiToGweiStr(tx.GasPrice()),
				BlockNumber: block.NumberU64(),
				Timestamp:   time.Unix(int64(block.Time()), 0),
				Direction:   direction,
				Status:      "confirmed",
			})
		}
	}

	ext := strings.ToLower(filepath.Ext(outFile))
	switch ext {
	case ".json":
		if err := export.ToJSON(outFile, transactions); err != nil {
			return err
		}
	case ".csv":
		if err := export.ToCSV(outFile, transactions); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported export format: %s (use .json or .csv)", ext)
	}

	fmt.Printf("Exported %d transactions to %s\n", len(transactions), outFile)
	return nil
}

func weiToGweiStr(wei *big.Int) string {
	if wei == nil {
		return "0"
	}
	gwei := new(big.Float).Quo(
		new(big.Float).SetInt(wei),
		new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(9), nil)),
	)
	return fmt.Sprintf("%.2f Gwei", gwei)
}
