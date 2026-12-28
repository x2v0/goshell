package mcp

// ShellOpts — shell options (Options.Shell).
type ShellOpts struct {
	Allow    bool     `json:"allow"`
	AllowSet []string `json:"allowSet,omitempty"`
	Timeout  string   `json:"timeout,omitempty"`
	MaxOut   int      `json:"maxOutput,omitempty"`
}

// Options — /api/options (root, mode, variant, version, endpoints, github, shell, storage).
type Options struct {
	Root      string     `json:"root"`
	Mode      string     `json:"mode"`
	Variant   string     `json:"variant"`
	Version   string     `json:"version"`
	Endpoints []string   `json:"endpoints"`
	GitHub    []string   `json:"github,omitempty"`
	Shell     *ShellOpts `json:"shell,omitempty"`
	Storage   string     `json:"storage,omitempty"`
}
