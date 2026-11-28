package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallerDownload(t *testing.T) {
	const payload = "test installer"
	asset := installerInfo{Name: installerAsset, Size: int64(len(payload)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(payload)))}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			fmt.Fprintf(w, `{"tag_name":"v0.2.0","assets":[{"name":%q,"size":%d,"digest":%q}]}`, asset.Name, asset.Size, asset.Digest)
			return
		}
		fmt.Fprint(w, payload)
	}))
	defer server.Close()
	ctx := context.Background()
	result, err := checkRelease(ctx, server.Client(), server.URL+"/latest", "https://github.com/example/RemoteVIX", "v0.1.1")
	if err != nil || !result.CanInstall {
		t.Fatalf("installer discovery: %v", err)
	}
	valid := filepath.Join(t.TempDir(), installerAsset)
	if err := downloadInstaller(ctx, server.Client(), server.URL, valid, result.installer); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(valid)
	if err != nil || string(contents) != payload {
		t.Fatal("verified file differs")
	}
	asset.Digest = fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("bad checksum")))
	bad := filepath.Join(t.TempDir(), installerAsset)
	if err := downloadInstaller(ctx, server.Client(), server.URL, bad, asset); err == nil {
		t.Fatal("accepted modified installer")
	}
	if _, err := os.Stat(bad); !os.IsNotExist(err) {
		t.Fatal("unverified file left behind")
	}
}

func TestInstallerRedirectHost(t *testing.T) {
	for _, raw := range []string{
		"https://release-assets.githubusercontent.com/file",
		"https://github.com/example",
		"http://github.com/file",
		"https://github.com.evil.invalid/file",
		"https://github.com:444/file",
	} {
		target, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		want := raw == "https://release-assets.githubusercontent.com/file" || raw == "https://github.com/example"
		if downloadHost(target) != want {
			t.Errorf("unexpected trust for %s", raw)
		}
	}
}
