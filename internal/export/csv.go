package export

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/yourname/blockchain-monitor/internal/chain"
)

// ToCSV writes transactions to a CSV file.
func ToCSV(path string, transactions []chain.Transaction) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	// Header row
	if err := w.Write([]string{
		"hash", "from", "to", "value_eth", "gas_price",
		"block_number", "timestamp", "direction", "status",
	}); err != nil {
		return err
	}

	for _, tx := range transactions {
		record := []string{
			tx.Hash,
			tx.From,
			tx.To,
			tx.ValueETH,
			tx.GasPrice,
			formatUint64(tx.BlockNumber),
			tx.Timestamp.Format("2006-01-02T15:04:05Z"),
			string(tx.Direction),
			tx.Status,
		}
		if err := w.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func formatUint64(n uint64) string {
	return fmt.Sprintf("%d", n)
}
