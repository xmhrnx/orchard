package forge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// httpClient is a small JSON client shared by the service clients.
type httpClient struct {
	token     string
	basicUser string
	client    *http.Client
}

// maxPages bounds pagination so a huge organisation can't stall the UI.
const maxPages = 20

// maxBody bounds how much of a JSON reply is decoded.
const maxBody = 32 << 20

// maxDrain bounds how much of an unread reply is skipped so the
// connection can be reused.
const maxDrain = 64 << 10

func newHTTP(token string) *httpClient {
	return &httpClient{token: token, client: &http.Client{Timeout: 30 * time.Second}}
}

// withBasic switches to HTTP basic auth (Bitbucket app passwords).
func (h *httpClient) withBasic(user string) *httpClient {
	c := *h
	c.basicUser = user
	return &c
}

// do sends a request and decodes a JSON reply into out (when non-nil).
func (h *httpClient) do(ctx context.Context, method, endpoint string, body any, out any) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Orchard")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	switch {
	case h.basicUser != "":
		req.SetBasicAuth(h.basicUser, h.token)
	case h.token != "":
		req.Header.Set("Authorization", "Bearer "+h.token)
	}
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer closeBody(resp.Body)
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return resp, fmt.Errorf("%s %s: %s", method, resp.Request.URL.Path, apiMessage(resp.Status, msg))
	}
	if out != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(out); err != nil {
			return resp, fmt.Errorf("decoding %s: %w", resp.Request.URL.Path, err)
		}
	}
	return resp, nil
}

// closeBody skips what is left of a reply, up to maxDrain, and closes it.
func closeBody(body io.ReadCloser) {
	_, _ = io.Copy(io.Discard, io.LimitReader(body, maxDrain))
	_ = body.Close()
}

func (h *httpClient) get(ctx context.Context, endpoint string, out any) (*http.Response, error) {
	return h.do(ctx, http.MethodGet, endpoint, nil, out)
}

// apiMessage extracts the error message from an API's error reply:
// "message" (a string, or on GitLab an object or array of them),
// OAuth's "error_description", or "error" (a string, or Bitbucket's
// object with its own message). It falls back to the HTTP status.
func apiMessage(status string, body []byte) string {
	var m struct {
		Message          any    `json:"message"`
		Error            any    `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if json.Unmarshal(body, &m) != nil {
		return status
	}
	for _, s := range []string{flatten(m.Message), m.ErrorDescription, flatten(m.Error)} {
		if s = strings.TrimSpace(s); s != "" {
			return s
		}
	}
	return status
}

// flatten turns a decoded JSON error value into one line. Objects keyed
// by field ({"name": ["is taken"]}) read as "name is taken"; an object
// with its own "message" reads as that message.
func flatten(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case []any:
		return joinNonEmpty(v, func(e any) string { return flatten(e) })
	case map[string]any:
		if msg, ok := v["message"]; ok {
			return flatten(msg)
		}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return joinNonEmpty(keys, func(k string) string {
			if s := flatten(v[k]); s != "" {
				return k + " " + s
			}
			return ""
		})
	}
	return ""
}

// joinNonEmpty joins the non-empty strings f makes of list with "; ".
func joinNonEmpty[T any](list []T, f func(T) string) string {
	parts := make([]string, 0, len(list))
	for _, e := range list {
		if s := f(e); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "; ")
}
