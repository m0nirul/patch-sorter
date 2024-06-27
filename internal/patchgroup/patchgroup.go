package patchgroup

import "patch-sorter/internal/patch"

type PatchGroup struct {
	GroupKey string
	Patches  []*patch.Patch
}

func NewPatchGroup(key string) *PatchGroup {
	return &PatchGroup{
		GroupKey: key,
		Patches: []*patch.Patch{},
	}
}

func (pg *PatchGroup) AddPatch(p *patch.Patch) {
	pg.Patches = append(pg.Patches, p)
}
