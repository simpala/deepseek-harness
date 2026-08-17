package client

import (
	"testing"
)

func TestIsFree(t *testing.T) {
	tests := []struct {
		name     string
		model    OpenRouterModel
		expected bool
	}{
		{
			name: "Ends with :free",
			model: OpenRouterModel{
				ID: "google/gemini-2.5-flash-8b-instruct:free",
			},
			expected: true,
		},
		{
			name: "Contains /free",
			model: OpenRouterModel{
				ID: "openrouter/free",
			},
			expected: true,
		},
		{
			name: "Zero pricing as string",
			model: OpenRouterModel{
				ID: "some-model",
				Pricing: OpenRouterPricing{
					Prompt:     "0",
					Completion: "0.0",
				},
			},
			expected: true,
		},
		{
			name: "Zero pricing as float64",
			model: OpenRouterModel{
				ID: "some-model-float",
				Pricing: OpenRouterPricing{
					Prompt:     0.0,
					Completion: 0.0,
				},
			},
			expected: true,
		},
		{
			name: "Zero pricing as int",
			model: OpenRouterModel{
				ID: "some-model-int",
				Pricing: OpenRouterPricing{
					Prompt:     0,
					Completion: 0,
				},
			},
			expected: true,
		},
		{
			name: "Non-free model by pricing",
			model: OpenRouterModel{
				ID: "some-paid-model",
				Pricing: OpenRouterPricing{
					Prompt:     "0.0001",
					Completion: "0.0002",
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.model.IsFree()
			if got != tt.expected {
				t.Errorf("IsFree() = %v, want %v", got, tt.expected)
			}
		})
	}
}
