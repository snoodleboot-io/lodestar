package model

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPEmbedAndGenerate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/embeddings":
			var req struct {
				Input []string `json:"input"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			out := map[string]any{"data": []any{}}
			data := make([]map[string]any, len(req.Input))
			for i := range req.Input {
				data[i] = map[string]any{"embedding": []float32{0.1, 0.2, 0.3}}
			}
			out["data"] = data
			_ = json.NewEncoder(w).Encode(out)
		case "/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{"message": map[string]string{"content": "rotation is automatic [1]"}}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	rt := NewHTTP(srv.URL, "test-embed")
	ctx := context.Background()

	vecs, err := rt.Embed(ctx, []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(vecs) != 2 || len(vecs[0]) != 3 {
		t.Fatalf("bad embeddings shape: %v", vecs)
	}
	if rt.Dim() != 3 {
		t.Fatalf("Dim() should learn from response, got %d", rt.Dim())
	}
	ans, err := rt.Generate(ctx, "how do tokens rotate?")
	if err != nil {
		t.Fatal(err)
	}
	if ans != "rotation is automatic [1]" {
		t.Fatalf("unexpected generation: %q", ans)
	}
}
