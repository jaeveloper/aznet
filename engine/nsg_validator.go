package engine

import (
	"fmt"
)

type NSGRule struct {
	Name     string
	Source   string
	DestPort string
	Access   string
	NSGName  string
}

func AnalyzeNSG(rules []NSGRule) {
	for _, rule := range rules {

		if rule.Access != "Allow" {
			continue
		}

		// 🔴 Case 1: Open to internet
		if rule.Source == "0.0.0.0/0" {
			fmt.Printf("❌ Rule %s\n", rule.Name)
			fmt.Println("   Issue: Allows traffic from ANY source (0.0.0.0/0)")
			fmt.Printf("   Port: %s\n", rule.DestPort)

			switch rule.DestPort {
			case "22":
				fmt.Println("   🚨 Impact: Public internet can access SSH (high risk)")
				fmt.Println()
			case "3389":
				fmt.Println("   🚨 Impact: Public internet can access RDP (brute-force risk)")
				fmt.Println()
			case "*":
				fmt.Println("   🚨 Impact: All ports exposed to internet")
				fmt.Println()
			default:
				fmt.Println("   ⚠ Impact: Service exposed to public internet")
				fmt.Println()
			}
			fmt.Println()
			continue
		}

		// 🟡 Case 2: Risky ports even if not 0.0.0.0/0
		if rule.DestPort == "22" || rule.DestPort == "3389" {
			fmt.Printf("⚠ Rule %s\n", rule.Name)
			fmt.Printf("   Issue: Sensitive port exposed (Port %s)\n", rule.DestPort)
			fmt.Println("   ⚠ Impact: Should be restricted to trusted IP ranges")
			fmt.Println()
		}
	}
}
