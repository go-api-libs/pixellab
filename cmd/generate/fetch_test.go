package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestFetch replaces a copy with what is served, as its conversion turns it, keeps it where the server refuses the
// request, as some hosts refuse the server devtool's scheduled runs use, and fails on any other answer.
func TestFetch(t *testing.T) {
	const copied = "the copy committed\n"

	for _, tc := range []struct {
		name    string
		path    string
		conv    func([]byte) ([]byte, error)
		served  string
		code    int
		want    string
		wantErr bool
	}{
		{"specification served", originalPath, indent, `{"openapi":"3.0.0"}`, http.StatusOK, "{\n  \"openapi\": \"3.0.0\"\n}\n", false},
		{"documentation served", llmsPath, verbatim, "# PixelLab API\n", http.StatusOK, "# PixelLab API\n", false},
		{"refused", llmsPath, verbatim, "Forbidden", http.StatusForbidden, copied, false},
		{"moved", llmsPath, verbatim, "Not Found", http.StatusNotFound, copied, true},
		{"no JSON", originalPath, indent, "<html>", http.StatusOK, copied, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.served))
			}))
			t.Cleanup(srv.Close)

			t.Chdir(t.TempDir())

			if err := os.MkdirAll(filepath.Dir(tc.path), 0o755); err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(tc.path, []byte(copied), 0o644); err != nil {
				t.Fatal(err)
			}

			if err := fetch(t.Context(), srv.URL, tc.path, tc.conv); (err != nil) != tc.wantErr {
				t.Fatalf("got %v, want an error: %t", err, tc.wantErr)
			}

			got, err := os.ReadFile(tc.path)
			if err != nil {
				t.Fatal(err)
			}

			if string(got) != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
