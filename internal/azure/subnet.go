package azure

import (
	"context"

	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork"
	"github.com/jaeveloper/aznet/engine"
)

func (c *Client) GetSubnets(subscriptionID string) ([]engine.Subnet, error) {
	ctx := context.Background()

	vnetClient, err := armnetwork.NewVirtualNetworksClient(subscriptionID, c.Cred, nil)
	if err != nil {
		return nil, err
	}

	var subnets []engine.Subnet

	pager := vnetClient.NewListAllPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, vnet := range page.Value {
			if vnet.Properties == nil || vnet.Properties.Subnets == nil {
				continue
			}

			for _, s := range vnet.Properties.Subnets {

				props := s.Properties
				if props == nil {
					continue
				}

				subnet := engine.Subnet{
					Name:     safe(s.Name),
					VNetName: safe(vnet.Name),
				}

				if props.AddressPrefix != nil {
					subnet.CIDR = *props.AddressPrefix
				}

				if props.NetworkSecurityGroup != nil {
					subnet.NSGName = extractName(*props.NetworkSecurityGroup.ID)
				}

				if props.RouteTable != nil {
					subnet.RouteTable = extractName(*props.RouteTable.ID)
				}

				subnets = append(subnets, subnet)
			}
		}
	}

	return subnets, nil
}

func extractName(id string) string {
	parts := strings.Split(id, "/")
	return parts[len(parts)-1]
}
