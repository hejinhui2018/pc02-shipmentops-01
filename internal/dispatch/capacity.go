package dispatch

import (
	"fmt"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type CapacityDecision struct {
	RouteID      string   `json:"route_id"`
	Allowed      bool     `json:"allowed"`
	CapacityKg   int      `json:"capacity_kg"`
	RequestedKg  int      `json:"requested_kg"`
	Reasons      []string `json:"reasons"`
	Destinations []string `json:"destinations"`
}

func CheckCapacity(route domain.Route, plan Plan) CapacityDecision {
	requestedKg := gramsToRoundedKg(plan.TotalWeightGr)
	decision := CapacityDecision{
		RouteID:      route.ID,
		Allowed:      true,
		CapacityKg:   route.CapacityKg,
		RequestedKg:  requestedKg,
		Destinations: append([]string(nil), plan.DestinationSet...),
	}
	if !route.Active {
		decision.Allowed = false
		decision.Reasons = append(decision.Reasons, "route is inactive")
	}
	if route.CapacityKg > 0 && requestedKg > route.CapacityKg {
		decision.Allowed = false
		decision.Reasons = append(decision.Reasons, fmt.Sprintf("requested %dkg exceeds route capacity %dkg", requestedKg, route.CapacityKg))
	}
	if len(route.Destinations) > 0 && !routeCoversAll(route.Destinations, plan.DestinationSet) {
		decision.Allowed = false
		decision.Reasons = append(decision.Reasons, "route does not cover all package zones")
	}
	return decision
}

func gramsToRoundedKg(grams int) int {
	if grams <= 0 {
		return 0
	}
	kg := grams / 1000
	if grams%1000 != 0 {
		kg++
	}
	return kg
}

func routeCoversAll(routeZones, packageZones []string) bool {
	allowed := make(map[string]bool, len(routeZones))
	for _, zone := range routeZones {
		allowed[zone] = true
	}
	for _, zone := range packageZones {
		if !allowed[zone] {
			return false
		}
	}
	return true
}
