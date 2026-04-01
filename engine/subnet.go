package engine

type Subnet struct {
	Name       string
	CIDR       string
	NSGName    string
	RouteTable string
	VNetCIDR   string
	VNetName   string
}
