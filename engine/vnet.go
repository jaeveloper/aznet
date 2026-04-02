package engine

type VNet struct {
	Name          string
	Address       []string
	ResourceGroup string
}

type Peering struct {
	From                  string
	To                    string
	AllowForwardedTraffic bool
	AllowGatewayTransit   bool
	UseRemoteGateways     bool
}
