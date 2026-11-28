package main

import (
	"RemoteVIX/internal/cloudserver"
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func cloudApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("APPDATA", t.TempDir())
	a := NewApp()
	ctx := context.Background()
	a.startup(ctx)
	if a.initErr != nil {
		t.Fatal(a.initErr)
	}
	t.Cleanup(func() { a.shutdown(ctx) })
	return a
}
func TestCloudAccountsAndSynchronization(t *testing.T) {
	server, e := cloudserver.Open(filepath.Join(t.TempDir(), "cloud.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer server.DB.Close()
	for _, u := range []string{"alice", "bob"} {
		if e = server.AddUser(u, []byte("test-access")); e != nil {
			t.Fatal(e)
		}
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	cfg := CloudConfig{Provider: "remotevix", Endpoint: httpServer.URL, User: "alice", AccessSecret: "test-access", VaultPassword: "test-catalog"}
	a := cloudApp(t)
	b := cloudApp(t)
	for _, app := range []*App{a, b} {
		if e = app.SaveCloud(cfg); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = b.SyncCloud("auto"); e != nil {
		t.Fatal(e)
	}
	if _, _, exists, err := requestVault(a.ctx, cfg, "HEAD", nil, ""); err != nil || exists {
		t.Fatal("empty second PC seeded the cloud", err)
	}
	p := Profile{ID: "first", Name: "Private host", Host: "localhost", Port: 22, Protocol: "SSH", User: "test", Password: "my-test-ssh-secret", Folder: "Infra", Icon: "server"}
	if e = a.Save(p); e != nil {
		t.Fatal(e)
	}
	if _, e = a.SyncCloud("auto"); e != nil {
		t.Fatal(e)
	}
	data, tag, _, e := requestVault(a.ctx, cfg, "GET", nil, "")
	if e != nil || bytes.Contains(data, []byte(p.Name)) || bytes.Contains(data, []byte(p.Password)) {
		t.Fatal("cloud exposure", e)
	}
	if _, e = openVault(data, "wrong"); e == nil {
		t.Fatal("wrong password accepted")
	}
	if _, e = b.SyncCloud("auto"); e != nil {
		t.Fatal(e)
	}
	list, e := b.Profiles()
	if e != nil || len(list) != 1 || !list[0].HasPassword || list[0].Icon != "server" {
		t.Fatal("pull", e)
	}
	var cipher []byte
	if e = b.db.QueryRow("SELECT cipher FROM secrets WHERE id=?", p.ID).Scan(&cipher); e != nil {
		t.Fatal(e)
	}
	pass, e := unpackPassword(cipher)
	if e != nil || pass != p.Password {
		t.Fatal("credential migration")
	}
	c := cloudApp(t)
	if e = c.Save(p); e != nil {
		t.Fatal(e)
	}
	if e = c.SaveCloud(cfg); e != nil {
		t.Fatal(e)
	}
	if _, e = c.SyncCloud("auto"); e != nil {
		t.Fatal("identical existing catalogs must sync", e)
	}
	p.Password = ""
	p.Name = "updated"
	if e = a.Save(p); e != nil {
		t.Fatal(e)
	}
	if _, e = a.SyncCloud("auto"); e != nil {
		t.Fatal(e)
	}
	p.Name = "concurrent"
	if e = b.Save(p); e != nil {
		t.Fatal(e)
	}
	if _, e = b.SyncCloud("auto"); e == nil {
		t.Fatal("missed conflict")
	}
	if _, e = b.SyncCloud("pull"); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e = requestVault(a.ctx, cfg, "PUT", data, tag); e == nil {
		t.Fatal("stale write accepted")
	}
	if e = a.Delete(p.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = a.SyncCloud("auto"); e != nil {
		t.Fatal(e)
	}
	if _, e = b.SyncCloud("auto"); e != nil {
		t.Fatal(e)
	}
	list, e = b.Profiles()
	if e != nil || len(list) != 0 {
		t.Fatal("deletion sync")
	}
	cfg.User = "bob"
	_, _, exists, e := requestVault(a.ctx, cfg, "HEAD", nil, "")
	if e != nil || exists {
		t.Fatal("account isolation", e)
	}
}
func TestWebDAVAndS3Transport(t *testing.T) {
	for _, provider := range []string{"webdav", "s3"} {
		t.Run(provider, func(t *testing.T) {
			var body []byte
			var mu sync.Mutex
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				if r.URL.Path != "/bucket/catalog.rvx" {
					t.Error("wrong path")
				}
				auth := r.Header.Get("Authorization")
				if provider == "s3" {
					if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 Credential=test/") || !strings.Contains(auth, "/eu-west-1/s3/aws4_request") || r.Header.Get("X-Amz-Date") == "" {
						t.Error("signature missing")
					}
				} else if u, p, ok := r.BasicAuth(); !ok || u != "test" || p != "secret" {
					t.Error("basic auth")
				}
				if r.Method == "PUT" {
					if r.Header.Get("If-None-Match") != "*" {
						t.Error("missing precondition")
					}
					body, _ = io.ReadAll(r.Body)
					if provider == "s3" && r.Header.Get("X-Amz-Content-Sha256") != digest(body) {
						t.Error("payload hash")
					}
				}
				if body == nil {
					w.WriteHeader(404)
					return
				}
				w.Header().Set("ETag", `"test-etag"`)
				if r.Method == "GET" {
					w.Write(body)
				}
			}))
			defer srv.Close()
			a := cloudApp(t)
			cfg := CloudConfig{Provider: provider, Endpoint: srv.URL + "/bucket/catalog.rvx", Region: "eu-west-1", User: "test", AccessSecret: "secret", VaultPassword: "encryption"}
			if e := a.SaveCloud(cfg); e != nil {
				t.Fatal(e)
			}
			for _, action := range []string{"push", "pull"} {
				if _, e := a.SyncCloud(action); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestOfflineModeBlocksCloud(t *testing.T) {
	a := cloudApp(t)
	calls := make(chan struct{}, 1)
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls <- struct{}{}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer endpoint.Close()
	config := CloudConfig{Provider: "s3", Endpoint: endpoint.URL + "/test/catalog.rvx", Region: "us-east-1", User: "test", AccessSecret: "test-secret", VaultPassword: "test-key"}
	if err := a.SaveCloud(config); err != nil {
		t.Fatal(err)
	}
	a.cloudPaused.Store(true)
	config.Region = "eu-west-1"
	if err := a.SaveCloud(config); err != nil {
		t.Fatal(err)
	}
	settings, err := a.CloudSettings()
	if err != nil || !settings.Paused || !settings.Configured || settings.Region != "eu-west-1" {
		t.Fatalf("offline settings: %v", err)
	}
	for _, mode := range []string{"auto", "push", "pull"} {
		if _, err := a.SyncCloud(mode); err == nil {
			t.Fatalf("%s must be blocked offline", mode)
		}
	}
	select {
	case <-calls:
		t.Fatal("offline mode made a network request")
	default:
	}
	if err := a.ResumeCloud(); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SyncCloud("auto"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-calls:
	default:
		t.Fatal("resume did not restore network sync")
	}
}
