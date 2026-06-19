package storage

// DocCommits returns path -> commit for every indexed doc in a repo (LDS-17).
func (m *Memory) DocCommits(slug string) map[string]string {
	out := map[string]string{}
	for _, c := range m.chunks {
		if c.Repo.Slug() == slug {
			out[c.Path] = c.Commit
		}
	}
	return out
}

// DeleteDoc removes all chunks of one doc; returns how many were removed.
func (m *Memory) DeleteDoc(slug, path string) int {
	kept := m.chunks[:0]
	removed := 0
	for _, c := range m.chunks {
		if c.Repo.Slug() == slug && c.Path == path {
			removed++
			continue
		}
		kept = append(kept, c)
	}
	m.chunks = kept
	return removed
}
