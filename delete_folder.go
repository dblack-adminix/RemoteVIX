package main

import "errors"

const subtree = `WITH RECURSIVE tree(id) AS (
 SELECT ?
 UNION SELECT b.id FROM folder_branches b JOIN tree t ON t.id=b.parent
) `

func (a *App) DeleteFolder(id string, expectedFolders, expectedProfiles int) error {
	if a.initErr != nil {
		return a.initErr
	}
	if id == "" {
		return errors.New("Выберите папку")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var folders, profiles int
	err = tx.QueryRow(subtree+"SELECT COUNT(*),(SELECT COUNT(*) FROM profiles WHERE folder IN (SELECT id FROM tree)) FROM folders WHERE name IN (SELECT id FROM tree)", id).Scan(&folders, &profiles)
	if err != nil {
		return err
	}
	if folders == 0 || folders != expectedFolders || profiles != expectedProfiles {
		return errors.New("Состав папки изменился. Откройте подтверждение ещё раз")
	}
	for _, statement := range []string{
		"DELETE FROM profiles WHERE folder IN (SELECT id FROM tree)",
		"DELETE FROM icons WHERE kind='folder' AND id IN (SELECT id FROM tree)",
		// Keep the hierarchy intact until its IDs have been materialized.
		"DELETE FROM folders WHERE name IN (SELECT id FROM tree)",
		"DELETE FROM folder_branches WHERE id IN (SELECT id FROM tree)",
	} {
		if _, err = tx.Exec(subtree+statement, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
