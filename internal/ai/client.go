package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	APIKey string
	Model string
	HTTPClient *http.Client
}

type request struct {
	Model string `json:"model"`
	Messages []message `json:"messages"`
	Temperature float64 `json:"temperature"`
}
type message struct { Role string `json:"role"`; Content string `json:"content"` }
type response struct { Choices []struct { Message message `json:"message"` } `json:"choices"` }

func (c Client) Configured() bool { return strings.TrimSpace(c.BaseURL) != "" && strings.TrimSpace(c.APIKey) != "" && strings.TrimSpace(c.Model) != "" }

func (c Client) Ask(ctx context.Context, userPrompt string) (string, error) {
	if !c.Configured() { return "", fmt.Errorf("AI belum dikonfigurasi. Atur AVISHA_AI_BASE_URL, AVISHA_AI_API_KEY, dan AVISHA_AI_MODEL") }
	base := strings.TrimRight(c.BaseURL, "/")
	if !strings.HasSuffix(base, "/chat/completions") { base += "/chat/completions" }
	body, err := json.Marshal(request{Model:c.Model, Temperature:0.2, Messages:[]message{
		{Role:"system", Content:"You are AViSha PIO Agent, an assistant for PlatformIO and embedded development. Answer in the user's language. You may explain commands and suggest code, but never claim to have executed tools. Never ask the application to execute arbitrary shell commands."},
		{Role:"user", Content:userPrompt},
	}})
	if err != nil { return "", err }
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base, bytes.NewReader(body))
	if err != nil { return "", err }
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	client := c.HTTPClient
	if client == nil { client = &http.Client{Timeout:60*time.Second} }
	resp, err := client.Do(req)
	if err != nil { return "", fmt.Errorf("AI request gagal: %w", err) }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 { return "", fmt.Errorf("AI provider mengembalikan HTTP %d", resp.StatusCode) }
	var decoded response
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil { return "", fmt.Errorf("respons AI tidak valid: %w", err) }
	if len(decoded.Choices) == 0 { return "", fmt.Errorf("respons AI tidak berisi jawaban") }
	return decoded.Choices[0].Message.Content, nil
}
