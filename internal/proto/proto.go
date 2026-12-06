// Package proto is the wire framing shared by server and agent.
package proto

// Header is a single JSON line sent as the first bytes of every yamux stream
// opened by the server, before raw payload bytes.
type Header struct {
	Kind string `json:"kind"` // "vnc" | "ssh" | "files"
}

// FSRequest is the first JSON line of a "files" stream request.
type FSRequest struct {
	Op   string `json:"op"` // list | download | upload | mkdir | delete
	Path string `json:"path"`
	Size int64  `json:"size,omitempty"`
}

type FSEntry struct {
	Name  string `json:"name"`
	Dir   bool   `json:"dir"`
	Size  int64  `json:"size"`
	MTime int64  `json:"mtime"`
}

type FSList struct {
	Entries []FSEntry `json:"entries,omitempty"`
	Error   string    `json:"error,omitempty"`
}

type FSFile struct {
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	Error string `json:"error,omitempty"`
}

type FSResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}
