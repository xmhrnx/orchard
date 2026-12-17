//go:build !windows

package updates

import "errors"

func OpenStore() error { return errors.ErrUnsupported }
