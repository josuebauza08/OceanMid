package ollama

import (
	"context"
	"fmt"
	"io"

	"github.com/ollama/ollama/api"
)

type Client struct {
	apiClient *api.Client
}

func NewClient() (*Client, error) {
	apiClient, err := api.ClientFromEnvironment()
	if err != nil {
		return nil, err
	}
	return &Client{apiClient: apiClient}, nil
}

func (c *Client) Ask(ctx context.Context, model string, prompt string, out io.Writer) error {
	req := &api.GenerateRequest{
		Model:  model,
		Prompt: prompt,
	}

	respFunc := func(resp api.GenerateResponse) error {
		fmt.Fprint(out, resp.Response)
		return nil
	}

	err := c.apiClient.Generate(ctx, req, respFunc)
	if err != nil {
		return fmt.Errorf("error generating response: %w", err)
	}

	fmt.Fprintln(out) // Add a newline at the end
	return nil
}
