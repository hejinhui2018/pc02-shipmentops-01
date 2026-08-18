package domain

import "strings"

type ShipmentFilter struct {
	Hub             string
	Status          ShipmentStatus
	ServiceLevel    string
	DestinationZone string
	OnlyOpen        bool
	MinPriority     int
	Tag             string
}

func (f ShipmentFilter) Match(shipment Shipment) bool {
	if f.Hub != "" && !strings.EqualFold(shipment.Hub, f.Hub) {
		return false
	}
	if f.Status != "" && shipment.Status != f.Status {
		return false
	}
	if f.ServiceLevel != "" && !strings.EqualFold(shipment.ServiceLevel, f.ServiceLevel) {
		return false
	}
	if f.DestinationZone != "" && !strings.EqualFold(shipment.DestinationZone, f.DestinationZone) {
		return false
	}
	if f.OnlyOpen && !ShipmentOpen(shipment) {
		return false
	}
	if f.MinPriority > 0 && shipment.Priority < f.MinPriority {
		return false
	}
	if f.Tag != "" && !containsTag(shipment.Tags, f.Tag) {
		return false
	}
	return true
}

func FilterShipments(shipments []Shipment, filter ShipmentFilter) []Shipment {
	out := make([]Shipment, 0, len(shipments))
	for _, shipment := range shipments {
		if filter.Match(shipment) {
			out = append(out, shipment)
		}
	}
	return out
}

func containsTag(tags []string, want string) bool {
	for _, tag := range tags {
		if strings.EqualFold(tag, want) {
			return true
		}
	}
	return false
}
