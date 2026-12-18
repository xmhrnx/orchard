package core

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"orchard/internal/forge"
)

// A session remembers only a fingerprint of the last verified token.
// Concurrent operations on a host share a lookup, but the next operation
// consults the CLI again so logout and rotation take effect.
type cliSession struct {
	verified [sha256.Size]byte
	pending  *cliRead
}

type cliRead struct {
	done  chan struct{}
	token string
	err   error
}

func (c *credentialStore) registerCLI(acc forge.Account, token string) {
	s := new(cliSession)
	if token != "" {
		s.verified = sha256.Sum256([]byte(token))
	}
	c.mu.Lock()
	c.sessions[acc] = s
	c.mu.Unlock()
}

var errDisconnected = errors.New("CLI account disconnected")

func (c *credentialStore) cliToken(ctx context.Context, acc forge.Account) (string, error) {
	c.mu.Lock()
	session := c.sessions[acc]
	if session == nil {
		c.mu.Unlock()
		return "", errDisconnected
	}
	if read := session.pending; read != nil {
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-read.done:
			return read.token, read.err
		}
	}
	read := &cliRead{done: make(chan struct{})}
	session.pending = read
	verified := session.verified
	c.mu.Unlock()

	token, err := c.readCLI(ctx, acc)
	fingerprint := sha256.Sum256([]byte(token))
	if err == nil && fingerprint != verified {
		_, err = verifyCLI(ctx, acc, token)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sessions[acc] != session {
		err = errDisconnected
	}
	if err == nil {
		session.verified = fingerprint
		read.token = token
	}
	read.err = err
	session.pending = nil
	close(read.done)
	return read.token, err
}

// A different active user must never silently receive an account's pushes.
func verifyCLI(ctx context.Context, acc forge.Account, token string) (string, error) {
	client, err := forge.New(acc, token)
	if err != nil {
		return "", err
	}
	login, err := client.CurrentUser(ctx)
	if err != nil {
		return "", err
	}
	if login == "" {
		return "", errors.New("the service returned no username")
	}
	if acc.Username != "" && !strings.EqualFold(acc.Username, login) {
		return "", fmt.Errorf("sign in to %s as %s on %s or reconnect the account", acc.Kind.CLI(), acc.Username, acc.Host)
	}
	return login, nil
}

func (c *credentialStore) forgetCLI(acc forge.Account) {
	c.mu.Lock()
	delete(c.sessions, acc)
	c.mu.Unlock()
}
