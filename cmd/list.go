package cmd

import (
	"fmt"

	"github.com/jaeveloper/aznet/engine"
	"github.com/jaeveloper/aznet/internal/azure"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List Azure network resources",
}

var topologyCmd = &cobra.Command{
	Use:   "topology",
	Short: "Show VNets, subnets, and NICs",
	Run: func(cmd *cobra.Command, args []string) {

		if subscriptionID == "" {
			fmt.Println("Provide --subscription")
			return
		}

		client := azure.NewClient()

		vnets, subnets, nics, err := fetchTopologyResources(client, subscriptionID)
		if err != nil {
			fmt.Println("Error fetching topology:", err)
			return
		}

		engine.PrintTopology(vnets, subnets, nics)
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.AddCommand(topologyCmd)

	topologyCmd.Flags().StringVar(&subscriptionID, "subscription", "", "Azure Subscription ID")
}
