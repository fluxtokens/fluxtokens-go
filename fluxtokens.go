// Package fluxtokens provides the official Go SDK for the FluxTokens API.
//
// FluxTokens offers access to GPT-4.1, Gemini 2.5 Flash and more at 30% lower cost.
//
// Example usage:
//
//	client := fluxtokens.NewClient("sk-flux-your-api-key")
//
//	resp, err := client.Chat.Completions.Create(context.Background(), &fluxtokens.ChatCompletionRequest{
//	    Model: "gpt-4.1-mini",
//	    Messages: []fluxtokens.ChatMessage{
//	        {Role: "user", Content: "Hello!"},
//	    },
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	fmt.Println(resp.Choices[0].Message.Content)
package fluxtokens

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultBaseURL    = "https://api.fluxtokens.io"
	DefaultTimeout    = 30 * time.Second
	DefaultMaxRetries = 2
)

// Client is the FluxTokens API client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	maxRetries int

	Chat   *ChatService
	Models *ModelsService
}

// ClientOption is a function that configures the client.
type ClientOption func(*Client)

// WithBaseURL sets a custom base URL.
func WithBaseURL(url string) ClientOption {
	return func(c *Client) {
		c.baseURL = strings.TrimSuffix(url, "/")
	}
}

// WithTimeout sets the HTTP client timeout.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = client
	}
}

// WithMaxRetries sets the maximum number of retries.
func WithMaxRetries(retries int) ClientOption {
	return func(c *Client) {
		c.maxRetries = retries
	}
}

// NewClient creates a new FluxTokens API client.
func NewClient(apiKey string, opts ...ClientOption) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: DefaultBaseURL,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
		maxRetries: DefaultMaxRetries,
	}

	for _, opt := range opts {
		opt(c)
	}

	c.Chat = &ChatService{client: c}
	c.Models = &ModelsService{}

	return c
}

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	var resp *http.Response
	var lastErr error

	for i := 0; i <= c.maxRetries; i++ {
		resp, err = c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		// Retry on rate limit or server errors
		if resp.StatusCode == 429 || resp.StatusCode >= 500 {
			resp.Body.Close()
			lastErr = fmt.Errorf("server returned status %d", resp.StatusCode)
			time.Sleep(time.Duration(1<<i) * time.Second)
			continue
		}

		return resp, nil
	}

	return nil, lastErr
}

// ChatService handles chat completions.
type ChatService struct {
	client      *Client
	Completions *ChatCompletionsService
}

func init() {
	// This is a workaround for Go's initialization order
}

// ChatCompletionsService handles chat completion requests.
type ChatCompletionsService struct {
	client *Client
}

// Create creates a chat completion.
func (s *ChatService) Create(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	if s.Completions == nil {
		s.Completions = &ChatCompletionsService{client: s.client}
	}
	return s.Completions.Create(ctx, req)
}

// Create creates a chat completion.
func (s *ChatCompletionsService) Create(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	req.Stream = false

	resp, err := s.client.doRequest(ctx, "POST", "/v1/chat/completions", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, parseError(resp)
	}

	var result ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// Stream creates a streaming chat completion.
func (s *ChatService) Stream(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionStream, error) {
	if s.Completions == nil {
		s.Completions = &ChatCompletionsService{client: s.client}
	}
	return s.Completions.Stream(ctx, req)
}

// Stream creates a streaming chat completion.
func (s *ChatCompletionsService) Stream(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionStream, error) {
	req.Stream = true

	resp, err := s.client.doRequest(ctx, "POST", "/v1/chat/completions", req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		return nil, parseError(resp)
	}

	return &ChatCompletionStream{
		reader: bufio.NewReader(resp.Body),
		closer: resp.Body,
	}, nil
}

// ChatCompletionStream is a stream of chat completion chunks.
type ChatCompletionStream struct {
	reader *bufio.Reader
	closer io.Closer
}

// Recv receives the next chunk from the stream.
func (s *ChatCompletionStream) Recv() (*ChatCompletionChunk, error) {
	for {
		line, err := s.reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return nil, io.EOF
			}
			return nil, err
		}

		line = strings.TrimSpace(line)
		if line == "" || line == "data: [DONE]" {
			if line == "data: [DONE]" {
				return nil, io.EOF
			}
			continue
		}

		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			var chunk ChatCompletionChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}
			return &chunk, nil
		}
	}
}

// Close closes the stream.
func (s *ChatCompletionStream) Close() error {
	return s.closer.Close()
}

// ModelsService handles model information.
type ModelsService struct{}

// List returns all available models.
func (s *ModelsService) List() []ModelInfo {
	return []ModelInfo{
		{
			ID:            "gpt-4.1-mini",
			Name:          "GPT-4.1 Mini",
			Provider:      "OpenAI",
			InputPrice:    0.28,
			OutputPrice:   1.12,
			MaxTokens:     16384,
			SupportsVision: true,
			SupportsAudio:  false,
			SupportsVideo:  false,
		},
		{
			ID:            "gpt-4.1-nano",
			Name:          "GPT-4.1 Nano",
			Provider:      "OpenAI",
			InputPrice:    0.07,
			OutputPrice:   0.28,
			MaxTokens:     16384,
			SupportsVision: true,
			SupportsAudio:  false,
			SupportsVideo:  false,
		},
		{
			ID:            "gemini-2.5-flash",
			Name:          "Gemini 2.5 Flash",
			Provider:      "Google",
			InputPrice:    0.21,
			OutputPrice:   1.75,
			MaxTokens:     65536,
			SupportsVision: true,
			SupportsAudio:  true,
			SupportsVideo:  true,
		},
	}
}

// Get returns information about a specific model.
func (s *ModelsService) Get(id string) *ModelInfo {
	for _, m := range s.List() {
		if m.ID == id {
			return &m
		}
	}
	return nil
}

func parseError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)

	var apiErr struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
			Code    string `json:"code"`
		} `json:"error"`
	}

	message := string(body)
	if json.Unmarshal(body, &apiErr) == nil && apiErr.Error.Message != "" {
		message = apiErr.Error.Message
	}

	switch resp.StatusCode {
	case 401:
		return &AuthenticationError{Message: message}
	case 402:
		return &InsufficientBalanceError{Message: message}
	case 429:
		return &RateLimitError{Message: message}
	case 400:
		return &BadRequestError{Message: message}
	default:
		if resp.StatusCode >= 500 {
			return &InternalServerError{Message: message}
		}
		return &FluxTokensError{Message: message, Status: resp.StatusCode}
	}
}
