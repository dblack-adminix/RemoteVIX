package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckRelease(t *testing.T) {
	for _, tc := range []struct {
		name, tag, current string
		status             int
		available, fail    bool
	}{
		{"newer", "v0.10.0", "v0.9.0", 200, true, false},
		{"same", "v0.1.0", "v0.1.0", 200, false, false},
		{"older", "v0.1.0", "v0.2.0", 200, false, false},
		{"missing", "", "v0.1.0", 404, false, true},
		{"limited", "", "v0.1.0", 429, false, true},
		{"prerelease", "v0.2.0-rc.1", "v0.1.0", 200, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				w.Write([]byte(`{"tag_name":"` + tc.tag + `","html_url":"https://untrusted.invalid/"}`))
			}))
			defer server.Close()
			const site = "https://github.com/dblack-adminix/RemoteVIX"
			info, err := checkRelease(context.Background(), server.Client(), server.URL, site, tc.current)
			if (err != nil) != tc.fail || info.Available != tc.available {
				t.Fatalf("got %v, %v", info, err)
			}
			if !tc.fail && info.URL != site+"/releases/tag/"+tc.tag {
				t.Fatal(info.URL)
			}
		})
	}
}
