package cmd

import (
	"fmt"
	"sync"

	"github.com/jaeveloper/aznet/engine"
	"github.com/jaeveloper/aznet/internal/azure"
)

// fetchTopologyResources fetches VNets, Subnets, and NICs concurrently.
func fetchTopologyResources(client *azure.Client, subID string) ([]engine.VNet, []engine.Subnet, []engine.NIC, error) {
	var (
		vnets   []engine.VNet
		subnets []engine.Subnet
		nics    []engine.NIC

		errVNets   error
		errSubnets error
		errNICs    error
	)

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		vnets, errVNets = client.GetVNets(subID)
	}()

	go func() {
		defer wg.Done()
		subnets, errSubnets = client.GetSubnets(subID)
	}()

	go func() {
		defer wg.Done()
		nics, errNICs = client.GetNICs(subID)
	}()

	wg.Wait()

	if errVNets != nil {
		return nil, nil, nil, fmt.Errorf("fetching VNets: %w", errVNets)
	}
	if errSubnets != nil {
		return nil, nil, nil, fmt.Errorf("fetching subnets: %w", errSubnets)
	}
	if errNICs != nil {
		return nil, nil, nil, fmt.Errorf("fetching NICs: %w", errNICs)
	}

	return vnets, subnets, nics, nil
}

// fetchConnectivityResources fetches NSG rules, route tables, subnets, and NICs concurrently.
func fetchConnectivityResources(client *azure.Client, subID string) ([]engine.NSGRule, []engine.RouteTable, []engine.Subnet, []engine.NIC, error) {
	var (
		rules       []engine.NSGRule
		routeTables []engine.RouteTable
		subnets     []engine.Subnet
		nics        []engine.NIC

		errRules       error
		errRouteTables error
		errSubnets     error
		errNICs        error
	)

	var wg sync.WaitGroup
	wg.Add(4)

	go func() {
		defer wg.Done()
		rules, errRules = client.GetNSGRules(subID)
	}()

	go func() {
		defer wg.Done()
		routeTables, errRouteTables = client.GetRouteTables(subID)
	}()

	go func() {
		defer wg.Done()
		subnets, errSubnets = client.GetSubnets(subID)
	}()

	go func() {
		defer wg.Done()
		nics, errNICs = client.GetNICs(subID)
	}()

	wg.Wait()

	if errRules != nil {
		return nil, nil, nil, nil, fmt.Errorf("fetching NSG rules: %w", errRules)
	}
	if errRouteTables != nil {
		return nil, nil, nil, nil, fmt.Errorf("fetching route tables: %w", errRouteTables)
	}
	if errSubnets != nil {
		return nil, nil, nil, nil, fmt.Errorf("fetching subnets: %w", errSubnets)
	}
	if errNICs != nil {
		return nil, nil, nil, nil, fmt.Errorf("fetching NICs: %w", errNICs)
	}

	return rules, routeTables, subnets, nics, nil
}
