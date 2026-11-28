package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"database/sql"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/pbkdf2"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type xmlCatalog struct {
	XMLName    xml.Name
	Namespace  string      `xml:"xmlns:mrng,attr,omitempty"`
	Name       string      `xml:"Name,attr"`
	Export     bool        `xml:"Export,attr"`
	Version    string      `xml:"ConfVersion,attr"`
	Engine     string      `xml:"EncryptionEngine,attr"`
	Mode       string      `xml:"BlockCipherMode,attr"`
	Iterations int         `xml:"KdfIterations,attr"`
	Full       bool        `xml:"FullFileEncryption,attr"`
	Protected  string      `xml:"Protected,attr"`
	Nodes      []*xmlEntry `xml:"Node"`
}
type xmlEntry struct {
	Type      string      `xml:"Type,attr"`
	ID        string      `xml:"Id,attr"`
	Name      string      `xml:"Name,attr"`
	Host      string      `xml:"Hostname,attr"`
	Protocol  string      `xml:"Protocol,attr"`
	Port      string      `xml:"Port,attr"`
	User      string      `xml:"Username,attr"`
	Domain    string      `xml:"Domain,attr"`
	Password  string      `xml:"Password,attr"`
	Icon      string      `xml:"Icon,attr"`
	LocalIcon string      `xml:"RemoteVIXIcon,attr,omitempty"`
	Extra     []xml.Attr  `xml:",any,attr"`
	Children  []*xmlEntry `xml:"Node"`
}

func (n xmlEntry) effective(parent xmlEntry) xmlEntry {
	for _, a := range n.Extra {
		if !strings.EqualFold(a.Value, "true") {
			continue
		}
		switch a.Name.Local {
		case "InheritUsername":
			n.User = parent.User
		case "InheritPassword":
			n.Password = parent.Password
		case "InheritDomain":
			n.Domain = parent.Domain
		case "InheritProtocol":
			n.Protocol = parent.Protocol
		case "InheritPort":
			n.Port = parent.Port
		case "InheritIcon":
			n.Icon = parent.Icon
			n.LocalIcon = parent.LocalIcon
		}
	}
	return n
}
func fileCipher(pass string, salt []byte, count int) (cipher.AEAD, error) {
	key := pbkdf2.Key([]byte(pass), salt, count, 32, sha1.New)
	defer clear(key)
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithNonceSize(block, 16)
}
func encryptField(text, pass string, count int) (string, error) {
	header := make([]byte, 32)
	if _, e := rand.Read(header); e != nil {
		return "", e
	}
	a, e := fileCipher(pass, header[:16], count)
	if e != nil {
		return "", e
	}
	return base64.StdEncoding.EncodeToString(a.Seal(header, header[16:], []byte(text), header[:16])), nil
}
func decryptField(field, pass string, count int) (string, error) {
	b, e := base64.StdEncoding.DecodeString(field)
	if e != nil || len(b) < 48 {
		return "", errors.New("Повреждено зашифрованное поле XML")
	}
	a, e := fileCipher(pass, b[:16], count)
	if e != nil {
		return "", e
	}
	plain, e := a.Open(nil, b[16:32], b[32:], b[:16])
	if e != nil {
		return "", errors.New("Не удалось открыть пароли. Проверьте пароль файла mRemoteNG")
	}
	defer clear(plain)
	return string(plain), nil
}

var xmlFilters = []runtime.FileFilter{{DisplayName: "XML mRemoteNG", Pattern: "*.xml"}}

func (a *App) ChooseImport() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Импорт mRemoteNG", Filters: xmlFilters})
}
func (a *App) ExportXML(password string, secrets bool) (string, error) {
	if a.initErr != nil {
		return "", a.initErr
	}
	if password == "" {
		return "", errors.New("Задайте пароль XML-файла")
	}
	path, e := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "Экспорт mRemoteNG", DefaultFilename: "RemoteVIX.xml", Filters: xmlFilters})
	if e != nil || path == "" {
		return "", e
	}
	return path, a.exportCatalog(path, password, secrets)
}

type ImportResult struct{ Added, Existing, Skipped, Folders, Passwords, WithoutHost int }

func folderForImport(tx *sql.Tx, parent, name string) (string, error) {
	if parent == "" {
		_, e := tx.Exec("INSERT OR IGNORE INTO folders(name) VALUES(?)", name)
		return name, e
	}
	var id string
	e := tx.QueryRow("SELECT id FROM folder_branches WHERE parent=? AND label=?", parent, name).Scan(&id)
	if !errors.Is(e, sql.ErrNoRows) {
		return id, e
	}
	id = uuid.NewString()
	if _, e = tx.Exec("INSERT INTO folders(name) VALUES(?)", id); e != nil {
		return "", e
	}
	_, e = tx.Exec("INSERT INTO folder_branches VALUES(?,?,?)", id, parent, name)
	return id, e
}
func iconFromXML(n xmlEntry) string {
	if n.LocalIcon != "" {
		return n.LocalIcon
	}
	switch strings.ToLower(n.Icon) {
	case "virtual machine":
		return "vm"
	case "database":
		return "database"
	case "server":
		return "server"
	case "folder":
		return "folder"
	}
	return ""
}
func writeIcon(tx *sql.Tx, kind, id, icon string) error {
	_, e := tx.Exec("INSERT OR REPLACE INTO icons(kind,id,icon) VALUES(?,?,?)", kind, id, icon)
	return e
}
func (a *App) SetFolderIcon(id, icon string) error {
	if a.initErr != nil {
		return a.initErr
	}
	_, e := a.db.Exec("INSERT OR REPLACE INTO icons SELECT 'folder',name,? FROM folders WHERE name=?", icon, id)
	return e
}
func (a *App) ImportXML(path, password string, withPasswords bool) (ImportResult, error) {
	var result ImportResult
	if a.initErr != nil {
		return result, a.initErr
	}
	f, e := os.Open(path)
	if e != nil {
		return result, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return result, e
	}
	if info.Size() > 32<<20 {
		return result, errors.New("Размер XML превышает 32 МБ")
	}
	var d xmlCatalog
	decoder := xml.NewDecoder(f)
	if e = decoder.Decode(&d); e != nil {
		return result, errors.New("Не удалось прочитать XML")
	}
	if d.XMLName.Local != "Connections" || d.Full {
		return result, errors.New("Нужен XML дерева mRemoteNG с открытой структурой папок")
	}
	if withPasswords {
		if d.Engine != "AES" || d.Mode != "GCM" || d.Iterations < 1 || d.Iterations > 1000000 {
			return result, errors.New("Для паролей нужен ключ файла и формат AES-GCM")
		}
		if password == "" {
			// mRemoteNG 1.76 uses its built-in key when no personal master password is set.
			const builtInKey = "mR3m"
			marker, err := decryptField(d.Protected, builtInKey, d.Iterations)
			if err != nil || (marker != "ThisIsNotProtected" && marker != "ThisIsProtected") {
				return result, errors.New("Введите мастер-пароль этого XML-файла")
			}
			password = builtInKey
		} else if d.Protected != "" {
			if _, e = decryptField(d.Protected, password, d.Iterations); e != nil {
				return result, e
			}
		}
	}
	tx, e := a.db.Begin()
	if e != nil {
		return result, e
	}
	defer tx.Rollback()
	var visit func([]*xmlEntry, string, xmlEntry) error
	visit = func(nodes []*xmlEntry, parent string, defaults xmlEntry) error {
		for i, raw := range nodes {
			n := raw.effective(defaults)
			name := strings.TrimSpace(n.Name)
			if name == "" {
				name = "Без названия"
			}
			icon := iconFromXML(n)
			if n.Type == "Container" {
				id, e := folderForImport(tx, parent, name)
				if e != nil {
					return e
				}
				result.Folders++
				if icon != "" {
					if _, e = tx.Exec("INSERT OR IGNORE INTO icons VALUES('folder',?,?)", id, icon); e != nil {
						return e
					}
				}
				if e = visit(n.Children, id, n); e != nil {
					return e
				}
				continue
			}
			protocol := strings.ToUpper(n.Protocol)
			if protocol == "SSH2" {
				protocol = "SSH"
			}
			if n.Type != "Connection" || (protocol != "SSH" && protocol != "RDP") {
				result.Skipped++
				continue
			}
			port, e := strconv.Atoi(n.Port)
			if n.Port == "" {
				port = 22
				if protocol == "RDP" {
					port = 3389
				}
			} else if e != nil || port < 1 || port > 65535 {
				result.Skipped++
				continue
			}
			user := n.User
			if protocol == "RDP" && n.Domain != "" && user != "" && !strings.ContainsAny(user, "\\@") {
				user = n.Domain + "\\" + user
			}
			id := n.ID
			if id == "" {
				id = uuid.NewSHA1(uuid.NameSpaceOID, []byte(fmt.Sprintf("%s/%d/%s/%s", parent, i, name, n.Host))).String()
			}
			res, e := tx.Exec("INSERT OR IGNORE INTO profiles("+columns+") VALUES(?,?,?,?,?,?,?)", id, name, parent, n.Host, user, protocol, port)
			if e != nil {
				return e
			}
			added, e := res.RowsAffected()
			if e != nil {
				return e
			}
			if added == 0 {
				result.Existing++
			} else {
				result.Added++
				if n.Host == "" {
					result.WithoutHost++
				}
				if icon != "" {
					if e = writeIcon(tx, "profile", id, icon); e != nil {
						return e
					}
				}
			}
			if withPasswords && n.Password != "" {
				var matches bool
				e = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM profiles WHERE id=? AND host=? AND user=? AND protocol=? AND port=?) AND NOT EXISTS(SELECT 1 FROM secrets WHERE id=?)", id, n.Host, user, protocol, port, id).Scan(&matches)
				if e != nil {
					return e
				}
				if matches {
					pass, e := decryptField(n.Password, password, d.Iterations)
					if e != nil {
						return e
					}
					if pass != "" {
						plain := utf16bytes(pass)
						blob, e := cryptBytes(plain, true)
						clear(plain)
						if e != nil {
							return e
						}
						if _, e = tx.Exec("INSERT INTO secrets VALUES(?,?)", id, blob); e != nil {
							return e
						}
						result.Passwords++
					}
				}
			}
		}
		return nil
	}
	if e = visit(d.Nodes, "", xmlEntry{}); e != nil {
		return ImportResult{}, e
	}
	return result, tx.Commit()
}
func nativeIcon(icon string) string {
	switch icon {
	case "vm":
		return "Virtual Machine"
	case "database":
		return "Database"
	case "server":
		return "Server"
	}
	return "mRemoteNG"
}
func (a *App) exportCatalog(path, pass string, secrets bool) error {
	d := xmlCatalog{XMLName: xml.Name{Local: "mrng:Connections"}, Namespace: "http://mremoteng.org", Name: "RemoteVIX", Export: true, Version: "2.6", Engine: "AES", Mode: "GCM", Iterations: 10000}
	var e error
	d.Protected, e = encryptField("ThisIsProtected", pass, d.Iterations)
	if e != nil {
		return e
	}
	tx, e := a.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	folders, e := loadFolders(tx)
	if e != nil {
		return e
	}
	byID := map[string]*xmlEntry{}
	for _, f := range folders {
		byID[f.ID] = &xmlEntry{Type: "Container", Name: f.Name, ID: uuid.NewSHA1(uuid.NameSpaceOID, []byte("folder:"+f.ID)).String(), Icon: nativeIcon(f.Icon), LocalIcon: f.Icon, Protocol: "RDP", Port: "3389"}
	}
	attach := func(parent string, n *xmlEntry) {
		if folder := byID[parent]; folder != nil {
			folder.Children = append(folder.Children, n)
		} else {
			d.Nodes = append(d.Nodes, n)
		}
	}
	for _, f := range folders {
		attach(f.Parent, byID[f.ID])
	}
	rows, e := tx.Query("SELECT "+columns+",COALESCE((SELECT icon FROM icons WHERE kind='profile' AND icons.id=profiles.id),''),(SELECT cipher FROM secrets WHERE id=profiles.id AND ?) FROM profiles ORDER BY name,id", secrets)
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var p Profile
		var blob []byte
		if e = rows.Scan(&p.ID, &p.Name, &p.Folder, &p.Host, &p.User, &p.Protocol, &p.Port, &p.Icon, &blob); e != nil {
			return e
		}
		n := &xmlEntry{Type: "Connection", ID: p.ID, Name: p.Name, Host: p.Host, Protocol: p.Protocol, User: p.User, Port: strconv.Itoa(p.Port), Icon: nativeIcon(p.Icon), LocalIcon: p.Icon}
		if n.Protocol == "SSH" {
			n.Protocol = "SSH2"
		}
		if len(blob) > 0 {
			plain, e := unpackPassword(blob)
			if e != nil {
				return e
			}
			n.Password, e = encryptField(plain, pass, d.Iterations)
			if e != nil {
				return e
			}
		}
		attach(p.Folder, n)
	}
	if e = rows.Err(); e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".remotevix-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, e = io.WriteString(f, xml.Header); e != nil {
		return e
	}
	enc := xml.NewEncoder(f)
	enc.Indent("", "  ")
	if e = enc.Encode(d); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
