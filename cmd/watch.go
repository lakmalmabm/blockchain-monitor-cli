package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/yourname/blockchain-monitor/internal/chain"
	"github.com/yourname/blockchain-monitor/internal/notify"
	"github.com/yourname/blockchain-monitor/internal/ui"
)

var watchCmd = &cobra.Command{
	Use:   "watch [address1] [address2] ...",
	Short: "Watch wallet addresses for live transactions",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runWatch,
}

func init() {
	rootCmd.AddCommand(watchCmd)
	watchCmd.Flags().BoolP("pending", "p", false, "Also show pending (mempool) transactions")
	watchCmd.Flags().BoolP("notify", "N", false, "Send desktop notifications on new transactions")
	watchCmd.Flags().StringP("export", "e", "", "Export transactions to file (e.g. txs.json or txs.csv)")
}

func runWatch(cmd *cobra.Command, args []string) error {
	network, _ := cmd.Flags().GetString("network")
	enableNotify, _ := cmd.Flags().GetBool("notify")

	fmt.Printf("Connecting to %s...\n", network)

	client, err := chain.NewClient(network)
	if err != nil {
		return fmt.Errorf("connection error: %w", err)
	}
	defer client.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle Ctrl+C
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		cancel()
	}()

	monitor := chain.NewMonitor(client, args)
	if err := monitor.Start(ctx); err != nil {
		return err
	}

	// Start Bubbletea UI
	model := ui.NewModel(args, network)
	p := tea.NewProgram(model, tea.WithAltScreen())

	// Bridge transactions from monitor to UI
	go func() {
		for tx := range monitor.TxChannel() {
			p.Send(ui.TxMsg(tx))
			if enableNotify {
				notify.Send(tx)
			}
		}
	}()

	p.Send(ui.ConnectedMsg{})

	_, err = p.Run()
	return err
}
