package domain

// Workspace describes a configured daemon-side workspace root.
type Workspace struct {
	WorkspaceID string `json:"workspaceId"`
	Path        string `json:"path"`
	Exists      bool   `json:"exists"`
	Writable    bool   `json:"writable"`
}
