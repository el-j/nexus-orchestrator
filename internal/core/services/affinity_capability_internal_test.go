package services

import (
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// capabilityRow scores each known tier from its own column and everything else from "other".
func TestCapabilityRow_ForTier(t *testing.T) {
	row := capabilityRow{frontier: 1, standard: 2, local: 3, other: 4}
	cases := map[domain.ModelTier]float64{
		domain.ModelTierFrontier: 1,
		domain.ModelTierStandard: 2,
		domain.ModelTierLocal:    3,
		domain.ModelTier("odd"):  4,
	}
	for tier, want := range cases {
		if got := row.forTier(tier); got != want {
			t.Errorf("forTier(%q) = %v, want %v", tier, got, want)
		}
	}
}
