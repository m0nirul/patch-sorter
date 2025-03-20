package patchgroup

import (
	"sort"
	"strings"
	"patch-sorter/internal/patch"
)

type GroupType int

const (
	ByAuthor GroupType = iota
	ByFile
)

type PatchGroup struct {
	Key    string
	Patches []*patch.Patch
}

type PatchGrouper struct {
	Type GroupType
}

func New(typeName GroupType) *PatchGrouper {
	return &PatchGrouper{Type: typeName}
}

// GroupPatches groups patches by author or file, fixes handling of multiple authors (comma-separated)
func (pg *PatchGrouper) GroupPatches(patches []*patch.Patch) []*PatchGroup {
	groupMap := make(map[string][]*patch.Patch)
	if pg.Type == ByAuthor {
		for _, p := range patches {
			authors := strings.Split(p.Author, ",")
			for _, a := range authors {
				author := strings.TrimSpace(a)
				groupMap[author] = append(groupMap[author], p)
			}
		}
	} else {
		for _, p := range patches {
			for _, f := range p.Files {
				groupMap[f] = append(groupMap[f], p)
			}
		}
	}
	var result []*PatchGroup
	for k, v := range groupMap {
		result = append(result, &PatchGroup{Key: k, Patches: v})
	}
	// Sort groups by key for predictable export
	sort.Slice(result, func(i, j int) bool { return result[i].Key < result[j].Key })
	return result
}
