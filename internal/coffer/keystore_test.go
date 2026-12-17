package coffer

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestKeystoreImportOverVerifiedSocket(t *testing.T) {
	importID := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))
	project := Project{Repository: "github.com/example/app", BundleID: "com.example.app"}
	// The store request has a different limit than the 16 KiB read requests.
	data := bytes.Repeat([]byte{0xda}, 20<<10)
	var mode atomic.Int32
	s := fixtureService(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Values("Authorization") != nil || r.Header.Get("Content-Type") != "application/json" || r.Method != http.MethodPost {
			t.Error("unexpected write request")
		}
		switch r.URL.Path {
		case prepareKeystorePath:
			if mode.Load() == 1 {
				http.Error(w, "imports are disabled", http.StatusForbidden)
				return
			}
			if mode.Load() == 2 {
				http.NotFound(w, r)
				return
			}
			var req struct {
				Project
				Filename string
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Project != project || req.Filename != "keystore.release" {
				t.Error("wrong project or filename")
			}
			_ = json.NewEncoder(w).Encode(KeystorePreparation{ImportID: importID, Password: "fixture-pass"})
		case addSecretPath:
			var req struct {
				Project
				Name  string
				Value string
			}
			dec := json.NewDecoder(r.Body)
			dec.DisallowUnknownFields()
			if err := dec.Decode(&req); err != nil || req.Project != project || req.Name != "GIODE_KEYSTORE_PASS" || req.Value != "fixture-pass" {
				t.Error("invalid Giode password mapping")
			}
			fmt.Fprint(w, `{"name":"GIODE_KEYSTORE_PASS"}`)
		case storeKeystorePath:
			var req struct {
				ImportID string `json:"import_id"`
				Data     []byte
			}
			dec := json.NewDecoder(r.Body)
			dec.DisallowUnknownFields()
			if err := dec.Decode(&req); err != nil || req.ImportID != importID || !bytes.Equal(req.Data, data) {
				t.Error("store must send only the prepared ID and file")
			}
			switch mode.Load() {
			case 3:
				http.Error(w, "an existing secret or file would be replaced", http.StatusConflict)
			case 4:
				http.Error(w, "keystore preparation expired or no longer matches the app", http.StatusConflict)
			default:
				fmt.Fprint(w, `{"asset_id":"release-id","names":["ANDROID_KEYSTORE_BASE64","ANDROID_KEYSTORE_PASSWORD"]}`)
			}
		default:
			t.Error("unexpected Coffer request")
		}
	}))
	prepare, err := s.PrepareKeystore(t.Context(), project)
	if err != nil || prepare.ImportID != importID || prepare.Password != "fixture-pass" {
		t.Fatal("did not use Coffer's generated password", err)
	}
	if id, err := s.StoreKeystore(t.Context(), prepare.ImportID, data); err != nil || id != "release-id" {
		t.Fatal("store did not confirm the imported asset", err)
	}
	if err := s.AddKeystorePassword(t.Context(), project, prepare.Password); err != nil {
		t.Fatal(err)
	}
	for n, want := range map[int32]error{1: ErrWriteDenied, 2: ErrWriteUnsupported, 3: ErrImportConflict, 4: ErrImportExpired} {
		mode.Store(n)
		var err error
		if n < 3 {
			_, err = s.PrepareKeystore(t.Context(), project)
		} else {
			_, err = s.StoreKeystore(t.Context(), prepare.ImportID, data)
		}
		if !errors.Is(err, want) {
			t.Errorf("mode %d: got %v, want %v", n, err, want)
		}
	}
}
