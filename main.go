package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const baseURL = "https://api.youversion.com"

var errNoKey = errors.New("no app key")
var errNoAttribution = errors.New("this Bible version has no copyright notice to display")

var httpClient = &http.Client{Timeout: 10 * time.Second}

func main() {
	if code := runUI(); code > 0 {
		os.Exit(code)
	}
}

type verse struct {
	reference   string
	content     string
	attribution string
}

type votdResp struct {
	Day       int    `json:"day"`
	PassageID string `json:"passage_id"`
}

type passageResp struct {
	ID        string `json:"id"`
	Reference string `json:"reference"`
	Content   string `json:"content"`
}

type bibleResp struct {
	Abbreviation       string `json:"localized_abbreviation"`
	Copyright          string `json:"copyright"`
	PromotionalContent string `json:"promotional_content"`
}

func (b bibleResp) attribution() string {
	if c := strings.TrimSpace(b.Copyright); c != "" {
		return c
	}
	return strings.TrimSpace(b.PromotionalContent)
}

func keyPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(dir, "votd", "appkey")
}

func loadKey() string {
	b, err := os.ReadFile(keyPath())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func saveKey(s string) error {
	p := keyPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(strings.TrimSpace(s)), 0o600)
}

func envKey() string {
	return strings.TrimSpace(os.Getenv("YVP_APP_KEY"))
}

func appKey() string {
	if k := envKey(); k != "" {
		return k
	}
	return loadKey()
}

func get(url, key string, out any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-YVP-App-Key", key)
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s -> %d: %s", url, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.Unmarshal(body, out)
}

func fetchVerse() (verse, error) {
	key := appKey()
	if key == "" {
		return verse{}, errNoKey
	}
	bibleID := os.Getenv("YVP_BIBLE_ID")
	if bibleID == "" {
		bibleID = "3034"
	}

	day := time.Now().YearDay()

	var v votdResp
	if err := get(fmt.Sprintf("%s/v1/verse_of_the_days/%d", baseURL, day), key, &v); err != nil {
		return verse{}, err
	}

	passages, err := convertPassage(bibleID, v.PassageID)
	if err != nil {
		return verse{}, err
	}
	var references, contents []string
	for _, id := range passages {
		var p passageResp
		if err := get(fmt.Sprintf("%s/v1/bibles/%s/passages/%s", baseURL, bibleID, id), key, &p); err != nil {
			return verse{}, err
		}
		references = append(references, p.Reference)
		contents = append(contents, strings.TrimSpace(p.Content))
	}

	var b bibleResp
	if err := get(fmt.Sprintf("%s/v1/bibles/%s", baseURL, bibleID), key, &b); err != nil {
		return verse{}, err
	}
	attribution := b.attribution()
	if attribution == "" {
		return verse{}, errNoAttribution
	}

	return verse{
		reference:   strings.TrimSpace(strings.Join(references, "; ") + " " + b.Abbreviation),
		content:     strings.Join(contents, " "),
		attribution: attribution,
	}, nil
}
