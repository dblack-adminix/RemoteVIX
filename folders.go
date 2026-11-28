package main

import (
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"strings"
)

type Folder struct{ ID, Parent, Name, Icon string }

func (a *App) FolderTree() ([]Folder, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	return loadFolders(a.db)
}
func loadFolders(db interface {
	Query(string, ...any) (*sql.Rows, error)
}) ([]Folder, error) {
	rows, err := db.Query(`SELECT f.name,COALESCE(b.parent,''),COALESCE(b.label,f.name),COALESCE((SELECT icon FROM icons WHERE kind='folder' AND id=f.name),'')
 FROM folders f LEFT JOIN folder_branches b ON b.id=f.name ORDER BY 3 COLLATE NOCASE,1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Folder{}
	for rows.Next() {
		var f Folder
		if err := rows.Scan(&f.ID, &f.Parent, &f.Name, &f.Icon); err != nil {
			return nil, err
		}
		list = append(list, f)
	}
	return list, rows.Err()
}
func (a *App) AddFolder(parent, name string) (string, error) {
	if a.initErr != nil {
		return "", a.initErr
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("Введите название папки")
	}
	if parent == "" {
		return name, a.CreateFolder(name)
	}
	tx, err := a.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var exists bool
	if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM folders WHERE name=?)", parent).Scan(&exists); err != nil {
		return "", err
	}
	if !exists {
		return "", errors.New("Родительская папка не найдена")
	}
	id := uuid.NewString()
	if _, err = tx.Exec("INSERT INTO folders(name) VALUES(?)", id); err != nil {
		return "", err
	}
	result, err := tx.Exec("INSERT OR IGNORE INTO folder_branches(id,parent,label) VALUES(?,?,?)", id, parent, name)
	if err != nil {
		return "", err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", errors.New("В этой папке уже есть подпапка с таким названием")
	}
	return id, tx.Commit()
}
