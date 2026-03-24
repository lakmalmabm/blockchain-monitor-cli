package notify

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/yourname/blockchain-monitor/internal/chain"
)

// Send dispatches a desktop notification for a new transaction.
func Send(tx chain.Transaction) {
	title := fmt.Sprintf("TX %s: %s ETH", tx.Direction, tx.ValueETH)
	body := fmt.Sprintf("%s\nFrom: %s\nTo: %s", tx.Hash, truncate(tx.From), truncate(tx.To))

	switch runtime.GOOS {
	case "darwin":
		_ = exec.Command("osascript", "-e",
			fmt.Sprintf(`display notification "%s" with title "%s"`, body, title),
		).Run()
	case "linux":
		_ = exec.Command("notify-send", title, body).Run()
	}
}

func truncate(s string) string {
	if len(s) <= 14 {
		return s
	}
	return s[:6] + "..." + s[len(s)-4:]
}
