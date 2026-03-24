package export

import (
	"encoding/json"
	"os"

	"github.com/yourname/blockchain-monitor/internal/chain"
)

// ToJSON writes transactions to a JSON file.
func ToJSON(path string, transactions []chain.Transaction) error {
	data, err := json.MarshalIndent(transactions, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
