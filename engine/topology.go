package engine

import "github.com/jaeveloper/aznet/output"

// PrintTopology renders a hierarchical view of VNets → Subnets → NICs.
// It accepts an optional *output.Printer; if nil, output goes to stdout.
func PrintTopology(vnets []VNet, subnets []Subnet, nics []NIC, p ...*output.Printer) {
	pr := output.Default()
	if len(p) > 0 && p[0] != nil {
		pr = p[0]
	}

	for _, vnet := range vnets {
		if vnet.ResourceGroup != "" {
			pr.Printf("\n[RESOURCE GROUP] %s\n", vnet.ResourceGroup)
		}
		pr.Printf("[VNET] %s\n", vnet.Name)

		if len(vnet.Address) > 0 {
			pr.Indent(1, "Address Space: %s", joinAddresses(vnet.Address))
		}

		subnetCount := 0
		for _, subnet := range subnets {
			if subnet.VNetName != vnet.Name {
				continue
			}
			subnetCount++

			pr.Blank()
			pr.Indent(1, "[SUBNET] %s (%s)", subnet.Name, subnet.CIDR)

			nsgLabel := subnet.NSGName
			if nsgLabel == "" {
				nsgLabel = "none"
			}
			pr.Indent(2, "NSG: %s", nsgLabel)

			pr.Indent(2, "NICs:")

			found := false
			for _, nic := range nics {
				if nic.Subnet == subnet.Name {
					pr.Indent(3, "- %s", nic.Name)
					found = true
				}
			}

			if !found {
				pr.Indent(3, "(none)")
			}
		}

		if subnetCount == 0 {
			pr.Indent(1, "(no subnets)")
		}

		pr.Blank()
	}
}

func joinAddresses(addrs []string) string {
	result := ""
	for i, a := range addrs {
		if i > 0 {
			result += ", "
		}
		result += a
	}
	return result
}
