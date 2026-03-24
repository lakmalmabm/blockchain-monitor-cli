package chain

import "time"

// TxDirection indicates whether a transaction is incoming or outgoing.
type TxDirection string

const (
	DirectionIn      TxDirection = "IN"
	DirectionOut     TxDirection = "OUT"
	DirectionPending TxDirection = "PENDING"
)

// Transaction holds normalized transaction data for display and export.
type Transaction struct {
	Hash        string      `json:"hash"`
	From        string      `json:"from"`
	To          string      `json:"to"`
	ValueETH    string      `json:"value_eth"`
	GasPrice    string      `json:"gas_price"`
	GasUsed     uint64      `json:"gas_used"`
	BlockNumber uint64      `json:"block_number"`
	Timestamp   time.Time   `json:"timestamp"`
	Direction   TxDirection `json:"direction"`
	Status      string      `json:"status"` // "confirmed" | "pending" | "failed"
}
