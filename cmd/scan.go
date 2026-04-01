package cmd

import (
	"fmt"

	"github.com/jaeveloper/aznet/internal/azure"
	"github.com/spf13/cobra"
)

var subscriptionID string

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan Azure network resources",
}

var scanVNetCmd = &cobra.Command{
	Use:   "vnet",
	Short: "Scan VNets",
	Run: func(cmd *cobra.Command, args []string) {
		if subscriptionID == "" {
			fmt.Println("Please provide --subscription")
			return
		}

		client := azure.NewClient()

		err := client.ListVNets(subscriptionID)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	},
}

var scanNSGCmd = &cobra.Command{
	Use:   "nsg",
	Short: "Scan NSGs",
	Run: func(cmd *cobra.Command, args []string) {
		if subscriptionID == "" {
			fmt.Println("Please provide --subscription")
			return
		}

		client := azure.NewClient()

		err := client.ListNSGs(subscriptionID)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	},
}

func init() {

	rootCmd.AddCommand(scanCmd)

	scanCmd.PersistentFlags().StringVar(&subscriptionID, "subscription", "", "Azure Subscription ID")

	scanCmd.AddCommand(scanVNetCmd)
	scanCmd.AddCommand(scanNSGCmd)
}
