// Package model is the model-runtime seam (ADR-004 / LDS-3). The binary talks to
// a runtime over this interface; swap the stub for an HTTP client to TEI/Ollama
// or a cloud endpoint without touching any caller. (Frozen contract.)
package model

import "context"

type Runtime interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	Rerank(ctx context.Context, query string, docs []string) ([]int, error)
	Generate(ctx context.Context, prompt string) (string, error)
	Dim() int
}
