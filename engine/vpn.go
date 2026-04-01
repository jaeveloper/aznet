package engine

type VPNGateway struct {
	Name              string
	VNetName          string
	ProvisioningState string
}

type VPNConnection struct {
	Name        string
	GatewayName string
	Status      string // Connected / Disconnected
}

type LocalNetworkGateway struct {
	Name    string
	Address []string // on-prem CIDRs
}
