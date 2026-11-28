package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"strconv"
	"time"
)

type terminalSession interface {
	Write([]byte) (int, error)
	Resize(int, int) error
	Close() error
}
type passwordSession struct {
	*ssh.Session
	input  io.WriteCloser
	client *ssh.Client
}

func (s *passwordSession) Write(b []byte) (int, error) { return s.input.Write(b) }
func (s *passwordSession) Resize(cols, rows int) error { return s.WindowChange(rows, cols) }
func (s *passwordSession) Close() error                { return s.client.Close() }

type terminalOutput struct {
	ctx context.Context
	tab string
}

func (o terminalOutput) Write(b []byte) (int, error) {
	runtime.EventsEmit(o.ctx, "output-"+o.tab, base64.StdEncoding.EncodeToString(b))
	return len(b), nil
}

func (a *App) verifyKey(address string, remote net.Addr, key ssh.PublicKey) error {
	fingerprint := ssh.FingerprintSHA256(key)
	var saved string
	err := a.db.QueryRow("SELECT fingerprint FROM ssh_hosts WHERE address=?", address).Scan(&saved)
	if errors.Is(err, sql.ErrNoRows) {
		answer, e := runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{Type: runtime.QuestionDialog, Title: "Первое подключение SSH", Message: fmt.Sprintf("Доверять ключу сервера %s?\n\n%s\n\nСверьте отпечаток ключа с администратором.", address, fingerprint), Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No"})
		if e != nil {
			return e
		}
		if answer != "Yes" {
			return errors.New("Подключение отменено")
		}
		if _, e = a.db.Exec("INSERT OR IGNORE INTO ssh_hosts VALUES(?,?)", address, fingerprint); e != nil {
			return e
		}
		err = a.db.QueryRow("SELECT fingerprint FROM ssh_hosts WHERE address=?", address).Scan(&saved)
	}
	if err != nil {
		return err
	}
	if saved != fingerprint {
		return errors.New("Ключ SSH-сервера изменился. Подключение остановлено")
	}
	return nil
}
func (a *App) passwordSSH(p Profile, tab string, cipher []byte, cols, rows int) error {
	pass, err := unpackPassword(cipher)
	if err != nil {
		return err
	}
	cfg := &ssh.ClientConfig{User: p.User, Auth: []ssh.AuthMethod{ssh.Password(pass)}, HostKeyCallback: a.verifyKey, Timeout: 15 * time.Second}
	address := net.JoinHostPort(p.Host, strconv.Itoa(p.Port))
	client, err := ssh.Dial("tcp", address, cfg)
	if err != nil {
		return err
	}
	session, err := client.NewSession()
	if err != nil {
		client.Close()
		return err
	}
	input, err := session.StdinPipe()
	if err == nil {
		err = session.RequestPty("xterm-256color", rows, cols, ssh.TerminalModes{})
	}
	if err == nil {
		out := terminalOutput{a.ctx, tab}
		session.Stdout = out
		session.Stderr = out
		err = session.Shell()
	}
	if err != nil {
		client.Close()
		return err
	}
	a.sessions.Store(tab, &passwordSession{session, input, client})
	go func() {
		err := session.Wait()
		code := 0
		if err != nil {
			code = -1
			var exit *ssh.ExitError
			if errors.As(err, &exit) {
				code = exit.ExitStatus()
			}
		}
		a.CloseSession(tab)
		runtime.EventsEmit(a.ctx, "ended-"+tab, strconv.Itoa(code))
	}()
	return nil
}
