package engine

import (
	"fmt"
	"net"
)

type ConnectivityInput struct {
	Source               string
	Dest                 string
	Port                 string
	Rules                []NSGRule
	Routes               []Route
	Subnets              []Subnet
	NICs                 []NIC
	RouteTables          []RouteTable
	VNets                []VNet
	Peerings             []Peering
	VPNGateways          []VPNGateway
	VPNConnections       []VPNConnection
	LocalNetworkGateways []LocalNetworkGateway
}

func AnalyzeConnectivity(input ConnectivityInput) {

	fmt.Printf("\n[CONNECTIVITY CHECK]\n")
	fmt.Printf("Source: %s → Destination: %s (Port %s)\n\n",
		input.Source, input.Dest, input.Port)

	nic, subnet, err := resolveDestination(input.Dest, input.NICs, input.Subnets)
	if err != nil {
		fmt.Println("❌ Invalid destination")
		fmt.Println(err)
		fmt.Println("Impact: Cannot evaluate connectivity")
		fmt.Println()
		return
	}

	// ---------------- SOURCE ----------------
	fmt.Println("[SOURCE]")

	sourceType := classifySource(input.Source)

	if input.Source == "internet" {
		fmt.Println("Source Type: Internet (public)")
	} else if sourceType == "internet" {
		fmt.Println("Source Type: Public IP")
	} else {
		fmt.Println("Source Type: Private IP")
	}
	fmt.Println()

	// ---------------- DESTINATION ----------------
	fmt.Println("[DESTINATION]")
	if nic != nil {
		fmt.Printf("NIC: %s\n", nic.Name)
		fmt.Printf("NIC NSG: %s\n", nic.NSGName)
	}
	fmt.Println()

	// ---------------- SUBNET ----------------
	fmt.Println("[SUBNET]")
	fmt.Printf("Subnet: %s (%s)\n", subnet.Name, subnet.CIDR)
	fmt.Printf("Subnet NSG: %s\n\n", subnet.NSGName)

	// ---------------- NETWORK (ONLY PRIVATE) ----------------
	if sourceType == "private" {

		fmt.Println("[NETWORK]")

		srcVNet := findVNetByIP(input.Source, input.VNets)
		dstVNet := subnet.VNetName

		// ---------- ON-PREM / VPN PATH ----------
		if srcVNet == nil {

			fmt.Println("Source not in Azure VNets → checking VPN")

			lng := findLocalNetworkByIP(input.Source, input.LocalNetworkGateways)

			if lng == nil {
				fmt.Println("❌ Unknown source network")
				fmt.Println("🚨 Impact: No VPN or peering path")
				fmt.Println()
				return
			}

			fmt.Printf("✔ Source matches Local Network Gateway: %s\n", lng.Name)

			// Find VPN Gateway
			var gateway *VPNGateway
			for i := range input.VPNGateways {
				if input.VPNGateways[i].VNetName == dstVNet {
					gateway = &input.VPNGateways[i]
					break
				}
			}

			if gateway == nil {
				fmt.Println("❌ No VPN Gateway in destination VNet")
				fmt.Println("🚨 Impact: On-prem cannot connect")
				fmt.Println()
				return
			}

			fmt.Printf("VPN Gateway: %s (%s)\n", gateway.Name, gateway.ProvisioningState)

			conn := findVPNConnection(gateway.Name, input.VPNConnections)

			if conn == nil {
				fmt.Println("❌ No VPN connection configured")
				fmt.Println()
				return
			}

			if conn.Status != "Connected" {
				fmt.Printf("❌ VPN connection is %s\n", conn.Status)
				fmt.Println("🚨 Impact: Tunnel is down")
				fmt.Println()
				return
			}

			fmt.Println("✔ VPN connection is established")

			// ---------- BGP CHECK ----------
			fmt.Println("[BGP]")

			if subnet.RouteTable == "" {
				fmt.Println("ℹ No route table → BGP routes propagate by default")
				fmt.Println()
			} else {
				rt := findRouteTable(subnet.RouteTable, input.RouteTables)

				if rt != nil && rt.DisableBGPPropagation {
					fmt.Println("❌ BGP routes not propagated to subnet")
					fmt.Println("🚨 Impact: On-prem cannot reach subnet via VPN")
					fmt.Println()
					return
				}

				fmt.Println("✔ BGP routes propagated")
				fmt.Println()
			}

		} else {
			// ---------- VNET / PEERING PATH ----------

			fmt.Printf("Source VNet: %s\n", srcVNet.Name)
			fmt.Printf("Destination VNet: %s\n", dstVNet)

			if srcVNet.Name == dstVNet {
				fmt.Println("✔ Same VNet")
				fmt.Println()

			} else {

				peering := getPeering(srcVNet.Name, dstVNet, input.Peerings)

				if peering == nil {
					fmt.Println("❌ VNets not connected")
					fmt.Println("🚨 Impact: No peering/VPN")
					fmt.Printf("Source VNet: %s | Destination VNet: %s\n", srcVNet.Name, dstVNet)
					fmt.Println()
					return
				}

				fmt.Println("✔ VNets are peered")

				if !peering.AllowForwardedTraffic {
					fmt.Println("⚠ Forwarded traffic disabled")
					fmt.Println("🚨 Impact: Traffic may not flow")
					fmt.Println()
					return
				}

				fmt.Println("✔ Forwarded traffic allowed")
				fmt.Println()
			}
		}
	}

	// ---------------- NSG ----------------
	fmt.Println("[NSG]")

	ok, reason := evaluateNSG(input, nic, subnet)
	if !ok {
		fmt.Println("❌", reason)
		return
	}

	fmt.Println("✅ NSG checks passed")

	// ---------------- ROUTE ----------------
	fmt.Println("[ROUTE]")

	ip := "8.8.8.8"
	if input.Source != "internet" {
		ip = input.Source
	}

	ok, route := evaluateRoute(ip, subnet, input.RouteTables)

	if !ok {
		fmt.Printf("❌ Route %s drops traffic\n", route.Name)
		fmt.Println("🚨 Impact: Traffic is discarded")
		fmt.Println()
		return
	}

	if route != nil {
		fmt.Printf("Matched Route: %s (%s)\n", route.Name, route.Address)
		fmt.Printf("Next Hop: %s\n", route.NextHop)
	} else {
		fmt.Println("ℹ Using Azure default system route")
	}

	// ---------------- RESULT ----------------
	fmt.Println("\n[RESULT]")
	fmt.Println("✅ Connectivity Allowed")
	fmt.Println("🚨 Note: This analysis only checks NSG and route configurations. Actual connectivity may be affected by other factors (e.g., VM firewalls, service endpoints, etc.)")
	fmt.Println()
}

func resolveDestination(dest string, nics []NIC, subnets []Subnet) (*NIC, *Subnet, error) {

	nic := findNIC(dest, nics)
	if nic != nil {

		subnet := findSubnetByName(nic.Subnet, subnets)
		if subnet == nil {
			return nil, nil, fmt.Errorf("NIC '%s' found but subnet '%s' not found", nic.Name, nic.Subnet)
		}

		return nic, subnet, nil
	}

	subnet := findSubnetByName(dest, subnets)
	if subnet != nil {
		return nil, subnet, nil
	}

	return nil, nil, fmt.Errorf("no NIC or subnet found for '%s'", dest)
}

func evaluateNSG(input ConnectivityInput, nic *NIC, subnet *Subnet) (bool, string) {

	// ---------- Subnet NSG ----------
	if subnet.NSGName != "" {

		allowed := false

		for _, rule := range input.Rules {

			if rule.NSGName != subnet.NSGName || rule.Access != "Allow" {
				continue
			}

			sourceType := classifySource(input.Source)

			if ((rule.Source == "0.0.0.0/0" && sourceType == "internet") ||
				(rule.Source == "*") ||
				(rule.Source == input.Source)) && (rule.DestPort == input.Port || rule.DestPort == "*") {

				allowed = true
				break
			}
		}

		if !allowed {
			return false, "Blocked by Subnet NSG (no matching allow rule)"
		}
	}

	// ---------- NIC NSG ----------
	if nic != nil && nic.NSGName != "" {

		allowed := false

		for _, rule := range input.Rules {

			if rule.NSGName != nic.NSGName || rule.Access != "Allow" {
				continue
			}

			sourceType := classifySource(input.Source)

			if ((rule.Source == "0.0.0.0/0" && sourceType == "internet") ||
				(rule.Source == "*") ||
				(rule.Source == input.Source)) && (rule.DestPort == input.Port || rule.DestPort == "*") {

				allowed = true
				break
			}
		}

		if !allowed {
			return false, "Blocked by NIC NSG (no matching allow rule)"
		}
	}

	return true, "Allowed"
}

func evaluateRoute(ip string, subnet *Subnet, routeTables []RouteTable) (bool, *Route) {

	var effectiveRoutes []Route
	var rt *RouteTable

	if subnet.RouteTable != "" {

		rt = findRouteTable(subnet.RouteTable, routeTables)

		if rt != nil {
			fmt.Printf("Using Route Table: %s\n", rt.Name)

			if rt.DisableBGPPropagation {
				fmt.Println("⚠ BGP route propagation DISABLED")
				fmt.Println("🚨 Impact: On-prem routes will NOT be learned")
				fmt.Println()
			}

			effectiveRoutes = rt.Routes
		} else {
			fmt.Println("⚠ Route table not found")
		}
	}

	bestRoute := getBestRoute(ip, effectiveRoutes)

	if bestRoute == nil {
		return true, nil
	}

	fmt.Printf("Matched Route: %s (%s)\n", bestRoute.Name, bestRoute.Address)
	fmt.Printf("Next Hop: %s\n", bestRoute.NextHop)

	// 🚨 BLACKHOLE
	if bestRoute.NextHop == "None" {
		return false, bestRoute
	}

	// 🚨 UDR OVERRIDE DETECTION
	if bestRoute.Source == "User" {

		fmt.Println("⚠ User Defined Route (UDR) is overriding system/BGP routes")

		switch bestRoute.NextHop {

		case "VirtualAppliance":
			fmt.Println("🚨 Impact: Traffic is forced to firewall/NVA instead of VPN")

		case "Internet":
			fmt.Println("🚨 Impact: Traffic is sent to Internet instead of private path")

		case "VnetLocal":
			fmt.Println("🚨 Impact: Traffic stays within VNet, bypassing VPN")

		default:
			fmt.Printf("🚨 Impact: Traffic redirected to %s\n", bestRoute.NextHop)
		}

		fmt.Println()
	}

	return true, bestRoute
}

// helper
func getBestRoute(ip string, routes []Route) *Route {
	var bestMatch *Route
	maxMask := -1

	for i := range routes {

		_, network, err := net.ParseCIDR(routes[i].Address)
		if err != nil {
			continue
		}

		if network.Contains(net.ParseIP(ip)) {

			ones, _ := network.Mask.Size()

			if ones > maxMask {
				maxMask = ones
				bestMatch = &routes[i]
			}
		}
	}
	return bestMatch
}

// helper
func findSubnetByName(name string, subnets []Subnet) *Subnet {
	for i := range subnets {
		if subnets[i].Name == name {
			return &subnets[i]
		}
	}
	return nil
}

// helper
func findRouteTable(name string, routeTables []RouteTable) *RouteTable {
	for i := range routeTables {
		if routeTables[i].Name == name {
			return &routeTables[i]
		}
	}
	return nil
}

// helper
func findNIC(name string, nics []NIC) *NIC {
	for i := range nics {
		if nics[i].Name == name {
			return &nics[i]
		}
	}
	return nil
}

// helper
func isPrivateIP(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}

	privateCIDRs := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}

	for _, cidr := range privateCIDRs {
		_, network, _ := net.ParseCIDR(cidr)
		if network.Contains(parsed) {
			return true
		}
	}

	return false
}

// helper
func isIPInSubnet(ip string, cidr string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}

	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return false
	}

	return network.Contains(parsed)
}

// helper
func classifySource(src string) string {
	if src == "internet" {
		return "internet"
	}

	if isPrivateIP(src) {
		return "private"
	}

	return "internet"
}

// helper
func isSameVNet(ip string, subnets []Subnet) bool {

	for _, s := range subnets {
		if isIPInSubnet(ip, s.CIDR) {
			return true
		}
	}

	return false
}

// helper
func isInternalIP(ip string) bool {
	return isPrivateIP(ip)
}

// helper
func findVNetByIP(ip string, vnets []VNet) *VNet {

	for i := range vnets {

		for _, cidr := range vnets[i].Address {

			if isIPInSubnet(ip, cidr) {
				return &vnets[i]
			}
		}
	}

	return nil
}

// helper
func getPeering(vnetA, vnetB string, peerings []Peering) *Peering {

	for i := range peerings {

		p := peerings[i]

		if (p.From == vnetA && p.To == vnetB) ||
			(p.From == vnetB && p.To == vnetA) {

			return &p
		}
	}

	return nil
}

// helper
func findLocalNetworkByIP(ip string, lngs []LocalNetworkGateway) *LocalNetworkGateway {

	for i := range lngs {

		for _, cidr := range lngs[i].Address {

			if isIPInSubnet(ip, cidr) {
				return &lngs[i]
			}
		}
	}

	return nil
}

// helper
func findVPNConnection(gatewayName string, conns []VPNConnection) *VPNConnection {

	for i := range conns {

		if conns[i].GatewayName == gatewayName {
			return &conns[i]
		}
	}

	return nil
}
