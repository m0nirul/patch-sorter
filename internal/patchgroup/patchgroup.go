package patchgroup

import (
	"strings"

	"patch-sorter/internal/patch"
)

// PatchGroup represents a group of patches.
type PatchGroup struct {
	Name    string
	Patches []patch.Patch
}

// FilterPatchesByKeyword filters patches containing keyword in the commit message.
func FilterPatchesByKeyword(patches []patch.Patch, keyword string) []patch.Patch {
	if keyword == "" {
		return patches
	}
	var result []patch.Patch
	for _, p := range patches {
		if strings.Contains(strings.ToLower(p.Message), strings.ToLower(keyword)) {
			result = append(result, p)
		}
	}
	return result
}

// GroupByAuthor groups patches by author.
func GroupByAuthor(patches []patch.Patch) []PatchGroup {
	authorMap := make(map[string][]patch.Patch)
	for _, p := range patches {
		authorMap[p.Author] = append(authorMap[p.Author], p)
	}
	var groups []PatchGroup
	for author, ps := range authorMap {
		groups = append(groups, PatchGroup{Name: author, Patches: ps})
	}
	return groups
}

// GroupByFile groups patches by file changed.
func GroupByFile(patches []patch.Patch) []PatchGroup {
	fileMap := make(map[string][]patch.Patch)
	for _, p := range patches {
		for _, f := range p.Files {
			fileMap[f] = append(fileMap[f], p)
		}
	}
	var groups []PatchGroup
	for file, ps := range fileMap {
		groups = append(groups, PatchGroup{Name: file, Patches: ps})
	}
	return groups
}
