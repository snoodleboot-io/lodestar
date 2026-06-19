// Package query is retrieve -> (rerank) -> generate, returning a grounded answer
// with citations (LDS-10/11). Below the confidence floor it declines to answer
// rather than guessing.
package query

import (
	"context"
	"fmt"
	"strings"

	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/storage"
)

const groundedFloor = 0.05

func Answer(ctx context.Context, q string, rt model.Runtime, st storage.Store, f storage.Filter) (core.Answer, error) {
	qv, err := rt.Embed(ctx, []string{q})
	if err != nil {
		return core.Answer{}, err
	}
	hits, denseTop, err := Retrieve(ctx, q, qv[0], rt, st, 6, f)
	if err != nil {
		return core.Answer{}, err
	}
	if len(hits) == 0 || denseTop < groundedFloor {
		return core.Answer{Text: "No grounded answer — nothing in the indexed docs is a close enough match.", Grounded: false}, nil
	}

	top := hits
	if len(top) > 3 {
		top = top[:3]
	}

	var ctxLines []string
	var cites []core.Chunk
	for i, h := range top {
		first := firstSentence(h.Chunk.Content)
		ctxLines = append(ctxLines, fmt.Sprintf("[%d] %s", i+1, first))
		cites = append(cites, h.Chunk)
	}
	prompt := fmt.Sprintf("Answer the question using only the context. Cite with [n].\nQUESTION: %s\nCONTEXT:\n%s\n", q, strings.Join(ctxLines, "\n"))
	text, err := rt.Generate(ctx, prompt)
	if err != nil {
		return core.Answer{}, err
	}
	return core.Answer{Text: text, Citations: cites, Grounded: true}, nil
}

func firstSentence(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 { // drop breadcrumb line
		if strings.Count(s[:i], " ") < 6 {
			s = strings.TrimSpace(s[i+1:])
		}
	}
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return s[:i+1]
	}
	if len(s) > 160 {
		return s[:160]
	}
	return s
}
