package ui

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type AudioAttribution struct {
	Sound      string `json:"sound"`
	File       string `json:"file"` // e.g. "click.mp3" — used by QML to build the preview source path
	AuthorName string `json:"authorName"`
	AuthorURL  string `json:"authorUrl"`
	SourceName string `json:"sourceName"`
	SourceURL  string `json:"sourceUrl"`
}

// soundOrder defines the display order and French labels for each audio asset.
var soundOrder = []struct {
	base string
	name string
}{
	{"click",            "Clic"},
	{"message_received", "Message reçu"},
	{"message_sent",     "Message envoyé"},
	{"call_end",         "Fin d'appel"},
	{"call_received",    "Appel entrant"},
}

var reLinkHref = regexp.MustCompile(`<a href="([^"]+)"[^>]*>([^<]+)</a>`)

func parseRef(content string) (authorName, authorURL, sourceName, sourceURL string) {
	matches := reLinkHref.FindAllStringSubmatch(content, -1)
	if len(matches) >= 1 {
		authorURL = matches[0][1]
		authorName = strings.TrimSpace(matches[0][2])
	}
	if len(matches) >= 2 {
		sourceURL = matches[1][1]
		sourceName = strings.TrimSpace(matches[1][2])
	}
	return
}

func loadAudioAttributions(assetsDir string) []AudioAttribution {
	dir := filepath.Join(assetsDir, "audio")
	var result []AudioAttribution
	for _, s := range soundOrder {
		content, err := os.ReadFile(filepath.Join(dir, s.base+".ref"))
		if err != nil {
			log.Printf("audio ref %s: %v", s.base, err)
			continue
		}
		authorName, authorURL, sourceName, sourceURL := parseRef(string(content))
		result = append(result, AudioAttribution{
			Sound:      s.name,
			File:       s.base + ".wav",
			AuthorName: authorName,
			AuthorURL:  authorURL,
			SourceName: sourceName,
			SourceURL:  sourceURL,
		})
	}
	return result
}

// audioAssetsDir locates the assets directory at runtime using the same
// resolution strategy as qmlMainFile.
func audioAssetsDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "assets"
	}
	dir := filepath.Dir(exe)
	candidates := []string{
		filepath.Join(dir, "assets"),
		filepath.Join(dir, "..", "assets"),
	}
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dataHome = filepath.Join(home, ".local", "share")
		}
	}
	if dataHome != "" {
		candidates = append(candidates, filepath.Join(dataHome, "p2p-chat", "assets"))
	}
	for _, p := range candidates {
		if abs, err := filepath.Abs(p); err == nil {
			if _, err := os.Stat(filepath.Join(abs, "audio")); err == nil {
				return abs
			}
		}
	}
	return "assets"
}

func buildAudioAttributionsJSON() string {
	attrs := loadAudioAttributions(audioAssetsDir())
	b, _ := json.Marshal(attrs)
	return string(b)
}
