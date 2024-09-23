package patchgroup

import (
    "internal/patch"
)

type GroupBy int

const (
    GroupByAuthor GroupBy = iota
    GroupByFile
)

type PatchGroup struct {
    Key    string
    Patches []patch.Patch
}

// GroupPatches groups patches by specified key (author or file)
func GroupPatches(patches []patch.Patch, by GroupBy) []PatchGroup {
    groups := make(map[string][]patch.Patch)

    for _, p := range patches {
        var key string
        switch by {
        case GroupByAuthor:
            if p.Author == "" {
                key = "Unknown Author"
            } else {
                key = p.Author
            }
        case GroupByFile:
            // File grouping logic can go here
            if len(p.Files) > 0 {
                key = p.Files[0]
            } else {
                key = "No File"
            }
        }
        groups[key] = append(groups[key], p)
    }

    var result []PatchGroup
    for k, v := range groups {
        result = append(result, PatchGroup{Key: k, Patches: v})
    }
    return result
}
