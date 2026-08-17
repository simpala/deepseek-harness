package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ModelStatus struct {
	Value string `json:"value"`
}

type ModelInfo struct {
	ID     string      `json:"id"`
	Status ModelStatus `json:"status"`
}

type ModelsResponse struct {
	Data []ModelInfo `json:"data"`
}

func GetLoadedModel(baseURL string) (string, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(fmt.Sprintf("%s/models", baseURL))
	if err != nil {
		return "", fmt.Errorf("local LLM server unreachable at %s: %w. Please ensure the server is running", baseURL, err)
	}
	defer resp.Body.Close()

	var models ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&models); err != nil {
		return "", fmt.Errorf("failed to parse models: %w", err)
	}

	for _, m := range models.Data {
		if m.Status.Value == "loaded" {
			return m.ID, nil
		}
	}
	return "Default", nil
}

func GetAllModels(baseURL string) ([]ModelInfo, error) {
	resp, err := http.Get(fmt.Sprintf("%s/models", baseURL))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var res ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return res.Data, nil
}
