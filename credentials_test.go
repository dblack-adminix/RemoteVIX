package main

import (
	"bytes"
	"context"
	"testing"
)

func TestCredentialsAndFolders(t *testing.T) {
	t.Setenv("AppData", t.TempDir())
	ctx := context.Background()
	a := NewApp()
	a.startup(ctx)
	if err := a.CreateFolder("Пустая"); err != nil {
		t.Fatal(err)
	}
	p := Profile{Name: "Локальный тест", User: "test", Password: "Тест🔒123", Protocol: "SSH", Host: "localhost", Port: 22}
	if err := a.Save(p); err != nil {
		t.Fatal(err)
	}
	a.shutdown(ctx)
	a = NewApp()
	a.startup(ctx)
	defer a.shutdown(ctx)
	folders, err := a.Folders()
	if err != nil || len(folders) != 1 || folders[0] != "Пустая" {
		t.Fatal("folder persistence", err)
	}
	profiles, err := a.Profiles()
	if err != nil || len(profiles) != 1 || !profiles[0].HasPassword || profiles[0].Password != "" {
		t.Fatal("profile metadata", err)
	}
	saved := profiles[0]
	saved.Folder = folders[0]
	if err := a.Save(saved); err != nil {
		t.Fatal(err)
	}
	var blob []byte
	if err := a.db.QueryRow("SELECT cipher FROM secrets WHERE id=?", saved.ID).Scan(&blob); err != nil {
		t.Fatal(err)
	}
	plain, err := unpackPassword(blob)
	if err != nil || plain != p.Password || bytes.Contains(blob, utf16bytes(p.Password)) {
		t.Fatal("DPAPI roundtrip", err)
	}
	saved.ClearPassword = true
	if err := a.Save(saved); err != nil {
		t.Fatal(err)
	}
	profiles, err = a.Profiles()
	if err != nil || profiles[0].HasPassword {
		t.Fatal("clear password", err)
	}
}
