package cmd

import (
	"fmt"

	"github.com/jaeveloper/aznet/engine"
	"github.com/jaeveloper/aznet/internal/azure"
	"github.com/spf13/cobra"
)

var src, dst, port string

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze connectivity",
}

var connectivityCmd = &cobra.Command{
	Use:   "connectivity",
	Short: "Analyze connectivity between resources",
	Run: func(cmd *cobra.Command, args []string) {
		if subscriptionID == "" {
			fmt.Println("Provide --subscription")
			return
		}

		if src == "" || dst == "" || port == "" {
			fmt.Println("Provide --src --dst --port")
			return
		}

		client := azure.NewClient()

		rules, routeTables, subnets, nics, err := fetchConnectivityResources(client, subscriptionID)
		if err != nil {
			fmt.Println("Error fetching resources:", err)
			return
		}

		engine.AnalyzeConnectivity(engine.ConnectivityInput{
			Source:      src,
			Dest:        dst,
			Port:        port,
			Rules:       rules,
			RouteTables: routeTables,
			Subnets:     subnets,
			NICs:        nics,
		})
	},
}

func init() {
	rootCmd.AddCommand(analyzeCmd)

	analyzeCmd.AddCommand(connectivityCmd)

	connectivityCmd.Flags().StringVar(&subscriptionID, "subscription", "", "Azure Subscription ID")
	connectivityCmd.Flags().StringVar(&src, "src", "", "Source")
	connectivityCmd.Flags().StringVar(&dst, "dst", "", "Destination")
	connectivityCmd.Flags().StringVar(&port, "port", "", "Port")
}
