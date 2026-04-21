package abtest

import (
	"testing"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/model"
)

func TestGetMessageForVariant(t *testing.T) {
	e := &ABTestEngine{}
	insight := &model.Insight{
		Title:       "Test Title",
		Description: "Test Description",
	}

	tests := []struct {
		name          string
		variant       string
		expectedTitle string
		expectedBody  string
	}{
		{
			name:          "Variant A (Control)",
			variant:       "A",
			expectedTitle: "Test Title",
			expectedBody:  "Test Description",
		},
		{
			name:          "Variant B (Experiment)",
			variant:       "B",
			expectedTitle: "🚀 Test Title",
			expectedBody:  "Test Description Check it out now!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, body := e.GetMessageForVariant(insight, tt.variant)
			if title != tt.expectedTitle {
				t.Errorf("GetMessageForVariant() title = %v, want %v", title, tt.expectedTitle)
			}
			if body != tt.expectedBody {
				t.Errorf("GetMessageForVariant() body = %v, want %v", body, tt.expectedBody)
			}
		})
	}
}
