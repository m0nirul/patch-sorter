package patchgroup

import (
    "sort"
    "patch-sorter/internal/patch"
)

type PatchGroup struct {
    GroupKey   string
    Patches    []patch.Patch
}

func NewPatchGroup(groupKey string, patches []patch.Patch) *PatchGroup {
    sortedPatches := make([]patch.Patch, len(patches))
    copy(sortedPatches, patches)
    sort.Slice(sortedPatches, func(i, j int) bool {
        return sortedPatches[i].Timestamp.Before(sortedPatches[j].Timestamp)
    })
    return &PatchGroup{
        GroupKey: groupKey,
        Patches:  sortedPatches,
    }
}
