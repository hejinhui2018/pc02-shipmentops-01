package domain

type ShipmentMetrics struct {
	TotalShipments  int            `json:"total_shipments"`
	OpenShipments   int            `json:"open_shipments"`
	ByStatus        map[string]int `json:"by_status"`
	ByHub           map[string]int `json:"by_hub"`
	ByServiceLevel  map[string]int `json:"by_service_level"`
	TotalPackages   int            `json:"total_packages"`
	LoadedPackages  int            `json:"loaded_packages"`
	MissingPackages int            `json:"missing_packages"`
}

func Metrics(shipments []Shipment) ShipmentMetrics {
	out := ShipmentMetrics{
		ByStatus:       make(map[string]int),
		ByHub:          make(map[string]int),
		ByServiceLevel: make(map[string]int),
	}
	for _, shipment := range shipments {
		out.TotalShipments++
		if ShipmentOpen(shipment) {
			out.OpenShipments++
		}
		out.ByStatus[string(shipment.Status)]++
		out.ByHub[shipment.Hub]++
		out.ByServiceLevel[shipment.ServiceLevel]++
		for _, pkg := range shipment.Packages {
			out.TotalPackages++
			switch pkg.Status {
			case PackageLoaded:
				out.LoadedPackages++
			case PackageMissing:
				out.MissingPackages++
			}
		}
	}
	return out
}
