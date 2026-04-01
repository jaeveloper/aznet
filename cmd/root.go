package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "aznet",
	Short: "Azure Network Analyzer CLI",
	Long: "aznet analyzes and validates Azure networking configurations. " +
		"It connects to your Azure subscription and performs deep inspection of your network topology — VNets, subnets, NSGs, route tables, VPN gateways, and NIC-level configurations",
	Run: func(cmd *cobra.Command, args []string) {
		printBanner()
		cmd.Help()
	},
}

func printBanner() {
	fmt.Print(`
             ______  _   _   ______   _______ 
     /\     |___  / | \ | | |  ____| |__   __|
    /  \       / /  |  \| | |  |__      | |   
   / /\ \     / /   | . \ | |   __|     | |   
  / ____ \   / /__  | |\  | |  |____    | |   
 /_/    \_\ /_____| |_| \_| |______|    |_|  

`)
	fmt.Println("\033[1;36mAZNET - Azure Network Analyzer CLI\033[0m") // Bold cyan
	fmt.Print("\n")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
