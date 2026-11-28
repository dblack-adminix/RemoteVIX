package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const installerAsset = "RemoteVIX-Setup.exe"
const installerLimit = 100 << 20

type installerInfo struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
}

func (asset installerInfo) checksum() ([]byte, bool) {
	value, ok := strings.CutPrefix(asset.Digest, "sha256:")
	if !ok || len(value) != sha256.Size*2 || asset.Size <= 0 || asset.Size > installerLimit {
		return nil, false
	}
	digest, err := hex.DecodeString(value)
	return digest, err == nil
}

func (a *App) InstallUpdate(expectedVersion string) error {
	if !a.updateMu.TryLock() {
		return errors.New("Обновление уже загружается")
	}
	defer a.updateMu.Unlock()

	release, err := a.CheckForUpdates()
	if err != nil {
		return err
	}
	if !release.Available || release.Version != expectedVersion || !release.CanInstall {
		return errors.New("Доступная версия изменилась. Проверьте обновления ещё раз")
	}

	directory, err := os.MkdirTemp("", "RemoteVIX-update-")
	if err != nil {
		return err
	}
	installer := filepath.Join(directory, installerAsset)
	started := false
	defer func() {
		if !started {
			os.Remove(installer)
			os.Remove(directory)
		}
	}()
	client := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !downloadHost(req.URL) {
			return errors.New("GitHub перенаправил загрузку на неизвестный адрес")
		}
		return nil
	}}
	ctx, cancel := context.WithTimeout(a.ctx, 3*time.Minute)
	defer cancel()
	downloadURL := a.ProgramInfo().Website + "/releases/download/" + release.Version + "/" + installerAsset
	if err = downloadInstaller(ctx, client, downloadURL, installer, release.installer); err != nil {
		return err
	}

	cmd := exec.Command(installer)
	if err = cmd.Start(); err != nil {
		return err
	}
	started = true
	go func() { cmd.Wait(); os.Remove(installer); os.Remove(directory) }()
	runtime.Quit(a.ctx)
	return nil
}

func downloadHost(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	switch u.Hostname() {
	case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	default:
		return false
	}
}

func downloadInstaller(ctx context.Context, client *http.Client, endpoint, path string, asset installerInfo) error {
	digest, valid := asset.checksum()
	if !valid {
		return errors.New("Для установщика нет проверяемой контрольной суммы")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("Не удалось скачать установщик из GitHub")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New("Установщик GitHub недоступен")
	}
	if res.ContentLength >= 0 && res.ContentLength != asset.Size {
		return errors.New("Размер установщика отличается от указанного в релизе")
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(res.Body, asset.Size+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil || size != asset.Size || !bytes.Equal(hash.Sum(nil), digest) {
		os.Remove(path)
		return errors.New("Контрольная сумма или размер установщика не совпали")
	}
	return nil
}
