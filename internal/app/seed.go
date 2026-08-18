package app

import (
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

func SeedDemo(svc *Service) error {
	now := time.Date(2026, 8, 18, 9, 30, 0, 0, time.UTC)
	inputs := []CreateShipmentInput{
		{
			ID:              "SHP-DEMO-1001",
			Customer:        "华东连锁门店",
			ServiceLevel:    "express",
			Hub:             "SHA-HUB",
			DestinationZone: "CN-EAST",
			Priority:        88,
			Packages: []domain.Package{
				domain.ScannedPackage("PKG-1001-A", 3200, "CN-EAST", now),
				domain.ScannedPackage("PKG-1001-B", 4200, "CN-EAST", now),
			},
			Tags:     []string{"cold-chain", "morning-wave"},
			Operator: "seed",
		},
		{
			ID:              "SHP-DEMO-1002",
			Customer:        "跨境售后仓",
			ServiceLevel:    "standard",
			Hub:             "SHA-HUB",
			DestinationZone: "CN-SOUTH",
			Priority:        41,
			Packages: []domain.Package{
				domain.NewPackage("PKG-1002-A", 2100, "CN-SOUTH"),
				domain.NewPackage("PKG-1002-B", 2800, "CN-SOUTH"),
				domain.NewPackage("PKG-1002-C", 3000, "CN-SOUTH"),
			},
			Tags:     []string{"after-sales"},
			Operator: "seed",
		},
	}
	for _, input := range inputs {
		if _, err := svc.CreateShipment(input); err != nil {
			return err
		}
	}
	return nil
}
