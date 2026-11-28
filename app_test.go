package main

import (
	"context"
	"testing"
)

func TestProfileLifecycle(t *testing.T) {
	t.Setenv("AppData", t.TempDir())
	ctx := context.Background()
	a := NewApp()
	a.startup(ctx)
	p := Profile{Name: "Лаборатория", Host: "localhost", Protocol: "SSH", Port: 22, Folder: "Тест"}
	if err := a.Save(p); err != nil {
		t.Fatal(err)
	}
	a.shutdown(ctx)
	a = NewApp()
	a.startup(ctx)
	defer a.shutdown(ctx)
	list, err := a.Profiles()
	if err != nil || len(list) != 1 || list[0].Name != p.Name {
		t.Fatalf("reload: %v %v", list, err)
	}
	p = list[0]
	p.Port = 2222
	if err = a.Save(p); err != nil {
		t.Fatal(err)
	}
	list, err = a.Profiles()
	if err != nil || len(list) != 1 || list[0].Port != 2222 {
		t.Fatalf("edit: %v %v", list, err)
	}
	p.Host = "-oProxyCommand"
	if a.Save(p) == nil {
		t.Fatal("accepted invalid hostname")
	}
	if err = a.Delete(p.ID); err != nil {
		t.Fatal(err)
	}
	list, err = a.Profiles()
	if err != nil || len(list) != 0 {
		t.Fatalf("delete: %v %v", list, err)
	}
}
