package azure

import (
	"context"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork"
	"github.com/jaeveloper/aznet/engine"
)

func (c *Client) GetNICs(subscriptionID string) ([]engine.NIC, error) {
	ctx := context.Background()

	client, err := armnetwork.NewInterfacesClient(subscriptionID, c.Cred, nil)
	if err != nil {
		return nil, err
	}

	var nics []engine.NIC

	pager := client.NewListAllPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, nic := range page.Value {

			props := nic.Properties
			if props == nil || props.IPConfigurations == nil {
				continue
			}

			n := engine.NIC{
				Name: safe(nic.Name),
			}

			// Get subnet
			ipConfig := props.IPConfigurations[0]
			if ipConfig.Properties != nil && ipConfig.Properties.Subnet != nil {
				n.Subnet = extractName(*ipConfig.Properties.Subnet.ID)
			}

			// Get NSG
			if props.NetworkSecurityGroup != nil {
				n.NSGName = extractName(*props.NetworkSecurityGroup.ID)
			}

			nics = append(nics, n)
		}
	}

	return nics, nil
}
