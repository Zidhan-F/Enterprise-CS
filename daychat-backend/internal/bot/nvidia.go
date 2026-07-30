// Package bot implements the first-line automated responder and NVIDIA LLM integration.
package bot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	NvidiaAPIURL       = "https://integrate.api.nvidia.com/v1/chat/completions"
	DefaultNvidiaModel = "meta/llama-3.1-8b-instruct"
	DefaultApiKey      = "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"
)

// Supported Free NVIDIA NIM Models
var AvailableNvidiaModels = []map[string]string{
	{"id": "minimaxai/minimax-m3", "name": "MiniMax M3 (Multimodal MoE)", "provider": "MiniMax"},
	{"id": "meta/llama-3.1-8b-instruct", "name": "Meta Llama 3.1 8B (Super Fast)", "provider": "Meta"},
	{"id": "meta/llama-3.3-70b-instruct", "name": "Meta Llama 3.3 70B (Recommended)", "provider": "Meta"},
	{"id": "meta/llama-3.1-405b-instruct", "name": "Meta Llama 3.1 405B (Flagship)", "provider": "Meta"},
	{"id": "deepseek-ai/deepseek-r1", "name": "DeepSeek R1 (Reasoning)", "provider": "DeepSeek"},
	{"id": "mistralai/mistral-7b-instruct-v0.3", "name": "Mistral 7B Instruct", "provider": "Mistral"},
	{"id": "qwen/qwen2.5-72b-instruct", "name": "Qwen 2.5 72B", "provider": "Alibaba Qwen"},
}

var FallbackModels = []string{
	"minimaxai/minimax-m3",
	"meta/llama-3.1-8b-instruct",
	"mistralai/mistral-7b-instruct-v0.3",
	"meta/llama-3.3-70b-instruct",
}

type nvidiaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type nvidiaChatRequest struct {
	Model       string          `json:"model"`
	Messages    []nvidiaMessage `json:"messages"`
	Temperature float64         `json:"temperature"`
	MaxTokens   int             `json:"max_tokens"`
}

type nvidiaChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// GetNvidiaAPIKey returns the active NVIDIA API Key from ENV or default fallback.
func GetNvidiaAPIKey() string {
	key := os.Getenv("NVIDIA_API_KEY")
	if key != "" {
		return key
	}
	return DefaultApiKey
}

// QueryNvidiaLLM calls NVIDIA NIM LLM endpoint with automatic failover between models.
func QueryNvidiaLLM(userText string, modelName string) (string, error) {
	apiKey := GetNvidiaAPIKey()
	if modelName == "" {
		modelName = os.Getenv("NVIDIA_MODEL")
	}

	modelsToTry := []string{}
	if modelName != "" {
		modelsToTry = append(modelsToTry, modelName)
	}
	for _, m := range FallbackModels {
		if m != modelName {
			modelsToTry = append(modelsToTry, m)
		}
	}

	var lastErr error
	for _, targetModel := range modelsToTry {
		ans, err := querySingleNvidiaModel(apiKey, targetModel, userText)
		if err == nil && strings.TrimSpace(ans) != "" {
			return ans, nil
		}
		lastErr = err
		log.Printf("[NVIDIA AI WARN] Model %s failed/queued: %v. Trying next model...", targetModel, err)
	}

	return "", lastErr
}

func querySingleNvidiaModel(apiKey, modelName, userText string) (string, error) {
	systemPrompt := "Kamu adalah Bot AI Customer Support resmi untuk Dayantra Business OS. Jawablah pertanyaan pelanggan secara ramah, sopan, profesional, dan membantu dalam bahasa Indonesia."

	reqBody := nvidiaChatRequest{
		Model: modelName,
		Messages: []nvidiaMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userText},
		},
		Temperature: 0.6,
		MaxTokens:   512,
	}

	jsonBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request error: %w", err)
	}

	req, err := http.NewRequest("POST", NvidiaAPIURL, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return "", fmt.Errorf("create request error: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	log.Printf("[NVIDIA AI] Querying model %s for: %q", modelName, userText)

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[NVIDIA AI ERROR] HTTP request failed (%s): %v", modelName, err)
		return "", fmt.Errorf("http request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		buf := new(bytes.Buffer)
		buf.ReadFrom(resp.Body)
		log.Printf("[NVIDIA AI ERROR] HTTP %d (%s): %s", resp.StatusCode, modelName, buf.String())
		return "", fmt.Errorf("nvidia api status %d: %s", resp.StatusCode, buf.String())
	}

	var chatResp nvidiaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		log.Printf("[NVIDIA AI ERROR] JSON decode failed (%s): %v", modelName, err)
		return "", fmt.Errorf("decode response error: %w", err)
	}

	if chatResp.Error != nil {
		log.Printf("[NVIDIA AI ERROR] API error (%s): %s", modelName, chatResp.Error.Message)
		return "", fmt.Errorf("nvidia api error: %s", chatResp.Error.Message)
	}

	if len(chatResp.Choices) > 0 {
		ans := strings.TrimSpace(chatResp.Choices[0].Message.Content)
		if ans != "" {
			log.Printf("[NVIDIA AI SUCCESS] Model %s responded (%d chars)", modelName, len(ans))
			return ans, nil
		}
	}

	return "", fmt.Errorf("no reply choices received from NVIDIA API")
}
