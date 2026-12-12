package coffer

import (
	"time"
)

type Project struct {
	Repository string `json:"repository,omitempty"`
	BundleID   string `json:"bundle_id,omitempty"`
}

type Metadata struct {
	App      string         `json:"app"`
	BundleID string         `json:"bundle_id"`
	TeamID   string         `json:"team_id"`
	Names    []string       `json:"names"`
	Assets   []AssetSummary `json:"assets"`
}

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

type Asset struct {
	Kind     string `json:"kind"`
	Data     []byte `json:"data"`
	Password string `json:"password"`
	KeyID    string `json:"key_id"`
	IssuerID string `json:"issuer_id"`
}

type Bundle struct {
	Values map[string]string `json:"values"`
	Assets map[string]Asset  `json:"assets"`
}

func (b Bundle) Clear() {
	for _, a := range b.Assets {
		clear(a.Data)
	}
	clear(b.Assets)
	clear(b.Values)
}
