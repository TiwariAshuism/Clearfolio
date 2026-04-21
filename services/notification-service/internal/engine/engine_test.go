package engine

import (
	"testing"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/model"
)

func TestIsEligible(t *testing.T) {
	e := &DecisionEngine{}

	tests := []struct {
		name     string
		insight  *model.Insight
		expected bool
	}{
		{
			name: "High severity is eligible",
			insight: &model.Insight{
				Severity: model.SeverityHigh,
			},
			expected: true,
		},
		{
			name: "Tax spike is eligible",
			insight: &model.Insight{
				Type:     "tax_spike",
				Severity: model.SeverityMedium,
			},
			expected: true,
		},
		{
			name: "Large loss is eligible",
			insight: &model.Insight{
				Type:     "large_loss",
				Severity: model.SeverityLow,
			},
			expected: true,
		},
		{
			name: "Generic low severity is not eligible",
			insight: &model.Insight{
				Type:     "generic",
				Severity: model.SeverityLow,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := e.isEligible(tt.insight); got != tt.expected {
				t.Errorf("isEligible() = %v, want %v", got, tt.expected)
			}
		})
	}
}
