package model

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// HTTP is the real model-runtime client (LDS-3). It speaks the OpenAI-compatible
// API exposed by TEI, Ollama, vLLM and the hosted providers, so swapping local
// for cloud is just a BaseURL change. Embeddings + generation are wired; Rerank
// falls back to lexical until a dedicated /rerank endpoint is configured.
type HTTP struct {
	BaseURL string
	Model   string
	APIKey  string // optional; never logged
	Client  *http.Client
	dim     int
}

func NewHTTP(baseURL, model string) *HTTP {
	return &HTTP{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Model:   model,
		Client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (h *HTTP) Dim() int { return h.dim }

func (h *HTTP) post(ctx context.Context, path string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.BaseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if h.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+h.APIKey)
	}
	resp, err := h.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("model runtime %s: status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (h *HTTP) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	var out struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := h.post(ctx, "/embeddings", map[string]any{"model": h.Model, "input": texts}, &out); err != nil {
		return nil, err
	}
	if len(out.Data) != len(texts) {
		return nil, fmt.Errorf("model runtime: got %d embeddings for %d inputs", len(out.Data), len(texts))
	}
	res := make([][]float32, len(out.Data))
	for i, d := range out.Data {
		res[i] = d.Embedding
	}
	if len(res) > 0 {
		h.dim = len(res[0])
	}
	return res, nil
}

func (h *HTTP) Generate(ctx context.Context, prompt string) (string, error) {
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	body := map[string]any{
		"model":       h.Model,
		"temperature": 0,
		"messages":    []map[string]string{{"role": "user", "content": prompt}},
	}
	if err := h.post(ctx, "/chat/completions", body, &out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("model runtime: empty completion")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}

func (h *HTTP) Rerank(_ context.Context, query string, docs []string) ([]int, error) {
	return lexicalRerank(query, docs), nil
}
