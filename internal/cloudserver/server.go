package cloudserver

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"io"
	_ "modernc.org/sqlite"
	"net/http"
	"strings"
)

type Server struct {
	DB   *sql.DB
	auth chan struct{}
}

func Open(path string) (*Server, error) {
	db, e := sql.Open("sqlite", path)
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	_, e = db.Exec("PRAGMA busy_timeout=5000; CREATE TABLE IF NOT EXISTS accounts(name TEXT PRIMARY KEY,hash BLOB NOT NULL); CREATE TABLE IF NOT EXISTS vaults(account TEXT PRIMARY KEY,etag TEXT NOT NULL,body BLOB NOT NULL)")
	if e != nil {
		db.Close()
		return nil, e
	}
	return &Server{DB: db, auth: make(chan struct{}, 8)}, nil
}
func (s *Server) AddUser(name string, password []byte) error {
	if strings.TrimSpace(name) == "" || strings.Contains(name, ":") || len(password) == 0 {
		return errors.New("Введите логин и пароль")
	}
	hash, e := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	_, e = s.DB.Exec("INSERT INTO accounts VALUES(?,?)", name, hash)
	return e
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/healthz" {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
		} else if err := s.DB.PingContext(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
		return
	}
	if r.URL.Path != "/api/v1/vault" {
		http.NotFound(w, r)
		return
	}
	user, password, ok := r.BasicAuth()
	if !ok {
		w.Header().Set("WWW-Authenticate", `Basic realm="RemoteVIX"`)
		w.WriteHeader(401)
		return
	}
	select {
	case s.auth <- struct{}{}:
	default:
		w.WriteHeader(429)
		return
	}
	var hash []byte
	e := s.DB.QueryRowContext(r.Context(), "SELECT hash FROM accounts WHERE name=?", user).Scan(&hash)
	valid := e == nil && bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
	<-s.auth
	if !valid {
		w.WriteHeader(401)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case "GET", "HEAD":
		var tag string
		var data []byte
		if r.Method == "HEAD" {
			e = s.DB.QueryRowContext(r.Context(), "SELECT etag FROM vaults WHERE account=?", user).Scan(&tag)
		} else {
			e = s.DB.QueryRowContext(r.Context(), "SELECT etag,body FROM vaults WHERE account=?", user).Scan(&tag, &data)
		}
		if errors.Is(e, sql.ErrNoRows) {
			w.WriteHeader(404)
			return
		}
		if e != nil {
			w.WriteHeader(500)
			return
		}
		if expect := r.Header.Get("If-Match"); expect != "" && expect != tag {
			w.WriteHeader(412)
			return
		}
		w.Header().Set("ETag", tag)
		w.Header().Set("Content-Type", "application/octet-stream")
		if r.Method == "GET" {
			w.Write(data)
		}
	case "PUT":
		data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 32<<20))
		if e != nil {
			w.WriteHeader(413)
			return
		}
		if len(data) == 0 {
			w.WriteHeader(400)
			return
		}
		tag := fmt.Sprintf("\"%x\"", sha256.Sum256(data))
		var res sql.Result
		if r.Header.Get("If-None-Match") == "*" {
			res, e = s.DB.ExecContext(r.Context(), "INSERT OR IGNORE INTO vaults VALUES(?,?,?)", user, tag, data)
		} else if old := r.Header.Get("If-Match"); old != "" {
			res, e = s.DB.ExecContext(r.Context(), "UPDATE vaults SET etag=?,body=? WHERE account=? AND etag=?", tag, data, user, old)
		} else {
			w.WriteHeader(428)
			return
		}
		if e != nil {
			w.WriteHeader(500)
			return
		}
		n, e := res.RowsAffected()
		if e != nil {
			w.WriteHeader(500)
			return
		}
		if n != 1 {
			w.WriteHeader(412)
			return
		}
		w.Header().Set("ETag", tag)
		w.WriteHeader(204)
	default:
		w.Header().Set("Allow", "HEAD, GET, PUT")
		w.WriteHeader(405)
	}
}
