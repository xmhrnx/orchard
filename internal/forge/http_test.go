package forge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPIMessage(t *testing.T) {
	const status = "400 Bad Request"
	cases := []struct {
		name, body, want string
	}{
		{"github message", `{"message":"Not Found","documentation_url":"x"}`, "Not Found"},
		{"gitlab message array", `{"message":["first","second"]}`, "first; second"},
		{
			"gitlab message object", `{"message":{"name":["has already been taken"],"base":["is invalid"]}}`,
			"base is invalid; name has already been taken",
		},
		{"oauth error", `{"error":"invalid_token","error_description":"Token expired"}`, "Token expired"},
		{"plain error", `{"error":"insufficient_scope"}`, "insufficient_scope"},
		{"bitbucket error object", `{"type":"error","error":{"message":"Repository not found"}}`, "Repository not found"},
		{"empty message", `{"message":""}`, status},
		{"not json", `<html>oops</html>`, status},
		{"empty body", ``, status},
		{"json array", `[1,2]`, status},
		{"number message", `{"message":42}`, status},
	}
	for _, c := range cases {
		if got := apiMessage(status, []byte(c.body)); got != c.want {
			t.Errorf("%s: apiMessage = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestDoReportsAPIMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"message":{"tag_name":["is missing"]}}`))
	}))
	defer srv.Close()
	_, err := newHTTP("t").get(context.Background(), srv.URL+"/x", nil)
	if err == nil || !strings.HasSuffix(err.Error(), "tag_name is missing") {
		t.Errorf("err = %v", err)
	}
}
