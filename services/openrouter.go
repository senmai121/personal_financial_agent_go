package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"personal-financial-agent/config"
	"personal-financial-agent/models"
)

type OpenRouterService struct {
	cfg    *config.Config
	client *http.Client
}

func NewOpenRouterService(cfg *config.Config) *OpenRouterService {
	return &OpenRouterService{cfg: cfg, client: &http.Client{}}
}

func (s *OpenRouterService) Chat(messages []models.OpenRouterMessage) (string, error) {
	req := models.OpenRouterRequest{
		Model:       s.cfg.OpenRouterModel,
		Messages:    messages,
		MaxTokens:   2048,
		Temperature: 0.7,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.cfg.OpenRouterAPIKey)
	httpReq.Header.Set("HTTP-Referer", "https://personal-financial-agent.local")
	httpReq.Header.Set("X-Title", "Personal Financial Agent")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	log.Printf("[OpenRouter] %d %s", resp.StatusCode, resp.Status)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("OpenRouter error %d: %s", resp.StatusCode, string(respBody))
	}

	var result models.OpenRouterResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("failed to parse OpenRouter response: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("OpenRouter returned empty response")
	}

	return result.Choices[0].Message.Content, nil
}
