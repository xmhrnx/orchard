package coffer

import "time"

// Project is how Coffer finds an app: by repository link or bundle ID.
type Project struct {
	Repository string `json:"repository,omitempty"`
	BundleID   string `json:"bundle_id,omitempty"`
}

// Metadata describes a matched app without any secret values.
type Metadata struct {
	App      string         `json:"app"`
	BundleID string         `json:"bundle_id"`
	TeamID   string         `json:"team_id"`
	Names    []string       `json:"names"`
	Assets   []AssetSummary `json:"assets"`
}

// AssetSummary describes one stored signing file.
type AssetSummary struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Filename  string    `json:"filename"`
	Detail    string    `json:"detail"`
	Shared    bool      `json:"shared"`
	Platforms []string  `json:"platforms"`
	Expires   time.Time `json:"expires"`
}

// Asset is a signing file with what unlocks it.
type Asset struct {
	Kind     string `json:"kind"`
	Data     []byte `json:"data"`
	Password string `json:"password"`
	KeyID    string `json:"key_id"`
	IssuerID string `json:"issuer_id"`
}

// Bundle is what one build asked for. Call Clear once it is used.
type Bundle struct {
	Values map[string]string `json:"values"`
	Assets map[string]Asset  `json:"assets"`
}

// Clear wipes the file contents and drops every value.
func (b Bundle) Clear() {
	for _, a := range b.Assets {
		clear(a.Data)
	}
	clear(b.Assets)
	clear(b.Values)
}
