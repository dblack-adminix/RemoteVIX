package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestTransferRoundTrip(t *testing.T) {
	ctx := context.Background()
	newCatalog := func() *App {
		t.Setenv("APPDATA", t.TempDir())
		a := NewApp()
		a.startup(ctx)
		t.Cleanup(func() { a.shutdown(ctx) })
		return a
	}
	a := newCatalog()
	folder, e := a.AddFolder("", "Проекты")
	if e != nil {
		t.Fatal(e)
	}
	child, e := a.AddFolder(folder, "Европа")
	if e != nil {
		t.Fatal(e)
	}
	if e = a.SetFolderIcon(child, "cloud"); e != nil {
		t.Fatal(e)
	}
	p := Profile{ID: "test", Name: "Тест", Host: "localhost", Protocol: "SSH", Port: 22, User: "user", Password: "Тест🔒123", Folder: child, Icon: "shield"}
	if e = a.Save(p); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "roundtrip.xml")
	if e = a.exportCatalog(path, "test-pass", true); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(path)
	if e != nil || bytes.Contains(data, []byte(p.Password)) {
		t.Fatal("export confidentiality")
	}
	b := newCatalog()
	if _, e = b.ImportXML(path, "incorrect", true); e == nil {
		t.Fatal("invalid key accepted")
	}
	r, e := b.ImportXML(path, "", false)
	if e != nil || r.Added != 1 || r.Folders != 2 || r.Passwords != 0 {
		t.Fatal(r, e)
	}
	r, e = b.ImportXML(path, "test-pass", true)
	if e != nil || r.Added != 0 || r.Existing != 1 || r.Passwords != 1 {
		t.Fatal(r, e)
	}
	list, e := b.Profiles()
	if e != nil || len(list) != 1 || !list[0].HasPassword || list[0].Icon != "shield" {
		t.Fatal("profile round trip", e)
	}
	f, e := b.FolderTree()
	if e != nil {
		t.Fatal(e)
	}
	for _, node := range f {
		if node.ID == list[0].Folder && node.Parent == folder && node.Icon == "cloud" {
			return
		}
	}
	t.Fatal("folder round trip")
}
func TestProvidedCatalog(t *testing.T) {
	path := os.Getenv("REMOTEVIX_TEST_XML")
	if path == "" {
		t.Skip("no sample supplied")
	}
	t.Setenv("APPDATA", t.TempDir())
	ctx := context.Background()
	a := NewApp()
	a.startup(ctx)
	defer a.shutdown(ctx)
	r, e := a.ImportXML(path, "", false)
	if e != nil || r.Added != 128 || r.Folders != 27 || r.WithoutHost != 1 || r.Skipped != 0 {
		t.Fatal(r, e)
	}
	r, e = a.ImportXML(path, "", false)
	if e != nil || r.Existing != 128 || r.Added != 0 {
		t.Fatal(r, e)
	}
}
