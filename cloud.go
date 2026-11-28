package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type CloudConfig struct {
	Provider, Endpoint, Region, User, AccessSecret, VaultPassword string
	Auto                                                          bool
	Configured                                                    bool
	Paused                                                        bool `json:",omitempty"`
}

func providerName(s string) bool { return s == "webdav" || s == "s3" || s == "remotevix" }
func cloudURL(c CloudConfig) (string, error) {
	if !providerName(c.Provider) {
		return "", errors.New("Выберите провайдера")
	}
	u, e := url.Parse(strings.TrimSpace(c.Endpoint))
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("Введите URL без логина и параметров")
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || ip != nil && ip.IsLoopback())) {
		return "", errors.New("Используйте HTTPS для подключения к облаку")
	}
	if c.Provider == "remotevix" {
		u = u.JoinPath("api/v1/vault")
	} else if u.Path == "" || strings.HasSuffix(u.Path, "/") {
		return "", errors.New("Укажите полный URL файла каталога")
	}
	return u.String(), nil
}
func (a *App) cloudSettings() (CloudConfig, string, string, error) {
	if a.initErr != nil {
		return CloudConfig{}, "", "", a.initErr
	}
	return readCloudSettings(a.db)
}
func readCloudSettings(db interface{ QueryRow(string, ...any) *sql.Row }) (CloudConfig, string, string, error) {
	var c CloudConfig
	var b []byte
	var tag, hash string

	e := db.QueryRow("SELECT settings,etag,localhash FROM cloud_state WHERE id=1").Scan(&b, &tag, &hash)
	if errors.Is(e, sql.ErrNoRows) {
		return c, "", "", nil
	}
	if e != nil {
		return c, "", "", e
	}
	plain, e := cryptBytes(b, false)
	if e != nil {
		return c, "", "", e
	}
	defer clear(plain)
	e = json.Unmarshal(plain, &c)
	return c, tag, hash, e
}
func (a *App) CloudSettings() (CloudConfig, error) {
	c, _, _, e := a.cloudSettings()
	c.Auto = c.Configured
	c.Paused = a.cloudPaused.Load()
	c.AccessSecret = ""
	c.VaultPassword = ""
	return c, e
}
func (a *App) SaveCloud(c CloudConfig) error {
	c.Paused = false
	a.cloudMu.Lock()
	defer a.cloudMu.Unlock()
	c.Endpoint = strings.TrimSpace(c.Endpoint)
	if _, e := cloudURL(c); e != nil {
		return e
	}
	old, tag, hash, e := a.cloudSettings()
	if e != nil {
		return e
	}
	same := old.Provider == c.Provider && old.Endpoint == c.Endpoint && old.User == c.User
	if same {
		if c.AccessSecret == "" {
			c.AccessSecret = old.AccessSecret
		}
		if c.VaultPassword == "" {
			c.VaultPassword = old.VaultPassword
		}
	} else {
		tag = ""
		hash = ""
	}
	if c.VaultPassword == "" || c.User == "" || c.AccessSecret == "" || c.Provider == "s3" && c.Region == "" {
		return errors.New("Заполните учётные данные, пароль шифрования и регион для S3")
	}
	if same && c.VaultPassword != old.VaultPassword {
		tag, hash = "", ""
	}
	c.Auto = true
	c.Configured = true
	b, e := json.Marshal(c)
	if e != nil {
		return e
	}
	defer clear(b)
	blob, e := cryptBytes(b, true)
	if e != nil {
		return e
	}
	_, e = a.db.Exec("INSERT OR REPLACE INTO cloud_state VALUES(1,?,?,?)", blob, tag, hash)
	return e
}
func (a *App) ResumeCloud() error {
	a.cloudMu.Lock()
	defer a.cloudMu.Unlock()
	settings, _, _, err := a.cloudSettings()
	if err != nil {
		return err
	}
	if !settings.Configured {
		return errors.New("Сначала сохраните параметры хранилища")
	}
	a.cloudPaused.Store(false)
	return nil
}

func requestVault(ctx context.Context, c CloudConfig, method string, body []byte, tag string) ([]byte, string, bool, error) {
	endpoint, e := cloudURL(c)
	if e != nil {
		return nil, "", false, e
	}
	req, e := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if e != nil {
		return nil, "", false, e
	}
	if method == "PUT" {
		req.Header.Set("Content-Type", "application/octet-stream")
		if tag == "" {
			req.Header.Set("If-None-Match", "*")
		} else {
			req.Header.Set("If-Match", tag)
		}
	} else if tag != "" {
		req.Header.Set("If-Match", tag)
	}
	if c.Provider == "s3" {
		hash := digest(body)
		req.Header.Set("X-Amz-Content-Sha256", hash)
		e = v4.NewSigner().SignHTTP(ctx, aws.Credentials{AccessKeyID: c.User, SecretAccessKey: c.AccessSecret}, req, hash, "s3", c.Region, time.Now().UTC(), func(o *v4.SignerOptions) { o.DisableURIPathEscaping = true })
		if e != nil {
			return nil, "", false, e
		}
	} else {
		req.SetBasicAuth(c.User, c.AccessSecret)
	}
	client := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(req)
	if e != nil {
		return nil, "", false, e
	}
	defer res.Body.Close()
	if method == "HEAD" && res.StatusCode == 404 {
		return nil, "", false, nil
	}
	if res.StatusCode == 412 || res.StatusCode == 409 {
		return nil, "", false, errors.New("Облачная версия изменилась. Обновите состояние и повторите операцию")
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, "", false, fmt.Errorf("Облако вернуло HTTP %d", res.StatusCode)
	}
	et := res.Header.Get("ETag")
	if method != "PUT" && (len(et) < 2 || et[0] != '"' || et[len(et)-1] != '"') {
		return nil, "", false, errors.New("Хранилище должно возвращать сильный ETag для контроля версий")
	}
	if method != "GET" {
		return nil, et, true, nil
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, vaultLimit+1))
	if len(b) > vaultLimit {
		return nil, "", false, errors.New("Каталог больше 32 МБ")
	}
	return b, et, true, e
}
func (a *App) SyncCloud(mode string) (string, error) {
	if a.cloudPaused.Load() {
		return "", errors.New("Синхронизация отключена в автономном режиме")
	}
	a.cloudMu.Lock()
	defer a.cloudMu.Unlock()
	c, baseTag, baseHash, e := a.cloudSettings()
	if e != nil {
		return "", e
	}
	if !c.Configured {
		return "", errors.New("Настройте подключение к облаку")
	}
	if mode != "auto" && mode != "push" && mode != "pull" {
		return "", errors.New("Неизвестная операция")
	}
	_, tag, exists, e := requestVault(a.ctx, c, "HEAD", nil, "")
	if e != nil {
		return "", e
	}
	tx, e := a.db.Begin()
	if e != nil {
		return "", e
	}
	local, empty, e := catalogBytes(tx)
	tx.Rollback()
	if e != nil {
		return "", e
	}
	defer clear(local)
	localHash := digest(local)
	if mode == "auto" {
		switch {
		case exists && tag == baseTag && localHash == baseHash:
			return "", nil
		case !exists && baseTag != "":
			return "", errors.New("Облачная копия удалена. Выберите дальнейшее действие вручную")
		case !exists && empty:
			return "Локальный и облачный каталоги пока пусты", nil
		case !exists:
			mode = "push"
		case tag == baseTag:
			mode = "push"
		case localHash == baseHash || baseHash == "" && empty:
			mode = "pull"
		default:
			mode = "compare"
		}
	}
	newHash := localHash
	newTag := tag
	var incoming []byte
	if mode == "push" {
		if exists && tag != baseTag {
			data, _, _, e := requestVault(a.ctx, c, "GET", nil, tag)
			if e != nil {
				return "", e
			}
			probe, e := openVault(data, c.VaultPassword)
			clear(probe)
			if e != nil {
				return "", e
			}
		}
		blob, e := sealVault(local, c.VaultPassword)
		if e != nil {
			return "", e
		}
		if len(blob) > vaultLimit {
			return "", errors.New("Каталог больше 32 МБ")
		}
		_, newTag, _, e = requestVault(a.ctx, c, "PUT", blob, tag)
		if e != nil {
			return "", e
		}
		if len(newTag) < 2 || newTag[0] != '"' {
			current, t, _, e := requestVault(a.ctx, c, "GET", nil, "")
			if e != nil {
				return "", e
			}
			if !bytes.Equal(current, blob) {
				return "", errors.New("Облачная версия изменилась после записи")
			}
			newTag = t
		}
	} else {
		if !exists {
			return "", errors.New("Облачной копии пока нет")
		}
		blob, t, _, e := requestVault(a.ctx, c, "GET", nil, tag)
		if e != nil {
			return "", e
		}
		newTag = t
		incoming, e = openVault(blob, c.VaultPassword)
		if e != nil {
			return "", e
		}
		defer clear(incoming)
		newHash = digest(incoming)
		if mode == "compare" {
			if newHash != localHash {
				return "", errors.New("Обнаружены две версии каталога. Выберите «Загрузить» или «Отправить»")
			}
			mode = "matched"
		}
	}
	tx, e = a.db.Begin()
	if e != nil {
		return "", e
	}
	defer tx.Rollback()
	latest, t, h, readErr := readCloudSettings(tx)
	if readErr != nil {
		return "", readErr
	}
	if latest != c || t != baseTag || h != baseHash {
		return "", errors.New("Настройки или версия синхронизации изменились. Повторите операцию")
	}
	if mode == "pull" {
		if e = sameCatalog(tx, local); e != nil {
			return "", e
		}
		if e = restoreCatalog(tx, incoming); e != nil {
			return "", e
		}
	}
	res, e := tx.Exec("UPDATE cloud_state SET etag=?,localhash=? WHERE id=1 AND etag=? AND localhash=?", newTag, newHash, baseTag, baseHash)
	if e != nil {
		return "", e
	}
	n, e := res.RowsAffected()
	if e != nil || n != 1 {
		return "", errors.New("Настройки синхронизации изменились, повторите операцию")
	}
	if e = tx.Commit(); e != nil {
		return "", e
	}
	if mode == "push" {
		return "Каталог отправлен в облако", nil
	}
	if mode == "matched" {
		return "", nil
	}
	return "Каталог загружен из облака", nil
}
