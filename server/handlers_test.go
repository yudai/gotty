package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleAuthTokenEscapesJSLiteral(t *testing.T) {
	cases := []struct {
		name       string
		credential string
	}{
		{name: "simple", credential: "user:pass"},
		{name: "single quote", credential: "user:p'ss"},
		{name: "backslash and quotes", credential: `user:p\s"s'1`},
		{name: "newline and script tag", credential: "user:a\n</script><script>alert(1)</script>"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := &Server{
				options: &Options{
					Credential: tc.credential,
				},
			}
			req := httptest.NewRequest(http.MethodGet, "/auth_token.js", nil)
			rec := httptest.NewRecorder()
			srv.handleAuthToken(rec, req)

			body := rec.Body.String()
			const prefix = "var gotty_auth_token = "
			const suffix = ";"
			if !strings.HasPrefix(body, prefix) || !strings.HasSuffix(body, suffix) {
				t.Fatalf("unexpected body format: %q", body)
			}
			literal := strings.TrimSuffix(strings.TrimPrefix(body, prefix), suffix)
			var decoded string
			if err := json.Unmarshal([]byte(literal), &decoded); err != nil {
				t.Fatalf("auth_token.js literal %q is not valid JSON/JS string: %v", literal, err)
			}
			if decoded != tc.credential {
				t.Errorf("decoded credential = %q, want %q", decoded, tc.credential)
			}
			if strings.Contains(body, "</script>") {
				t.Errorf("body contains unescaped closing script tag: %q", body)
			}
		})
	}
}

func TestHandleConfigEscapesJSLiteral(t *testing.T) {
	cases := []struct {
		name string
		term string
	}{
		{name: "xterm", term: "xterm"},
		{name: "hterm", term: "hterm"},
		{name: "special chars", term: "xterm';alert(1);//"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := &Server{
				options: &Options{
					Term: tc.term,
				},
			}
			req := httptest.NewRequest(http.MethodGet, "/config.js", nil)
			rec := httptest.NewRecorder()
			srv.handleConfig(rec, req)

			body := rec.Body.String()
			const prefix = "var gotty_term = "
			const suffix = ";"
			if !strings.HasPrefix(body, prefix) || !strings.HasSuffix(body, suffix) {
				t.Fatalf("unexpected body format: %q", body)
			}
			literal := strings.TrimSuffix(strings.TrimPrefix(body, prefix), suffix)
			var decoded string
			if err := json.Unmarshal([]byte(literal), &decoded); err != nil {
				t.Fatalf("config.js literal %q is not valid JSON/JS string: %v", literal, err)
			}
			if decoded != tc.term {
				t.Errorf("decoded term = %q, want %q", decoded, tc.term)
			}
		})
	}
}
