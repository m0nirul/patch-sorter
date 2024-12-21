package patchgroup

import (
	"github.com/yourorg/patch-sorter/internal/patch"
)

// GroupByAuthor groups patches by author name correctly.
func GroupByAuthor(patches []patch.Patch) map[string][]patch.Patch {
	grouped := make(map[string][]patch.Patch)
	for _, p := range patches {
		author := p.Author
		if author == "" {
			author = "Unknown"
		}
		grouped[author] = append(grouped[author], p)
	}
	return grouped
}

// GroupByFile groups patches by files changed.
func GroupByFile(patches []patch.Patch) map[string][]patch.Patch {
	grouped := make(map[string][]patch.Patch)
	for _, p := range patches {
		for _, file := range p.FilesChanged {
			grouped[file] = append(grouped[file], p)
		}
	}
	return grouped
}
