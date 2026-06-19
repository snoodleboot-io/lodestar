//go:build !gitclone

package provider

import (
	"context"
	"errors"

	"github.com/yourorg/lodestar/internal/core"
)

// Default build: FetchDocs is stubbed. Build with -tags gitclone for the real
// go-git implementation (LDS-6).
func (g *GitHub) FetchDocs(context.Context, core.Repo) ([]core.Document, error) {
	return nil, errors.New("github FetchDocs: build with -tags gitclone (LDS-6) for the real sparse checkout")
}
