package providertest

import (
	"testing"

	"github.com/yourorg/lodestar/internal/provider"
)

// The Sample provider must satisfy the contract end to end.
func TestSampleProviderConforms(t *testing.T) {
	RunConformance(t, provider.NewSample(), "acme")
}
