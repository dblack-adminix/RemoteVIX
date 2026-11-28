package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type cloudCatalog struct {
	Folders  []Folder
	Profiles []Profile
}

func catalogBytes(tx *sql.Tx) ([]byte, bool, error) {
	folders, e := loadFolders(tx)
	if e != nil {
		return nil, false, e
	}
	doc := cloudCatalog{Folders: folders, Profiles: []Profile{}}
	rows, e := tx.Query("SELECT " + columns + ",COALESCE((SELECT icon FROM icons WHERE kind='profile' AND icons.id=profiles.id),''),(SELECT cipher FROM secrets WHERE id=profiles.id) FROM profiles ORDER BY id")
	if e != nil {
		return nil, false, e
	}
	defer rows.Close()
	for rows.Next() {
		var p Profile
		var blob []byte
		if e = rows.Scan(&p.ID, &p.Name, &p.Folder, &p.Host, &p.User, &p.Protocol, &p.Port, &p.Icon, &blob); e != nil {
			return nil, false, e
		}
		if len(blob) > 0 {
			p.Password, e = unpackPassword(blob)
			if e != nil {
				return nil, false, e
			}
		}
		doc.Profiles = append(doc.Profiles, p)
	}
	if e = rows.Err(); e != nil {
		return nil, false, e
	}
	b, e := json.Marshal(doc)
	return b, len(folders)+len(doc.Profiles) == 0, e
}
func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func restoreCatalog(tx *sql.Tx, data []byte) error {
	var d cloudCatalog
	if e := json.Unmarshal(data, &d); e != nil || d.Folders == nil || d.Profiles == nil {
		return errors.New("Повреждён облачный каталог")
	}
	parents := map[string]string{}
	for _, f := range d.Folders {
		if _, ok := parents[f.ID]; ok || f.ID == "" || f.Name == "" || (f.Parent == "" && f.ID != f.Name) {
			return errors.New("Некорректная папка")
		}
		parents[f.ID] = f.Parent
	}
	for id := range parents {
		for depth := 0; id != ""; depth++ {
			parent, ok := parents[id]
			if !ok || depth > 256 {
				return errors.New("Некорректное дерево папок")
			}
			id = parent
		}
	}
	if _, e := tx.Exec("DELETE FROM profiles;DELETE FROM folder_branches;DELETE FROM folders;DELETE FROM icons;DELETE FROM secrets"); e != nil {
		return e
	}
	for _, f := range d.Folders {
		if _, e := tx.Exec("INSERT INTO folders VALUES(?)", f.ID); e != nil {
			return e
		}
		if f.Parent != "" {
			if _, e := tx.Exec("INSERT INTO folder_branches VALUES(?,?,?)", f.ID, f.Parent, f.Name); e != nil {
				return e
			}
		}
		if e := writeIcon(tx, "folder", f.ID, f.Icon); e != nil {
			return e
		}
	}
	for _, p := range d.Profiles {
		if _, ok := parents[p.Folder]; p.ID == "" || p.Folder != "" && !ok {
			return errors.New("Некорректный профиль")
		}
		if _, e := tx.Exec("INSERT INTO profiles("+columns+") VALUES(?,?,?,?,?,?,?)", p.ID, p.Name, p.Folder, p.Host, p.User, p.Protocol, p.Port); e != nil {
			return e
		}
		if e := writeIcon(tx, "profile", p.ID, p.Icon); e != nil {
			return e
		}
		if p.Password != "" {
			plain := utf16bytes(p.Password)
			blob, e := cryptBytes(plain, true)
			clear(plain)
			if e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO secrets VALUES(?,?)", p.ID, blob); e != nil {
				return e
			}
		}
	}
	return nil
}
func sameCatalog(tx *sql.Tx, b []byte) error {
	current, _, e := catalogBytes(tx)
	if e != nil {
		return e
	}
	defer clear(current)
	if !bytes.Equal(current, b) {
		return errors.New("Каталог изменился во время синхронизации. Повторите операцию")
	}
	return nil
}
