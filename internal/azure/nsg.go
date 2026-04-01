package azure

import (
	"context"
	"fmt"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork"
	"github.com/jaeveloper/aznet/engine"
)

func (c *Client) ListNSGs(subscriptionID string) error {
	ctx := context.Background()

	client, err := armnetwork.NewSecurityGroupsClient(subscriptionID, c.Cred, nil)
	if err != nil {
		return err
	}

	pager := client.NewListAllPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return err
		}

		for _, nsg := range page.Value {
			nsgName := "unknown"
			if nsg.Name != nil {
				nsgName = *nsg.Name
			}

			fmt.Printf("\n[NSG] %s\n", nsgName)

			if nsg.Properties == nil || nsg.Properties.SecurityRules == nil {
				continue
			}

			var rules []engine.NSGRule
			for _, rule := range nsg.Properties.SecurityRules {

				props := rule.Properties

				if props == nil {
					continue
				}

				rules = append(rules, engine.NSGRule{
					Name:     safe(rule.Name),
					Source:   safe(props.SourceAddressPrefix),
					DestPort: safe(props.DestinationPortRange),
					Access:   string(*props.Access),
					NSGName:  safe(nsg.Name),
				})
			}

			engine.AnalyzeNSG(rules)
		}
	}

	return nil
}

func (c *Client) GetNSGRules(subscriptionID string) ([]engine.NSGRule, error) {
	ctx := context.Background()

	client, err := armnetwork.NewSecurityGroupsClient(subscriptionID, c.Cred, nil)
	if err != nil {
		return nil, err
	}

	var rules []engine.NSGRule

	pager := client.NewListAllPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, nsg := range page.Value {
			if nsg.Properties == nil || nsg.Properties.SecurityRules == nil {
				continue
			}

			for _, rule := range nsg.Properties.SecurityRules {
				props := rule.Properties
				if props == nil {
					continue
				}

				rules = append(rules, engine.NSGRule{
					Name:     safe(rule.Name),
					Source:   safe(props.SourceAddressPrefix),
					DestPort: safe(props.DestinationPortRange),
					Access:   string(*props.Access),
					NSGName:  safe(nsg.Name),
				})
			}
		}
	}

	return rules, nil
}

// helper
func safe(val *string) string {
	if val == nil {
		return "unknown"
	}
	return strings.TrimSpace(*val)
}
