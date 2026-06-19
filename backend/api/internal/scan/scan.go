// Package scan is secret detection on the ingestion path (ADR-012 / LDS-8).
// Files with findings are quarantined before chunking, never indexed.
// The SEC lane can swap these regexes for the gitleaks engine.
package scan

import "regexp"

type Finding struct {
	Rule string
	Line int
}

var rules = []struct {
	name string
	re   *regexp.Regexp
}{
	{"aws-access-key", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{"github-pat", regexp.MustCompile(`ghp_[0-9A-Za-z]{36}`)},
	{"private-key", regexp.MustCompile(`-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----`)},
	{"generic-secret", regexp.MustCompile(`(?i)(api[_-]?key|secret|token|password)\s*[:=]\s*['"][^'"]{8,}['"]`)},
}

// Scan returns findings; empty means clean.
func Scan(content string) []Finding {
	var f []Finding
	line := 1
	start := 0
	for i := 0; i <= len(content); i++ {
		if i == len(content) || content[i] == '\n' {
			seg := content[start:i]
			for _, r := range rules {
				if r.re.MatchString(seg) {
					f = append(f, Finding{Rule: r.name, Line: line})
				}
			}
			line++
			start = i + 1
		}
	}
	return f
}
