package main

import (
	"RemoteVIX/internal/cloudserver"
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"golang.org/x/term"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	db := flag.String("db", "remotevix-cloud.db", "SQLite database")
	addr := flag.String("listen", "127.0.0.1:8787", "listen address")
	user := flag.String("add-user", "", "create an account")
	cert := flag.String("cert", "", "TLS certificate")
	key := flag.String("key", "", "TLS private key")
	flag.Parse()
	s, e := cloudserver.Open(*db)
	if e != nil {
		log.Fatal(e)
	}
	defer s.DB.Close()
	if *user != "" {
		var pass []byte
		if term.IsTerminal(int(os.Stdin.Fd())) {
			fmt.Fprint(os.Stderr, "Пароль аккаунта: ")
			pass, e = term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Fprintln(os.Stderr)
		} else {
			pass, e = bufio.NewReader(os.Stdin).ReadBytes('\n')
			if len(pass) > 0 {
				e = nil
			}
			pass = bytes.TrimRight(pass, "\r\n")
		}
		if e == nil {
			e = s.AddUser(*user, pass)
		}
		clear(pass)
		if e != nil {
			log.Fatal(e)
		}
		fmt.Println("Аккаунт создан")
		return
	}
	srv := http.Server{Addr: *addr, Handler: s, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 45 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32768}
	if (*cert == "") != (*key == "") {
		log.Fatal("Укажите оба параметра: -cert и -key")
	}
	if *cert == "" {
		host, _, err := net.SplitHostPort(*addr)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			log.Fatal("Для внешнего адреса укажите -cert и -key или используйте локальный HTTPS reverse proxy")
		}
	}
	stopped, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	done := make(chan error, 1)
	log.Printf("RemoteVIX Cloud слушает %s", *addr)
	go func() {
		if *cert != "" {
			done <- srv.ListenAndServeTLS(*cert, *key)
			return
		}
		done <- srv.ListenAndServe()
	}()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-stopped.Done():
		ctx, release := context.WithTimeout(context.Background(), 15*time.Second)
		defer release()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Остановка сервера: %v", err)
			srv.Close()
		}
	}
}
