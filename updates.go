package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"golang.org/x/mod/semver"
)

var version = "v0.2.0"
var releaseRepository = "dblack-adminix/RemoteVIX"
var stableVersion = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
var repositoryPath = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9_.-]+$`)

type ProgramInfo struct{ Version, Website string }
type UpdateInfo struct {
	Version, URL          string
	Available, CanInstall bool
	installer             installerInfo
}

func (a *App) ProgramInfo() ProgramInfo {
	return ProgramInfo{Version: version, Website: "https://github.com/" + releaseRepository}
}

func (a *App) CheckForUpdates() (UpdateInfo, error) {
	if !repositoryPath.MatchString(releaseRepository) {
		return UpdateInfo{}, errors.New("Адрес репозитория GitHub не настроен")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 8*time.Second)
	defer cancel()
	return checkRelease(ctx, http.DefaultClient, "https://api.github.com/repos/"+releaseRepository+"/releases/latest", a.ProgramInfo().Website, version)
}

func checkRelease(ctx context.Context, client *http.Client, endpoint, website, current string) (UpdateInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return UpdateInfo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "RemoteVIX/"+current)
	res, err := client.Do(req)
	if err != nil {
		return UpdateInfo{}, errors.New("Не удалось связаться с GitHub. Проверьте интернет и повторите попытку")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return UpdateInfo{}, errors.New("Публичный релиз ещё не опубликован или недоступен")
	case http.StatusForbidden, http.StatusTooManyRequests:
		return UpdateInfo{}, errors.New("GitHub временно ограничил проверку обновлений. Попробуйте позже")
	default:
		return UpdateInfo{}, fmt.Errorf("GitHub вернул HTTP %d", res.StatusCode)
	}
	var data struct {
		Tag        string `json:"tag_name"`
		Draft      bool
		Assets     []installerInfo `json:"assets"`
		Prerelease bool
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&data); err != nil || data.Draft || data.Prerelease || !stableVersion.MatchString(data.Tag) || !semver.IsValid(data.Tag) {
		return UpdateInfo{}, errors.New("GitHub вернул релиз с неподдерживаемой версией")
	}
	info := UpdateInfo{Version: data.Tag, URL: website + "/releases/tag/" + data.Tag, Available: semver.Compare(data.Tag, current) > 0}
	for _, asset := range data.Assets {
		if asset.Name == installerAsset {
			if _, ok := asset.checksum(); ok {
				info.installer = asset
				info.CanInstall = info.Available
			}
			break
		}
	}
	return info, nil
}
