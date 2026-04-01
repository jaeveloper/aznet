package azure

import (
	"context"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork"
	"github.com/jaeveloper/aznet/engine"
)

func (c *Client) GetRouteTables(subscriptionID string) ([]engine.RouteTable, error) {
	ctx := context.Background()

	client, err := armnetwork.NewRouteTablesClient(subscriptionID, c.Cred, nil)
	if err != nil {
		return nil, err
	}

	var tables []engine.RouteTable

	pager := client.NewListAllPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, rt := range page.Value {

			if rt.Properties == nil || rt.Properties.Routes == nil {
				continue
			}

			table := engine.RouteTable{
				Name: safe(rt.Name),
			}

			for _, r := range rt.Properties.Routes {

				props := r.Properties
				if props == nil {
					continue
				}

				table.Routes = append(table.Routes, engine.Route{
					Name:    safe(r.Name),
					Address: safe(props.AddressPrefix),
					NextHop: string(*props.NextHopType),
				})
			}

			tables = append(tables, table)
		}
	}

	return tables, nil
}
