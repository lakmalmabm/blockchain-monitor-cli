package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "txmonitor",
	Short: "Real-time blockchain transaction monitor",
	Long:  "Monitor Ethereum and Cronos wallet addresses for live transactions from your terminal.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringP("network", "n", "ethereum", "Network to connect to (ethereum, cronos, goerli)")
	rootCmd.PersistentFlags().StringP("config", "c", "", "Config file path (default: ~/.txmonitor.yaml)")
	viper.BindPFlag("network", rootCmd.PersistentFlags().Lookup("network"))
}
