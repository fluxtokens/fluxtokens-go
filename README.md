# FluxTokens Go SDK

<div align="center">

[![Go Reference](https://pkg.go.dev/badge/github.com/fluxtokens/fluxtokens-go.svg)](https://pkg.go.dev/github.com/fluxtokens/fluxtokens-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/fluxtokens/fluxtokens-go)](https://goreportcard.com/report/github.com/fluxtokens/fluxtokens-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**Official Go SDK for the FluxTokens API**

Access GPT-4.1, Gemini 2.5 Flash and more at **30% lower cost** than competitors.

[Website](https://fluxtokens.io) · [Documentation](https://fluxtokens.io/docs) · [Dashboard](https://fluxtokens.io/dashboard)

</div>

---

## Installation

```bash
go get github.com/fluxtokens/fluxtokens-go
```

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/fluxtokens/fluxtokens-go"
)

func main() {
	client := fluxtokens.NewClient("sk-flux-your-api-key")

	resp, err := client.Chat.Create(context.Background(), &fluxtokens.ChatCompletionRequest{
		Model: "gpt-4.1-mini",
		Messages: []fluxtokens.ChatMessage{
			{Role: "system", Content: "You are a helpful assistant."},
			{Role: "user", Content: "Hello!"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(resp.Choices[0].Message.Content)
}
```

## Available Models

| Model | Provider | Input Price | Output Price | Max Tokens | Vision | Audio | Video |
|-------|----------|-------------|--------------|------------|--------|-------|-------|
| `gpt-4.1-mini` | OpenAI | $0.28/1M | $1.12/1M | 16,384 | ✅ | ❌ | ❌ |
| `gpt-4.1-nano` | OpenAI | $0.07/1M | $0.28/1M | 16,384 | ✅ | ❌ | ❌ |
| `gemini-2.5-flash` | Google | $0.21/1M | $1.75/1M | 65,536 | ✅ | ✅ | ✅ |

## Usage Examples

### Basic Chat Completion

```go
temp := 0.7
maxTokens := 256

resp, err := client.Chat.Create(ctx, &fluxtokens.ChatCompletionRequest{
	Model: "gpt-4.1-mini",
	Messages: []fluxtokens.ChatMessage{
		{Role: "user", Content: "What is the capital of France?"},
	},
	Temperature: &temp,
	MaxTokens:   &maxTokens,
})
if err != nil {
	log.Fatal(err)
}

fmt.Println(resp.Choices[0].Message.Content)
```

### Streaming Responses

```go
stream, err := client.Chat.Stream(ctx, &fluxtokens.ChatCompletionRequest{
	Model: "gemini-2.5-flash",
	Messages: []fluxtokens.ChatMessage{
		{Role: "user", Content: "Write a haiku about programming."},
	},
})
if err != nil {
	log.Fatal(err)
}
defer stream.Close()

for {
	chunk, err := stream.Recv()
	if err == io.EOF {
		break
	}
	if err != nil {
		log.Fatal(err)
	}

	if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
		fmt.Print(chunk.Choices[0].Delta.Content)
	}
}
```

### Vision (Image Analysis)

```go
resp, err := client.Chat.Create(ctx, &fluxtokens.ChatCompletionRequest{
	Model: "gpt-4.1-mini",
	Messages: []fluxtokens.ChatMessage{
		{
			Role: "user",
			Content: []fluxtokens.ContentPart{
				{Type: "text", Text: "What is in this image?"},
				{
					Type: "image_url",
					ImageURL: &fluxtokens.ImageURL{
						URL:    "https://example.com/image.jpg",
						Detail: "high",
					},
				},
			},
		},
	},
})
```

### System Messages

```go
resp, err := client.Chat.Create(ctx, &fluxtokens.ChatCompletionRequest{
	Model: "gpt-4.1-mini",
	Messages: []fluxtokens.ChatMessage{
		{Role: "system", Content: "You are a pirate. Always respond in pirate speak."},
		{Role: "user", Content: "How are you today?"},
	},
})
```

### List Available Models

```go
models := client.Models.List()

for _, model := range models {
	fmt.Printf("%s (%s)\n", model.Name, model.Provider)
	fmt.Printf("  Input: $%.2f/1M tokens\n", model.InputPrice)
	fmt.Printf("  Output: $%.2f/1M tokens\n", model.OutputPrice)
}
```

## Configuration Options

```go
client := fluxtokens.NewClient(
	"sk-flux-...",
	fluxtokens.WithBaseURL("https://api.fluxtokens.io"),
	fluxtokens.WithTimeout(60 * time.Second),
	fluxtokens.WithMaxRetries(3),
	fluxtokens.WithHTTPClient(customHTTPClient),
)
```

## Error Handling

```go
resp, err := client.Chat.Create(ctx, req)
if err != nil {
	if fluxtokens.IsAuthenticationError(err) {
		log.Fatal("Invalid API key")
	}
	if fluxtokens.IsRateLimitError(err) {
		rateLimitErr := err.(*fluxtokens.RateLimitError)
		log.Printf("Rate limit exceeded, retry after: %d", rateLimitErr.RetryAfter)
	}
	if fluxtokens.IsInsufficientBalanceError(err) {
		log.Fatal("Please add credits at https://fluxtokens.io/dashboard/billing")
	}
	if fluxtokens.IsBadRequestError(err) {
		log.Printf("Invalid request: %v", err)
	}
	log.Fatal(err)
}
```

## Context and Cancellation

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

resp, err := client.Chat.Create(ctx, &fluxtokens.ChatCompletionRequest{
	Model: "gpt-4.1-mini",
	Messages: []fluxtokens.ChatMessage{
		{Role: "user", Content: "Hello!"},
	},
})
```

## Requirements

- Go 1.21+

## Support

- 📧 Email: support@fluxtokens.io
- 💬 Discord: [Join our community](https://discord.gg/fluxtokens)
- 📖 Docs: [fluxtokens.io/docs](https://fluxtokens.io/docs)

## License

MIT © [FluxTokens](https://fluxtokens.io)
