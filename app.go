package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"

	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/UserExistsError/conpty"
	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
	_ "modernc.org/sqlite"
)

type Profile struct {
	ID, Name, Folder, Host, User, Protocol, Icon string
	Port                                         int
	Password                                     string
	HasPassword, ClearPassword                   bool
}
type App struct {
	ctx         context.Context
	db          *sql.DB
	initErr     error
	sessions    sync.Map
	desktops    sync.Map
	cloudMu     sync.Mutex
	cloudPaused atomic.Bool
	updateMu    sync.Mutex
}

func NewApp() *App { return &App{} }
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	dir, err := os.UserConfigDir()
	if err == nil {
		dir = filepath.Join(dir, "RemoteVIX")
		err = os.MkdirAll(dir, 0700)
	}
	if err == nil {
		a.db, err = sql.Open("sqlite", filepath.Join(dir, "profiles.db"))
	}
	if err == nil {
		a.db.SetMaxOpenConns(1)
		_, err = a.db.Exec("CREATE TABLE IF NOT EXISTS profiles(id TEXT PRIMARY KEY,name TEXT,folder TEXT,host TEXT,user TEXT,protocol TEXT,port INTEGER)")
	}
	if err == nil {
		_, err = a.db.Exec(`CREATE TABLE IF NOT EXISTS folders(name TEXT PRIMARY KEY);
 INSERT OR IGNORE INTO folders SELECT DISTINCT folder FROM profiles WHERE folder<>'';
 CREATE TABLE IF NOT EXISTS cloud_state(id INTEGER PRIMARY KEY,settings BLOB NOT NULL,etag TEXT NOT NULL,localhash TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS icons(kind TEXT,id TEXT,icon TEXT,PRIMARY KEY(kind,id));
 CREATE TRIGGER IF NOT EXISTS delete_profile_icon AFTER DELETE ON profiles BEGIN DELETE FROM icons WHERE kind='profile' AND id=OLD.id; END;
 CREATE TABLE IF NOT EXISTS folder_branches(id TEXT PRIMARY KEY,parent TEXT NOT NULL,label TEXT NOT NULL,UNIQUE(parent,label));
 CREATE TABLE IF NOT EXISTS secrets(id TEXT PRIMARY KEY,cipher BLOB NOT NULL);
 CREATE TRIGGER IF NOT EXISTS delete_profile_secret AFTER DELETE ON profiles BEGIN DELETE FROM secrets WHERE id=OLD.id; END;
 CREATE TABLE IF NOT EXISTS ssh_hosts(address TEXT PRIMARY KEY,fingerprint TEXT NOT NULL);`)
	}
	a.initErr = err
}

const projection = columns + ",EXISTS(SELECT 1 FROM secrets WHERE secrets.id=profiles.id),COALESCE((SELECT icon FROM icons WHERE kind='profile' AND icons.id=profiles.id),'')"
const columns = "id,name,folder,host,user,protocol,port"

func scan(row interface{ Scan(...any) error }) (p Profile, err error) {
	err = row.Scan(&p.ID, &p.Name, &p.Folder, &p.Host, &p.User, &p.Protocol, &p.Port, &p.HasPassword, &p.Icon)
	return
}
func (a *App) Profiles() ([]Profile, error) {
	list := []Profile{}
	if a.initErr != nil {
		return nil, a.initErr
	}
	rows, err := a.db.Query("SELECT " + projection + " FROM profiles ORDER BY folder COLLATE NOCASE,name COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

var hostPattern = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]*$")

func validate(p Profile) error {
	if strings.ContainsAny(p.User, "\r\n\x00") || p.Name == "" || (net.ParseIP(p.Host) == nil && !hostPattern.MatchString(p.Host)) || p.Port < 1 || p.Port > 65535 || (p.Protocol != "SSH" && p.Protocol != "RDP") {
		return errors.New("Проверьте название, адрес, протокол и порт")
	}
	return nil
}
func (a *App) Save(p Profile) error {
	if a.initErr != nil {
		return a.initErr
	}
	p.Name = strings.TrimSpace(p.Name)
	p.Host = strings.TrimSpace(p.Host)
	p.Folder = strings.TrimSpace(p.Folder)
	if err := validate(p); err != nil {
		return err
	}
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if p.Folder != "" {
		if _, err = tx.Exec("INSERT OR IGNORE INTO folders VALUES(?)", p.Folder); err != nil {
			return err
		}
	}
	var keep bool
	if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM secrets WHERE id=?)", p.ID).Scan(&keep); err != nil {
		return err
	}
	if (p.Password != "" || keep && !p.ClearPassword) && strings.TrimSpace(p.User) == "" {
		return errors.New("Введите логин для сохранённого пароля")
	}
	if keep && p.Password == "" && !p.ClearPassword {
		var host, user, proto string
		var port int
		if err = tx.QueryRow("SELECT host,user,protocol,port FROM profiles WHERE id=?", p.ID).Scan(&host, &user, &proto, &port); err != nil {
			return err
		}
		if host != p.Host || user != p.User || proto != p.Protocol || port != p.Port {
			return errors.New("Для нового адреса или логина введите пароль заново либо удалите сохранённый пароль")
		}
	}
	_, err = tx.Exec("INSERT OR REPLACE INTO profiles ("+columns+") VALUES(?,?,?,?,?,?,?)", p.ID, p.Name, p.Folder, p.Host, p.User, p.Protocol, p.Port)
	if err != nil {
		return err
	}
	if p.Password != "" {
		plain := utf16bytes(p.Password)
		cipher, e := cryptBytes(plain, true)
		clear(plain)
		if e != nil {
			return e
		}
		_, err = tx.Exec("INSERT OR REPLACE INTO secrets VALUES(?,?)", p.ID, cipher)
	} else if p.ClearPassword {
		_, err = tx.Exec("DELETE FROM secrets WHERE id=?", p.ID)
	}
	if err != nil {
		return err
	}
	if err = writeIcon(tx, "profile", p.ID, p.Icon); err != nil {
		return err
	}
	return tx.Commit()
}

// MoveProfile updates the folder independently of the profile credentials and icon.
func (a *App) MoveProfile(id, from, to string) error {
	if a.initErr != nil {
		return a.initErr
	}
	if from == to {
		return nil
	}
	result, err := a.db.Exec(`UPDATE profiles SET folder=?
 WHERE id=? AND folder=? AND (?='' OR EXISTS(SELECT 1 FROM folders WHERE name=?))`, to, id, from, to, to)
	if err != nil {
		return err
	}
	moved, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if moved != 1 {
		return errors.New("Подключение или папка изменились. Обновите каталог и попробуйте снова")
	}
	return nil
}
func (a *App) Delete(id string) error {
	if a.initErr != nil {
		return a.initErr
	}
	_, err := a.db.Exec("DELETE FROM profiles WHERE id=?", id)
	return err
}
func (a *App) Connect(id, tab string, cols, rows int) error {
	if a.initErr != nil {
		return a.initErr
	}
	p, err := scan(a.db.QueryRow("SELECT "+projection+" FROM profiles WHERE id=?", id))
	if err != nil {
		return err
	}
	if err = validate(p); err != nil {
		return err
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	var cipher []byte
	if p.HasPassword {
		if err = a.db.QueryRow("SELECT cipher FROM secrets WHERE id=?", id).Scan(&cipher); err != nil {
			return err
		}
	}
	if p.Protocol == "SSH" && (cols < 2 || rows < 1 || cols > 32767 || rows > 32767) {
		return errors.New("Некорректный размер терминала")
	}
	if p.Protocol == "RDP" {
		return a.startDesktop(tab, p, cipher, cols, rows)
	}
	if p.HasPassword {
		return a.passwordSSH(p, tab, cipher, cols, rows)
	}
	args := []string{filepath.Join(sys, "OpenSSH", "ssh.exe"), "-p", strconv.Itoa(p.Port)}
	if p.User != "" {
		args = append(args, "-l", p.User)
	}
	args = append(args, "--", p.Host)
	pt, err := conpty.Start(windows.ComposeCommandLine(args), conpty.ConPtyDimensions(cols, rows))
	if err != nil {
		return err
	}
	a.sessions.Store(tab, pt)
	go func() {
		buf := make([]byte, 8192)
		for {
			n, e := pt.Read(buf)
			if n > 0 {
				runtime.EventsEmit(a.ctx, "output-"+tab, base64.StdEncoding.EncodeToString(buf[:n]))
			}
			if e != nil {
				break
			}
		}
	}()
	go func() {
		code, _ := pt.Wait(context.Background())
		a.CloseSession(tab)
		runtime.EventsEmit(a.ctx, "ended-"+tab, fmt.Sprint(code))
	}()
	return nil
}
func (a *App) Input(id, data string) error {
	if pt, ok := a.sessions.Load(id); ok {
		_, err := pt.(terminalSession).Write([]byte(data))
		return err
	}
	return nil
}
func (a *App) Resize(id string, cols, rows int) {
	if pt, ok := a.sessions.Load(id); ok && cols > 0 && rows > 0 {
		pt.(terminalSession).Resize(cols, rows)
	}
}
func (a *App) CloseSession(id string) {
	if s, ok := a.desktops.LoadAndDelete(id); ok {
		s.(*desktopSession).close()
	}
	if pt, ok := a.sessions.LoadAndDelete(id); ok {
		pt.(terminalSession).Close()
	}
}
func (a *App) shutdown(ctx context.Context) {
	a.desktops.Range(func(key, value any) bool { a.CloseSession(key.(string)); return true })
	a.sessions.Range(func(key, value any) bool { a.CloseSession(key.(string)); return true })
	if a.db != nil {
		a.db.Close()
	}
}
