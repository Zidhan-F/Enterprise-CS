package whatsapp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client handles sending WhatsApp messages to the gateway microservice.
type Client struct {
	GatewayURL    string
	WebhookSecret string
	HTTPClient    *http.Client
}

// SendMessagePayload represents the request payload sent to the WA gateway.
type SendMessagePayload struct {
	Phone    string `json:"phone"`
	Message  string `json:"message,omitempty"`
	ImageURL string `json:"imageUrl,omitempty"`
}

// NewClient creates a new WhatsApp Gateway client.
func NewClient(gatewayURL, webhookSecret string) *Client {
	return &Client{
		GatewayURL:    gatewayURL,
		WebhookSecret: webhookSecret,
		HTTPClient:    &http.Client{Timeout: 10 * time.Second},
	}
}

// SendMessage posts a message request to the WhatsApp Gateway.
func (c *Client) SendMessage(phone, message string) error {
	return c.SendMessageMedia(phone, message, "")
}

// SendMessageMedia posts a text or image message request to the WhatsApp Gateway.
func (c *Client) SendMessageMedia(phone, message, imageURL string) error {
	if c.GatewayURL == "" {
		return fmt.Errorf("whatsapp gateway url is not configured")
	}

	endpoint := c.GatewayURL + "/send-message"
	payload := SendMessagePayload{
		Phone:    phone,
		Message:  message,
		ImageURL: imageURL,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal wa payload: %w", err)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create wa request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.WebhookSecret != "" {
		req.Header.Set("X-Webhook-Secret", c.WebhookSecret)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to post wa message to gateway: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("wa gateway returned error status: %d", resp.StatusCode)
	}

	return nil
}
