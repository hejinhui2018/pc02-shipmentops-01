package domain

import "time"

type ShipmentStatus string

const (
	StatusQueued     ShipmentStatus = "queued"
	StatusProcessing ShipmentStatus = "processing"
	StatusPartially  ShipmentStatus = "partially_dispatched"
	StatusDispatched ShipmentStatus = "dispatched"
	StatusDelivered  ShipmentStatus = "delivered"
	StatusException  ShipmentStatus = "exception"
	StatusCancelled  ShipmentStatus = "cancelled"
)

type PackageStatus string

const (
	PackageExpected PackageStatus = "expected"
	PackageScanned  PackageStatus = "scanned"
	PackageLoaded   PackageStatus = "loaded"
	PackageMissing  PackageStatus = "missing"
)

type Shipment struct {
	ID              string            `json:"id"`
	Customer        string            `json:"customer"`
	ServiceLevel    string            `json:"service_level"`
	Hub             string            `json:"hub"`
	DestinationZone string            `json:"destination_zone"`
	Priority        int               `json:"priority"`
	Status          ShipmentStatus    `json:"status"`
	Packages        []Package         `json:"packages"`
	Risk            RiskProfile       `json:"risk"`
	Tags            []string          `json:"tags"`
	Attributes      map[string]string `json:"attributes"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
	Version         int64             `json:"version"`
}

type Package struct {
	ID          string        `json:"id"`
	WeightGrams int           `json:"weight_grams"`
	Zone        string        `json:"zone"`
	Status      PackageStatus `json:"status"`
	ScannedAt   *time.Time    `json:"scanned_at,omitempty"`
	LoadedAt    *time.Time    `json:"loaded_at,omitempty"`
}

type Event struct {
	ID         string    `json:"id"`
	ShipmentID string    `json:"shipment_id"`
	PackageID  string    `json:"package_id"`
	Kind       string    `json:"kind"`
	Hub        string    `json:"hub"`
	OccurredAt time.Time `json:"occurred_at"`
	Cursor     int64     `json:"cursor"`
	Payload    string    `json:"payload"`
}

type Checkpoint struct {
	Stream  string    `json:"stream"`
	Cursor  int64     `json:"cursor"`
	Count   int64     `json:"count"`
	SavedAt time.Time `json:"saved_at"`
}

type RiskProfile struct {
	Score      int       `json:"score"`
	Band       string    `json:"band"`
	Reasons    []string  `json:"reasons"`
	Calculated time.Time `json:"calculated_at"`
}

type DispatchRequest struct {
	ShipmentID string   `json:"shipment_id"`
	PackageIDs []string `json:"package_ids"`
	RouteID    string   `json:"route_id"`
	Operator   string   `json:"operator"`
}

type DispatchResult struct {
	Shipment Shipment `json:"shipment"`
	Loaded   []string `json:"loaded"`
	Skipped  []string `json:"skipped"`
	Warnings []string `json:"warnings"`
	Manifest Manifest `json:"manifest"`
}

type Route struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Hub          string   `json:"hub"`
	Destinations []string `json:"destinations"`
	CapacityKg   int      `json:"capacity_kg"`
	Active       bool     `json:"active"`
}

type DailySummary struct {
	Day                 string         `json:"day"`
	TotalShipments      int            `json:"total_shipments"`
	DispatchedShipments int            `json:"dispatched_shipments"`
	ExceptionShipments  int            `json:"exception_shipments"`
	MissingPackages     int            `json:"missing_packages"`
	LoadedPackages      int            `json:"loaded_packages"`
	OpenPackages        int            `json:"open_packages"`
	RiskByBand          map[string]int `json:"risk_by_band"`
}

type Manifest struct {
	ID            string    `json:"id"`
	ShipmentID    string    `json:"shipment_id"`
	RouteID       string    `json:"route_id"`
	Hub           string    `json:"hub"`
	PackageIDs    []string  `json:"package_ids"`
	TotalWeightGr int       `json:"total_weight_gr"`
	CreatedBy     string    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
}

type ImportReceipt struct {
	Accepted   int      `json:"accepted"`
	Rejected   int      `json:"rejected"`
	Duplicates int      `json:"duplicates"`
	Warnings   []string `json:"warnings"`
}

type OperationAudit struct {
	ID          string    `json:"id"`
	ShipmentID  string    `json:"shipment_id"`
	Operator    string    `json:"operator"`
	Action      string    `json:"action"`
	Before      string    `json:"before"`
	After       string    `json:"after"`
	Description string    `json:"description"`
	OccurredAt  time.Time `json:"occurred_at"`
}
