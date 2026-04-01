package azure

import (
	"context"
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork"
	"github.com/jaeveloper/aznet/engine"
)

func (c *Client) ListVNets(subscriptionID string) error {
	ctx := context.Background()

	client, err := armnetwork.NewVirtualNetworksClient(subscriptionID, c.Cred, nil)
	if err != nil {
		return fmt.Errorf("failed to create vnet client: %w", err)
	}

	pager := client.NewListAllPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("failed to get next page: %w", err)
		}

		for _, vnet := range page.Value {
			fmt.Printf("VNet: %s | Location: %s\n",
				*vnet.Name,
				*vnet.Location,
			)
		}
	}

	return nil
}

// GetVNets returns all VNets in the subscription as engine.VNet structs.
func (c *Client) GetVNets(subscriptionID string) ([]engine.VNet, error) {
	ctx := context.Background()

	client, err := armnetwork.NewVirtualNetworksClient(subscriptionID, c.Cred, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create vnet client: %w", err)
	}

	var vnets []engine.VNet

	pager := client.NewListAllPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get next page: %w", err)
		}

		for _, v := range page.Value {
			vnet := engine.VNet{
				Name: safe(v.Name),
			}

			if v.Properties != nil && v.Properties.AddressSpace != nil {
				for _, prefix := range v.Properties.AddressSpace.AddressPrefixes {
					if prefix != nil {
						vnet.Address = append(vnet.Address, *prefix)
					}
				}
			}

			vnets = append(vnets, vnet)
		}
	}

	return vnets, nil
}
