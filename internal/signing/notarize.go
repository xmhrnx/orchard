package signing

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

func notarize(x Executor, archive, out string, auth []string) error {
	var report bytes.Buffer
	args := append([]string{"notarytool", "submit", archive, "--wait", "--output-format", "json"}, auth...)
	if err := x.Run("Submitting to Apple notarization", "/usr/bin/xcrun", args, nil, true, &report); err != nil {
		return err
	}
	if err := acceptedNotarization(&report); err != nil {
		return err
	}
	if err := x.Run("Stapling Apple's notarization ticket", "/usr/bin/xcrun", []string{"stapler", "staple", out}, nil, false, nil); err != nil {
		return err
	}
	return x.Run("Validating the notarization ticket", "/usr/bin/xcrun", []string{"stapler", "validate", out}, nil, false, nil)
}

func acceptedNotarization(r io.Reader) error {
	var result struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r).Decode(&result); err != nil || result.Status != "Accepted" {
		return errors.New("Apple did not confirm notarization; the artifact was not published")
	}
	return nil
}
