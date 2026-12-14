package coffer

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const endpoint = "https://127.0.0.1:17643"

const maxReply = (32 << 20) + 4096

func transport(cert string) (*http.Transport, error) {
	der, err := base64.RawURLEncoding.Strict().DecodeString(cert)
	if err != nil {
		return nil, errors.New("invalid Coffer certificate; pair again")
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, errors.New("invalid Coffer certificate; pair again")
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	return &http.Transport{
		// A nil Proxy deliberately ignores all proxy environment settings.
		DisableKeepAlives: true,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			RootCAs:    roots,
			VerifyConnection: func(cs tls.ConnectionState) error {
				if len(cs.PeerCertificates) == 0 || !bytes.Equal(cs.PeerCertificates[0].Raw, leaf.Raw) {
					return errors.New("Coffer certificate mismatch")
				}
				return nil
			},
		},
	}, nil
}

func request(ctx context.Context, cert, path, token string, input, output any) error {
	return exchange(ctx, endpoint, cert, path, token, input, output)
}

// exchange's origin parameter permits a separate ephemeral loopback port in tests.
func exchange(ctx context.Context, origin, cert, path, token string, input, output any) error {
	tr, err := transport(cert)
	if err != nil {
		return err
	}
	defer tr.CloseIdleConnections()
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
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, origin+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid Coffer request")
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrOffline
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return ErrRevoked
	case http.StatusForbidden, http.StatusNotFound, http.StatusConflict:
		// Only typed application errors prove that an authenticated lookup
		// reached the vault. A generic HTTP 404 is not a status success.
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 256))
		write := path == addSecretPath || path == prepareKeystorePath || path == storeKeystorePath
		switch {
		case write && res.StatusCode == http.StatusForbidden && string(msg) == "pair Orchard again to allow importing secrets\n":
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
		return errors.New("Coffer v2 endpoint not found; update Coffer and pair again")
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
