package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type OpenRouterPricing struct {
	Prompt     interface{} `json:"prompt"`
	Completion interface{} `json:"completion"`
}

type OpenRouterModel struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Pricing OpenRouterPricing `json:"pricing"`
}

type OpenRouterModelsResponse struct {
	Data []OpenRouterModel `json:"data"`
}

func isZeroPricing(v interface{}) bool {
	if v == nil {
		return false
	}
	switch val := v.(type) {
	case string:
		trimmed := strings.TrimSpace(val)
		return trimmed == "0" || trimmed == "0.0" || trimmed == "0.00" || trimmed == "0.000" || trimmed == "0.0000"
	case float64:
		return val == 0.0
	case float32:
		return val == 0.0
	case int:
		return val == 0
	case int64:
		return val == 0
	}
	return false
}

func (m *OpenRouterModel) IsFree() bool {
	if strings.HasSuffix(m.ID, ":free") || strings.Contains(m.ID, "/free") {
		return true
	}
	return isZeroPricing(m.Pricing.Prompt) && isZeroPricing(m.Pricing.Completion)
}

func GetOpenRouterFreeModels(apiKey string) ([]OpenRouterModel, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", "https://openrouter.ai/api/v1/models", nil)
	if err != nil {
		return nil, err
	}
	if apiKey != "" && apiKey != "none" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to contact OpenRouter API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenRouter API returned status %s", resp.Status)
	}

	var res OpenRouterModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("failed to parse OpenRouter response: %w", err)
	}

	var freeModels []OpenRouterModel
	for _, m := range res.Data {
		if m.IsFree() {
			freeModels = append(freeModels, m)
		}
	}

	return freeModels, nil
}
