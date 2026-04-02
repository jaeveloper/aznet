# AZNET — Azure Network Analyzer CLI

A production-grade CLI tool that analyzes and diagnoses Azure network connectivity issues across VNets, NSGs, routing, VPN, and hybrid environments.

Built in Go for platform engineers and cloud engineers who need deterministic answers to:

> **"Can resource A reach resource B — and why?"**

---
<img width="1712" height="918" alt="image" src="https://github.com/user-attachments/assets/24f7cfcf-c963-4420-b378-a40f7a0b487d" />


## Why this tool?

Troubleshooting Azure networking is complex because multiple layers affect connectivity:

- NSGs (security rules at subnet and NIC level)
- Route tables (UDR, BGP propagation)
- VNet peering (forwarded traffic, gateway transit)
- VPN gateways and hybrid connectivity

Most tools show raw configuration.

AZNET goes further — it **reasons about connectivity** and explains:

- What is blocking traffic
- Where the failure occurs
- The real-world impact

---

## Features

- 🔍 Connectivity analysis engine (source → destination reasoning)
- 🔐 NSG validation (risky rules, internet exposure detection)
- 🌐 VNet and peering validation
- 🔁 Route analysis (longest-prefix match, UDR override detection, blackhole detection)
- 🔗 VPN and hybrid connectivity checks
- 📡 BGP route propagation detection
- 🗺 Topology discovery (VNets → subnets → NSGs → NICs)
- ⚡ Concurrent Azure API fetching for fast analysis (~1s vs ~4s sequential)

---

## Example: Connectivity Analysis

### 🔹 Scenario 1 — Internet blocked at NIC NSG

```bash
aznet analyze connectivity \
  --src internet \
  --dst ubuntu-lab-vm651 \
  --port 80 \
  --subscription <id>
```

```
[CONNECTIVITY CHECK]
Source: internet → Destination: ubuntu-lab-vm651 (Port 80)

[SOURCE]
Source Type: Internet (public)

[DESTINATION]
NIC: ubuntu-lab-vm651
NIC NSG: Ubuntu-Lab-VM-nsg

[SUBNET]
Subnet: snet-westus2-1 (10.0.1.0/24)
Subnet NSG: Ubuntu-Lab-VM-nsg

[NSG]
❌ Blocked by NIC NSG (no matching allow rule)

🚨 Impact: Traffic denied at NIC level
```

---

### 🔹 Scenario 2 — VPN path with BGP not propagated

```bash
aznet analyze connectivity \
  --src 192.168.10.5 \
  --dst ubuntu-lab-vm651 \
  --port 443 \
  --subscription <id>
```

```
[CONNECTIVITY CHECK]
Source: 192.168.10.5 → Destination: ubuntu-lab-vm651 (Port 443)

[SOURCE]
Source Type: Private IP

[DESTINATION]
NIC: ubuntu-lab-vm651
NIC NSG: Ubuntu-Lab-VM-nsg

[SUBNET]
Subnet: snet-westus2-1 (10.0.1.0/24)
Subnet NSG: Ubuntu-Lab-VM-nsg

[NETWORK]
Source not in Azure VNets → checking VPN
✔ Source matches Local Network Gateway: lng-onprem
VPN Gateway: vpn-westus2 (Succeeded)
✔ VPN connection is established

[BGP]
❌ BGP routes not propagated to subnet
🚨 Impact: On-prem cannot reach subnet via VPN
```

---

### 🔹 Scenario 3 — UDR blackhole drops traffic

```bash
aznet analyze connectivity \
  --src 10.1.0.5 \
  --dst snet-db \
  --port 5432 \
  --subscription <id>
```

```
[CONNECTIVITY CHECK]
Source: 10.1.0.5 → Destination: snet-db (Port 5432)

[SOURCE]
Source Type: Private IP

[DESTINATION]
Subnet: snet-db (10.0.2.0/24)
Subnet NSG: db-nsg

[NETWORK]
Source VNet: vnet-prod
Destination VNet: vnet-prod
✔ Same VNet

[NSG]
✅ NSG checks passed

[ROUTE]
❌ Route udr-block-db drops traffic
🚨 Impact: Traffic is discarded
```

---

### 🔹 Scenario 4 — Connectivity allowed

```bash
aznet analyze connectivity \
  --src 10.0.0.5 \
  --dst ubuntu-lab-vm651 \
  --port 443 \
  --subscription <id>
```

```
[CONNECTIVITY CHECK]
Source: 10.0.0.5 → Destination: ubuntu-lab-vm651 (Port 443)

[SOURCE]
Source Type: Private IP

[DESTINATION]
NIC: ubuntu-lab-vm651
NIC NSG: Ubuntu-Lab-VM-nsg

[SUBNET]
Subnet: snet-westus2-1 (10.0.1.0/24)
Subnet NSG: Ubuntu-Lab-VM-nsg

[NETWORK]
Source VNet: vnet-westus2
Destination VNet: vnet-westus2
✔ Same VNet

[NSG]
✅ NSG checks passed

[ROUTE]
ℹ Using Azure default system route

[RESULT]
✅ Connectivity Allowed
```

---

## Example: Topology View

```bash
aznet list topology --subscription <id>
```

```
[RESOURCE GROUP] rg-westus2
[VNET] vnet-westus2
  Address Space: 10.0.0.0/16

  [SUBNET] snet-westus2-1 (10.0.1.0/24)
    NSG: Ubuntu-Lab-VM-nsg
    NICs:
      - ubuntu-lab-vm651

  [SUBNET] snet-westus2-2 (10.0.2.0/24)
    NSG: none
    NICs:
      (none)
```

---

## Example: NSG Scan

```bash
aznet scan nsg --subscription <id>
```

```
[NSG] Ubuntu-Lab-VM-nsg
❌ Rule allow-ssh-internet
   Issue: Allows traffic from ANY source (0.0.0.0/0)
   Port: 22
   🚨 Impact: Public internet can access SSH (high risk)

⚠ Rule allow-rdp-corp
   Issue: Sensitive port exposed (Port 3389)
   ⚠ Impact: Should be restricted to trusted IP ranges
```

Risk categories:
- `❌` **Critical** — inbound rule allows from `0.0.0.0/0`
- `⚠` **Medium** — sensitive port (SSH/RDP) exposed to non-internet source

---

## Architecture

```
CLI (Cobra)
   ↓
Concurrent Fetch Layer (goroutines + WaitGroups)
   ↓
Engine (connectivity reasoning, NSG evaluation, route analysis)
   ↓
Output Layer (structured sections, indented hierarchy)
```

```
aznet/
├── main.go
├── cmd/                    CLI commands (Cobra)
│   ├── root.go
│   ├── scan.go             scan vnet | scan nsg
│   ├── list.go             list topology
│   ├── analyze.go          analyze connectivity
│   └── fetch.go            Concurrent Azure resource fetcher
├── engine/                 Analysis logic + domain types
│   ├── connectivity.go     Full connectivity path analysis
│   ├── nsg_validator.go    NSG rule risk analysis
│   ├── topology.go         VNet/subnet/NIC tree renderer
│   ├── vnet.go
│   ├── subnet.go
│   ├── nic.go
│   ├── routes.go
│   ├── route_table.go
│   └── vpn.go
├── internal/azure/         Azure SDK client layer
│   ├── auth.go
│   ├── vnet.go
│   ├── subnet.go
│   ├── nic.go
│   ├── nsg.go
│   └── routes.go
└── output/
    └── printer.go          Structured output writer
```

### Concurrency model

Independent resource fetches run in parallel:

```
list topology        analyze connectivity
─────────────        ────────────────────
GetVNets()    ─┐     GetNSGRules()    ─┐
GetSubnets()  ─┼──►  GetRouteTables() ─┤
GetNICs()     ─┘     GetSubnets()     ─┼──► AnalyzeConnectivity()
                     GetNICs()        ─┘
```

Sequential: ~3–4s &nbsp;→&nbsp; Concurrent: ~1s

---

## Tech Stack

- **Go** — single binary, fast startup
- **Azure SDK for Go** — `armnetwork`, `azidentity`
- **Cobra** — CLI framework
- **Goroutines + WaitGroups** — concurrent API fetching

---

## Build

```bash
git clone https://github.com/jaeveloper/aznet
cd aznet
go build -o aznet.exe .
```

Requires Go 1.21+.

### Authentication

`aznet` uses `DefaultAzureCredential` — resolved in this order:

1. Environment variables (`AZURE_CLIENT_ID`, `AZURE_CLIENT_SECRET`, `AZURE_TENANT_ID`)
2. Workload identity (AKS / Container Apps)
3. Managed identity
4. Azure CLI — run `az login` for local development

---

## Future Improvements

- JSON output for automation and pipeline integration
- Health scoring system per VNet / subnet
- HTML report generation
- Multi-subscription support
- Expanded multi-cloud support
