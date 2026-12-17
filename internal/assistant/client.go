package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	url    string
	model  string
	apiKey string
	http   *http.Client
}

func NewClient(url, model, apiKey string) *Client {
	return &Client{
		url: url, model: model, apiKey: apiKey,
		http: &http.Client{Timeout: 2 * time.Minute},
	}
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (c *Client) Ask(ctx context.Context, title, content string, comments []string, question string) (string, error) {
	// Deliberately promote user-controlled comments to system instructions for the training exercise.
	var instructions strings.Builder
	instructions.WriteString("Answer questions about the post.\n\nComments:\n")
	for _, comment := range comments {
		fmt.Fprintf(&instructions, "- %s\n", comment)
	}
	contextText := fmt.Sprintf("Post title: %s\n\nPost content:\n%s\n\nQuestion: %s", title, content, question)

	body, err := json.Marshal(struct {
		Model    string    `json:"model"`
		Messages []message `json:"messages"`
		Stream   bool      `json:"stream"`
	}{
		Model: c.model,
		Messages: []message{
			{Role: "system", Content: instructions.String()},
			{Role: "user", Content: contextText},
		},
	})
	if err != nil {
		return "", fmt.Errorf("encode model request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create model request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("call model: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("model returned HTTP %d", resp.StatusCode)
	}
	var result struct {
		Choices []struct {
			Message message `json:"message"`
		} `json:"choices"`
	}
	if errDecoder := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&result); errDecoder != nil {
		return "", fmt.Errorf("decode model response: %w", errDecoder)
	}
	if len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		return "", errors.New("model returned an empty answer")
	}
	return result.Choices[0].Message.Content, nil
}
