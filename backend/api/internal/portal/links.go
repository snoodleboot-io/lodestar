// Package portal serves the federated docs portal API (LDS-21) and resolves
// cross-repo links (LDS-23).
package portal

import "regexp"

var mdLink = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)

// ResolveLinks rewrites markdown links that point at another charted repo's doc
// into portal links, so a reference from repo A to repo B resolves inside the
// portal (LDS-23). known reports whether a "provider:owner/name" slug is charted.
// Links to unknown targets or plain anchors are left untouched.
func ResolveLinks(md, currentSlug string, known func(slug string) bool) string {
	return mdLink.ReplaceAllStringFunc(md, func(m string) string {
		sub := mdLink.FindStringSubmatch(m)
		text, target := sub[1], sub[2]
		slug, path, ok := parseCrossRepo(target)
		if !ok {
			return m
		}
		if slug == "" {
			slug = currentSlug // same-repo doc-relative link
		}
		if !known(slug) {
			return m
		}
		return "[" + text + "](/portal?repo=" + slug + "&path=" + path + ")"
	})
}

// LinkTargets returns the (slug, path) of every markdown link in md that points at
// another charted doc; same-repo links resolve against currentSlug (LDS-23). These
// are the cross-reference edges of the star chart.
func LinkTargets(md, currentSlug string, known func(slug string) bool) [][2]string {
	var out [][2]string
	for _, m := range mdLink.FindAllStringSubmatch(md, -1) {
		slug, path, ok := parseCrossRepo(m[2])
		if !ok {
			continue
		}
		if slug == "" {
			slug = currentSlug
		}
		if !known(slug) {
			continue
		}
		out = append(out, [2]string{slug, path})
	}
	return out
}

// parseCrossRepo recognises "provider:owner/name/path..." and "owner/name/path...".
func parseCrossRepo(target string) (slug, path string, ok bool) {
	provRe := regexp.MustCompile(`^([a-z]+):([^/]+)/([^/]+)/(.+\.mdx?)$`)
	if mm := provRe.FindStringSubmatch(target); mm != nil {
		return mm[1] + ":" + mm[2] + "/" + mm[3], mm[4], true
	}
	return "", "", false
}
