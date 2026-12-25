package coffer

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"orchard/internal/localipc"
)

const maxReply = (32 << 20) + 4096

func localRequest(ctx context.Context, path string, input, output any) error {
	socket, err := localipc.Path()
	if err != nil {
		return ErrOffline
	}
	tr := &http.Transport{
		Proxy: nil, DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 8 << 10,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialCoffer(ctx, socket, localipc.Verify)
		},
	}
	defer tr.CloseIdleConnections()
	return exchange(ctx, tr, path, input, output)
}

// Authenticate before writing even HTTP headers. No redirects, DNS, proxy,
// environment-selected endpoints, or network fallback.
func dialCoffer(ctx context.Context, socket string, verify func(net.Conn, string) error) (net.Conn, error) {
	c, err := (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "unix", socket)
	if err != nil {
		return nil, err
	}
	if verify(c, localipc.Coffer) != nil {
		_ = c.Close()
		return nil, ErrUntrusted
	}
	return c, nil
}

func exchange(ctx context.Context, tr http.RoundTripper, path string, input, output any) error {
	client := &http.Client{Transport: tr, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	limit := 16 << 10
	if path == storeKeystorePath {
		limit = base64.StdEncoding.EncodedLen(MaxKeystoreBytes) + 2048
	}
	body, err := json.Marshal(input)
	defer clear(body)
	if err != nil || len(body) > limit {
		return errors.New("invalid Coffer request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://coffer.local"+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid Coffer request")
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		if errors.Is(err, ErrUntrusted) {
			return ErrUntrusted
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrOffline
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return ErrUntrusted
	case http.StatusForbidden, http.StatusNotFound, http.StatusConflict:
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 256))
		write := path == addSecretPath || path == prepareKeystorePath || path == storeKeystorePath
		switch {
		case write && res.StatusCode == http.StatusForbidden && string(msg) == "imports are disabled\n":
			return ErrWriteDenied
		case write && res.StatusCode == http.StatusConflict && string(msg) == "an existing secret or file would be replaced\n":
			return ErrImportConflict
		case write && res.StatusCode == http.StatusConflict && string(msg) == "keystore preparation expired or no longer matches the app\n":
			return ErrImportExpired
		case res.StatusCode == http.StatusForbidden:
			return errors.New("Coffer refused the request (HTTP 403)")
		case res.StatusCode == http.StatusNotFound && string(msg) == "no matching app\n":
			return ErrNoApp
		case res.StatusCode == http.StatusConflict && string(msg) == "more than one app matches\n":
			return ErrAmbiguous
		case res.StatusCode == http.StatusConflict:
			return ErrUnavailable
		}
		if write {
			return ErrWriteUnsupported
		}
		return errors.New("Coffer endpoint unavailable; update both apps")
	case http.StatusServiceUnavailable:
		return ErrOffline
	default:
		return fmt.Errorf("Coffer rejected the request (HTTP %d)", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxReply+1))
	defer clear(raw)
	if err != nil || len(raw) > maxReply || json.Unmarshal(raw, output) != nil {
		return errors.New("invalid signing response from Coffer")
	}
	return nil
}
