package main

import (
	"encoding/binary"
	"errors"

	"golang.org/x/sys/windows"

	"strings"
	"unicode/utf16"
	"unsafe"
)

func utf16bytes(s string) []byte {
	units := utf16.Encode([]rune(s))
	b := make([]byte, 2*len(units))
	for i, u := range units {
		binary.LittleEndian.PutUint16(b[i*2:], u)
	}
	return b
}

// Both SQLite and the RDP client use the current user's DPAPI protection.
func cryptBytes(input []byte, encrypt bool) ([]byte, error) {
	if len(input) == 0 {
		return nil, nil
	}
	in := windows.DataBlob{Size: uint32(len(input)), Data: &input[0]}
	var out windows.DataBlob
	var err error
	if encrypt {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	raw := unsafe.Slice(out.Data, int(out.Size))
	result := append([]byte(nil), raw...)
	clear(raw)
	return result, nil
}
func unpackPassword(cipher []byte) (string, error) {
	plain, err := cryptBytes(cipher, false)
	if err != nil {
		return "", err
	}
	defer clear(plain)
	if len(plain)%2 != 0 {
		return "", errors.New("Некорректный формат пароля")
	}
	units := make([]uint16, len(plain)/2)
	defer clear(units)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(plain[i*2:])
	}
	return string(utf16.Decode(units)), nil
}
func (a *App) Folders() ([]string, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	rows, err := a.db.Query("SELECT name FROM folders ORDER BY name COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
func (a *App) CreateFolder(name string) error {
	if a.initErr != nil {
		return a.initErr
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("Введите название папки")
	}
	res, err := a.db.Exec("INSERT OR IGNORE INTO folders(name) VALUES(?)", name)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if n == 0 && err == nil {
		return errors.New("Такая папка уже существует")
	}
	return err
}
