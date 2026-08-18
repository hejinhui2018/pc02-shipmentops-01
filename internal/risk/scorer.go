package risk

import (
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type Scorer struct {
	policy Policy
	now    func() time.Time
}

func NewScorer(policy Policy, now func() time.Time) *Scorer { return &Scorer{policy: policy, now: now} }

func (s *Scorer) Score(shipment domain.Shipment) domain.RiskProfile {
	value, reasons := s.policy.Evaluate(shipment)
	band := "low"
	if value >= 70 {
		band = "high"
	} else if value >= 40 {
		band = "medium"
	}
	return domain.RiskProfile{Score: value, Band: band, Reasons: reasons, Calculated: s.now().UTC()}
}

func (s *Scorer) Apply(shipment *domain.Shipment) {
	shipment.Risk = s.Score(*shipment)
	shipment.UpdatedAt = s.now().UTC()
	shipment.Version++
}
