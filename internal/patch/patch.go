package patch

type Patch struct {
	ID          string
	Author      string
	FileChanges []string
	Message     string
	Keywords    []string
}
