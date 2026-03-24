package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/yourname/blockchain-monitor/internal/chain"
)

func (m Model) View() string {
	header := StyleHeader.Render(
		fmt.Sprintf("  Blockchain Monitor | Network: %s | Watching: %d addresses | Total Txs: %d",
			m.network, len(m.addresses), m.txCount),
	)

	body := ""
	if !m.connected {
		body = StylePending.Render("  Connecting to node...")
	} else if len(m.transactions) == 0 {
		body = StylePending.Render("  Waiting for transactions...")
	} else {
		for _, tx := range m.transactions {
			body += renderTx(tx) + "\n"
		}
	}

	footer := StyleFooter.Render("  Press q to quit | Ctrl+C to exit")

	return fmt.Sprintf("%s\n\n%s\n\n%s", header, body, footer)
}

func renderTx(tx chain.Transaction) string {
	var dirStyle lipgloss.Style
	var arrow string

	switch tx.Direction {
	case chain.DirectionIn:
		dirStyle = StyleIn
		arrow = "IN "
	case chain.DirectionOut:
		dirStyle = StyleOut
		arrow = "OUT"
	default:
		dirStyle = StylePending
		arrow = "PENDING"
	}

	hash := StyleHash.Render(truncate(tx.Hash, 18))
	value := StyleValue.Render(tx.ValueETH + " ETH")
	dir := dirStyle.Render(arrow)
	gas := StyleFooter.Render("gas: " + tx.GasPrice)
	ts := StyleGray.Render(tx.Timestamp.Format("15:04:05"))

	return fmt.Sprintf("  %s  %s  %s  %s  %s", ts, dir, hash, value, gas)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:6] + "..." + s[len(s)-4:]
}
