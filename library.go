package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	builtinAlbumKey = "builtin::garden-hours"
	libraryVersion  = 1
	coverThumbMaxPx = 160
)

// albumSummary represents one logical album shown in the Albums switcher.
type albumSummary struct {
	key          string
	title        string
	artist       string
	year         string
	builtin      bool
	remote       bool
	catalog      string // iTunes artist catalog name ("" for local / built-in)
	badge        string // optional shelf tag, e.g. "Live" or "精選"
	order        int
	collectionID int64
	trackCount   int
	firstIdx     int
	cover        *ui.Bitmap
}

type storedLibrary struct {
	Version     int           `json:"version"`
	ActiveAlbum string        `json:"activeAlbum,omitempty"`
	Folders     []string      `json:"folders,omitempty"`
	Tracks      []storedTrack `json:"tracks,omitempty"`
}

type storedTrack struct {
	Path        string `json:"path"`
	Title       string `json:"title"`
	Artist      string `json:"artist"`
	AlbumArtist string `json:"albumArtist,omitempty"`
	Album       string `json:"album"`
	Year        string `json:"year,omitempty"`
	TrackNo     int    `json:"trackNo,omitempty"`
	DiscNo      int    `json:"discNo,omitempty"`
	Quality     string `json:"quality"`
	DurationNs  int64  `json:"durationNs"`
	ModTimeUnix int64  `json:"modTimeUnix,omitempty"`
	Size        int64  `json:"size,omitempty"`
}

// coverCache deduplicates decoded GPU bitmaps across tracks sharing identical
// embedded artwork or the same folder cover file.
type coverCache struct {
	byHash map[string]*ui.Bitmap
	byDir  map[string]folderCoverEntry
}

type folderCoverEntry struct {
	loaded bool
	raw    []byte
	bmp    *ui.Bitmap
}

func newCoverCache() *coverCache {
	return &coverCache{
		byHash: map[string]*ui.Bitmap{},
		byDir:  map[string]folderCoverEntry{},
	}
}

func (c *coverCache) decode(raw []byte) *ui.Bitmap {
	if len(raw) == 0 {
		return nil
	}
	sum := sha256.Sum256(raw)
	key := hex.EncodeToString(sum[:12])
	if bmp, ok := c.byHash[key]; ok {
		return bmp
	}
	bmp, err := ui.DecodeBitmapScaled(raw, coverThumbMaxPx)
	if err != nil {
		return nil
	}
	c.byHash[key] = bmp
	return bmp
}

func (c *coverCache) folderCover(dir string) (*ui.Bitmap, []byte) {
	if e, ok := c.byDir[dir]; ok && e.loaded {
		return e.bmp, e.raw
	}
	raw, _ := findFolderCover(dir)
	var bmp *ui.Bitmap
	if len(raw) > 0 {
		bmp = c.decode(raw)
	}
	c.byDir[dir] = folderCoverEntry{loaded: true, raw: raw, bmp: bmp}
	return bmp, raw
}

func defaultLibraryPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "Swell", "library.json")
}

func makeAlbumKey(artist, album string, builtin bool) string {
	if builtin {
		return builtinAlbumKey
	}
	a := strings.ToLower(strings.TrimSpace(artist))
	b := strings.ToLower(strings.TrimSpace(album))
	if b == "" {
		b = "unknown album"
	}
	if a == "" {
		a = "unknown artist"
	}
	return "local::" + a + "::" + b
}

func (t storedTrack) toTrack() track {
	artist := t.Artist
	if artist == "" {
		artist = t.AlbumArtist
	}
	if artist == "" {
		artist = "Local library"
	}
	album := t.Album
	if album == "" {
		album = filepath.Base(filepath.Dir(t.Path))
	}
	albumArtist := t.AlbumArtist
	if albumArtist == "" {
		albumArtist = artist
	}
	return track{
		id:          "file:" + t.Path,
		title:       t.Title,
		artist:      artist,
		albumArtist: albumArtist,
		album:       album,
		albumKey:    makeAlbumKey(albumArtist, album, false),
		year:        t.Year,
		trackNo:     t.TrackNo,
		discNo:      t.DiscNo,
		quality:     t.Quality,
		duration:    time.Duration(t.DurationNs),
		path:        t.Path,
		modTimeUnix: t.ModTimeUnix,
		size:        t.Size,
	}
}

func toStoredTrack(t track) storedTrack {
	return storedTrack{
		Path:        t.path,
		Title:       t.title,
		Artist:      t.artist,
		AlbumArtist: t.albumArtist,
		Album:       t.album,
		Year:        t.year,
		TrackNo:     t.trackNo,
		DiscNo:      t.discNo,
		Quality:     t.quality,
		DurationNs:  int64(t.duration),
		ModTimeUnix: t.modTimeUnix,
		Size:        t.size,
	}
}

func loadStoredLibrary(path string) (storedLibrary, error) {
	if path == "" {
		return storedLibrary{Version: libraryVersion}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return storedLibrary{Version: libraryVersion}, nil
		}
		return storedLibrary{Version: libraryVersion}, err
	}
	var lib storedLibrary
	if err := json.Unmarshal(data, &lib); err != nil {
		return storedLibrary{Version: libraryVersion}, err
	}
	if lib.Version == 0 {
		lib.Version = libraryVersion
	}
	return lib, nil
}

func saveStoredLibrary(path string, lib storedLibrary) error {
	if path == "" {
		return nil
	}
	lib.Version = libraryVersion
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(lib, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// collectAudioFiles recursively expands directories and filters supported audio files,
// skipping hidden dotfiles and macOS AppleDouble (" ._ ") resource forks.
func collectAudioFiles(inputs []string) (files []string, dirs []string) {
	seenFile := map[string]bool{}
	seenDir := map[string]bool{}
	for _, raw := range inputs {
		if raw == "" {
			continue
		}
		abs, err := filepath.Abs(raw)
		if err != nil {
			abs = raw
		}
		info, err := os.Stat(abs)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			name := filepath.Base(abs)
			if !strings.HasPrefix(name, ".") && isAudioFile(abs) && !seenFile[abs] {
				seenFile[abs] = true
				files = append(files, abs)
			}
			continue
		}
		if !seenDir[abs] {
			seenDir[abs] = true
			dirs = append(dirs, abs)
		}
		_ = filepath.WalkDir(abs, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, ".") {
				if d.IsDir() && p != abs {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			if isAudioFile(p) && !seenFile[p] {
				seenFile[p] = true
				files = append(files, p)
			}
			return nil
		})
	}
	slices.Sort(files)
	return files, dirs
}

// sortTracksInPlace orders built-in tracks in curated order, local albums first,
// then remote iTunes albums chronologically, with tracks sorted by (discNo, trackNo, title).
func sortTracksInPlace(list []track) {
	groupRank := func(t track) int {
		if t.builtin {
			return 0
		}
		if !t.isRemote() {
			return 1
		}
		return 2
	}
	slices.SortStableFunc(list, func(a, b track) int {
		if ra, rb := groupRank(a), groupRank(b); ra != rb {
			return cmpInt(ra, rb)
		}
		if a.builtin && b.builtin {
			return cmpInt(a.preset, b.preset)
		}
		if c := strings.Compare(strings.ToLower(a.albumArtist), strings.ToLower(b.albumArtist)); c != 0 {
			return c
		}
		if a.year != b.year && a.year != "" && b.year != "" {
			if c := strings.Compare(a.year, b.year); c != 0 {
				return c
			}
		}
		if c := strings.Compare(strings.ToLower(a.album), strings.ToLower(b.album)); c != 0 {
			return c
		}
		ad, bd := max(a.discNo, 1), max(b.discNo, 1)
		if c := cmpInt(ad, bd); c != 0 {
			return c
		}
		at, bt := a.trackNo, b.trackNo
		if at == 0 {
			at = 9999
		}
		if bt == 0 {
			bt = 9999
		}
		if c := cmpInt(at, bt); c != 0 {
			return c
		}
		return strings.Compare(strings.ToLower(a.title), strings.ToLower(b.title))
	})
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// buildAlbumSummaries groups local, remote iTunes, and built-in albums in order:
// imported full-length local albums -> official iTunes albums (chronological) -> Garden Hours.
func buildAlbumSummaries(list []track, remotes []remoteAlbum) []albumSummary {
	byKey := map[string]int{}
	out := make([]albumSummary, 0, len(remotes)+4)

	// 1. Track-backed local and built-in albums (plus any loaded remote tracks).
	for i, tr := range list {
		k := tr.albumKey
		if idx, ok := byKey[k]; ok {
			out[idx].trackCount++
			if out[idx].cover == nil && tr.cover != nil {
				out[idx].cover = tr.cover
			}
			if out[idx].year == "" && tr.year != "" {
				out[idx].year = tr.year
			}
			continue
		}
		artist := tr.albumArtist
		if artist == "" {
			artist = tr.artist
		}
		byKey[k] = len(out)
		out = append(out, albumSummary{
			key:          k,
			title:        tr.album,
			artist:       artist,
			year:         tr.year,
			builtin:      tr.builtin,
			remote:       tr.isRemote(),
			collectionID: tr.collectionID,
			trackCount:   1,
			firstIdx:     i,
			cover:        tr.cover,
		})
	}

	// 2. Merge unloaded (or cover-updated) iTunes catalog albums so all studio albums
	// appear immediately in the switcher and load their tracks lazily on click.
	for _, ra := range remotes {
		if idx, ok := byKey[ra.key]; ok {
			if out[idx].cover == nil && ra.cover != nil {
				out[idx].cover = ra.cover
			}
			if out[idx].year == "" && ra.year != "" {
				out[idx].year = ra.year
			}
			out[idx].remote = true
			out[idx].collectionID = ra.collectionID
			out[idx].catalog = ra.catalog
			out[idx].badge = ra.badge
			out[idx].order = ra.order
			if ra.title != "" {
				out[idx].title = ra.title
			}
			continue
		}
		byKey[ra.key] = len(out)
		out = append(out, albumSummary{
			key:          ra.key,
			title:        ra.title,
			artist:       ra.artist,
			year:         ra.year,
			remote:       true,
			catalog:      ra.catalog,
			badge:        ra.badge,
			order:        ra.order,
			collectionID: ra.collectionID,
			trackCount:   ra.trackCount,
			firstIdx:     -1,
			cover:        ra.cover,
		})
	}

	rank := func(a albumSummary) int {
		if a.builtin {
			return 2
		}
		if a.remote {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(out, func(a, b albumSummary) int {
		if ra, rb := rank(a), rank(b); ra != rb {
			return cmpInt(ra, rb)
		}
		if a.remote && b.remote {
			// Keep each subscribed artist grouped, in catalog release order.
			if a.catalog != "" && b.catalog != "" && a.order != b.order {
				return cmpInt(a.order, b.order)
			}
			if a.year != b.year {
				return strings.Compare(a.year, b.year)
			}
		}
		return 0
	})
	return out
}

// albumCatalogs lists the iTunes artist catalogs present on the shelf with their
// album counts, in shelf order.
func albumCatalogs(albums []albumSummary) (names []string, counts map[string]int) {
	counts = map[string]int{}
	for _, al := range albums {
		if al.catalog == "" {
			continue
		}
		if counts[al.catalog] == 0 {
			names = append(names, al.catalog)
		}
		counts[al.catalog]++
	}
	return names, counts
}

// filterAlbums keeps albums from one catalog; an empty filter keeps everything.
func filterAlbums(albums []albumSummary, catalog string) []albumSummary {
	if catalog == "" {
		return albums
	}
	out := make([]albumSummary, 0, len(albums))
	for _, al := range albums {
		if al.catalog == catalog {
			out = append(out, al)
		}
	}
	return out
}

func mergeFolderList(existing, added []string) []string {
	out := append([]string(nil), existing...)
	for _, d := range added {
		if d == "" {
			continue
		}
		if !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return out
}
