// Package chunk turns a markdown Document into retrievable Chunks (LDS-7).
// Rules (ADR-007): split on heading boundaries; never split inside a code fence;
// prepend the heading breadcrumb to each chunk's content for context; parse
// frontmatter into structured fields rather than embedding it as text.
package chunk

import (
	"fmt"
	"strings"
	"time"

	"github.com/yourorg/lodestar/internal/core"
)

// Chunk splits one document. Pure function, no I/O — the part of the spine that
// is fully real in the skeleton.
func Chunk(doc core.Document) []core.Chunk {
	fm, body := parseFrontmatter(doc.Content)

	docType := classify(doc.Path, fm)
	tags := parseTags(fm["tags"])
	modAt := doc.ModifiedAt
	if d, ok := parseDate(fm["updated"], fm["date"]); ok {
		modAt = d
	}

	type section struct {
		path  []string
		lines []string
	}
	var sections []section
	var stack []string // heading text by level-1 index
	cur := section{path: nil}
	inFence := false

	flush := func() {
		if strings.TrimSpace(strings.Join(cur.lines, "\n")) != "" {
			sections = append(sections, cur)
		}
	}

	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			cur.lines = append(cur.lines, line)
			continue
		}
		if !inFence && strings.HasPrefix(trimmed, "#") {
			level := 0
			for level < len(trimmed) && trimmed[level] == '#' {
				level++
			}
			title := strings.TrimSpace(trimmed[level:])
			flush()
			if level <= len(stack) {
				stack = stack[:level-1]
			}
			for len(stack) < level-1 {
				stack = append(stack, "")
			}
			stack = append(stack, title)
			path := make([]string, len(stack))
			copy(path, stack)
			cur = section{path: path}
			continue
		}
		cur.lines = append(cur.lines, line)
	}
	flush()

	var out []core.Chunk
	for i, s := range sections {
		breadcrumb := strings.Join(s.path, " > ")
		text := strings.TrimSpace(strings.Join(s.lines, "\n"))
		content := text
		if breadcrumb != "" {
			content = breadcrumb + "\n\n" + text
		}
		out = append(out, core.Chunk{
			ID:          fmt.Sprintf("%s@%s#%d", doc.Repo.Slug(), doc.Path, i),
			Repo:        doc.Repo,
			Path:        doc.Path,
			Commit:      doc.Commit,
			HeadingPath: s.path,
			Content:     content,
			DocType:     docType,
			Tags:        tags,
			Visibility:  doc.Repo.Visibility,
			ModifiedAt:  modAt,
		})
	}
	return out
}

func classify(path string, fm map[string]string) core.DocType {
	if t, ok := map[string]core.DocType{
		"readme": core.DocReadme, "usage": core.DocUsage, "adr": core.DocADR,
		"api": core.DocAPI, "guide": core.DocGuide,
	}[strings.ToLower(strings.Trim(fm["type"], `"'`))]; ok {
		return t
	}
	p := strings.ToLower(path)
	switch {
	case strings.Contains(p, "readme"):
		return core.DocReadme
	case strings.Contains(p, "usage") || strings.Contains(p, "agentic_use"):
		return core.DocUsage
	case strings.Contains(p, "/adr") || strings.Contains(p, "decision"):
		return core.DocADR
	case strings.Contains(p, "api"):
		return core.DocAPI
	case strings.Contains(p, "guide") || strings.Contains(p, "docs/"):
		return core.DocGuide
	}
	return core.DocOther
}

func parseDate(vals ...string) (time.Time, bool) {
	for _, v := range vals {
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if v == "" {
			continue
		}
		for _, layout := range []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04:05"} {
			if t, err := time.Parse(layout, v); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}
