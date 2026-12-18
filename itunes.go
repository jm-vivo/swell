package main

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	jayChouArtistID  = 300117743
	beyondArtistID   = 79668659
	itunesCountry    = "TW"
	itunesBaseURL    = "https://itunes.apple.com"
	itunesCacheTTL   = 24 * time.Hour
	itunesPreviewDur = 30 * time.Second
)

// featuredJayChouAlbums are preloaded in a single batch lookup at startup so the
// most iconic albums (范特西, 葉惠美, 七里香) play immediately on first click.
var featuredJayChouAlbums = []int64{535739206, 535824731, 536114662}

// curatedAlbum pins one canonical iTunes collection with a clean display title
// and its original release year (iTunes often dates remasters/reissues).
type curatedAlbum struct {
	id    int64
	title string
	year  string
	badge string // optional shelf tag, e.g. "Live" or "精選"
}

// artistCatalog describes one subscribed iTunes artist. Artists with a tidy
// discography use the heuristic studio-album filter; artists whose storefront is
// crowded with compilations, live sets and remasters use a curated allowlist.
type artistCatalog struct {
	artistID int64
	name     string
	featured []int64
	curated  []curatedAlbum
}

// beyondStudioAlbums lists Beyond's canonical studio albums (Cantonese, Mandarin
// and the 1997–1999 three-piece era) in release order. Each ID was verified to
// return full previewable track lists from the iTunes TW storefront.
var beyondStudioAlbums = []curatedAlbum{
	{1443334744, "亞拉伯跳舞女郎", "1986", ""},
	{1443322227, "現代舞台", "1987", ""},
	{1443305875, "秘密警察", "1988", ""},
	{1443301229, "Beyond IV", "1989", ""},
	{1443360043, "真的見証", "1989", ""},
	{1443905184, "命運派對", "1990", ""},
	{1685855067, "大地", "1990", ""},
	{1495765406, "猶豫", "1991", ""},
	{1515211588, "光輝歲月", "1991", ""},
	{1705353849, "繼續革命", "1992", ""},
	{1702996600, "信念", "1992", ""},
	{1722083311, "樂與怒", "1993", ""},
	{1722093835, "海闊天空", "1993", ""},
	{1705358425, "二樓後座", "1994", ""},
	{1722095926, "Paradise", "1994", ""},
	{1068728455, "Sound", "1995", ""},
	{554049392, "愛與生活", "1995", ""},
	{1070689266, "請將手放開", "1997", ""},
	{164785800, "驚喜", "1997", ""},
	{1855462168, "這裡那裡", "1998", ""},
	{821468934, "不見不散", "1998", ""},
	{824134510, "Good Time", "1999", ""},
}

// beyondLiveAndCompAlbums lists classic Beyond concert recordings and
// compilations verified to return artwork and full previewable track lists on
// the iTunes TW storefront (skipping empty 2015 re-IDs).
var beyondLiveAndCompAlbums = []curatedAlbum{
	{1839411337, "台北演唱會", "1986", "Live"},
	{1839389229, "超越亞拉伯演唱會", "1987", "Live"},
	{1894982760, "Beyond Live '88", "1988", "Live"},
	{1839389165, "北京演唱會", "1988", "Live"},
	{1839408780, "真的見証演唱會", "1989", "Live"},
	{1443302817, "Beyond Live '91", "1991", "Live"},
	{1069347685, "Beyond 的精彩 Live & Basic", "1996", "Live"},
	{1072312206, "Good Time Live Concert", "2001", "Live"},
	{1792344993, "超越 Beyond Live '03", "2003", "Live"},
	{827666966, "一世 Beyond (精選)", "2000", "精選"},
	{1073823249, "滾石香港黃金十年 · Beyond 精選", "2002", "精選"},
	{1464503952, "Beyond 25th Anniversary", "2008", "精選"},
}

var beyondAlbums = slices.Concat(beyondStudioAlbums, beyondLiveAndCompAlbums)

// artistCatalogs are fetched at startup in this order; the order also groups the
// Albums shelf (each artist's albums stay together, chronologically).
var artistCatalogs = []artistCatalog{
	{artistID: jayChouArtistID, name: "周杰倫", featured: featuredJayChouAlbums},
	// Featured: 樂與怒 (海闊天空), 命運派對 (光輝歲月), 真的見証.
	{artistID: beyondArtistID, name: "Beyond", featured: []int64{1722083311, 1443905184, 1443360043}, curated: beyondAlbums},
}

var curatedAlbumIndex = func() map[int64]curatedAlbum {
	m := map[int64]curatedAlbum{}
	for _, cat := range artistCatalogs {
		for _, c := range cat.curated {
			m[c.id] = c
		}
	}
	return m
}()

func catalogArtistName(artistID int64) string {
	for _, cat := range artistCatalogs {
		if cat.artistID == artistID {
			return cat.name
		}
	}
	return "Unknown Artist"
}

// remoteAlbum holds metadata for an iTunes studio album whose tracks may be
// loaded eagerly (featured) or lazily on click.
type remoteAlbum struct {
	collectionID int64
	key          string
	title        string
	artist       string
	catalog      string // subscribed artist catalog name (Albums shelf filter)
	badge        string // optional shelf tag, e.g. "Live" or "精選"
	order        int    // stable shelf order: catalog index, then release order
	year         string
	trackCount   int
	artworkURL   string
	loaded       bool
	loading      bool
	cover        *ui.Bitmap
	coverRaw     []byte
}

type itunesResponse struct {
	ResultCount int            `json:"resultCount"`
	Results     []itunesRecord `json:"results"`
}

type itunesRecord struct {
	WrapperType    string `json:"wrapperType"`
	Kind           string `json:"kind"`
	ArtistID       int64  `json:"artistId"`
	CollectionID   int64  `json:"collectionId"`
	TrackID        int64  `json:"trackId"`
	ArtistName     string `json:"artistName"`
	CollectionName string `json:"collectionName"`
	TrackName      string `json:"trackName"`
	ArtworkURL100  string `json:"artworkUrl100"`
	PreviewURL     string `json:"previewUrl"`
	ReleaseDate    string `json:"releaseDate"`
	TrackCount     int    `json:"trackCount"`
	TrackNumber    int    `json:"trackNumber"`
	DiscNumber     int    `json:"discNumber"`
	TrackTimeMs    int64  `json:"trackTimeMillis"`
}

type itunesClient struct {
	baseURL  string
	cacheDir string
	http     *http.Client
}

func defaultITunesCacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "Swell", "itunes")
}

func newITunesClient(baseURL, cacheDir string) *itunesClient {
	if baseURL == "" {
		baseURL = itunesBaseURL
	}
	return &itunesClient{
		baseURL:  strings.TrimRight(baseURL, "/"),
		cacheDir: cacheDir,
		http:     &http.Client{Timeout: 15 * time.Second},
	}
}

func makeRemoteAlbumKey(collectionID int64) string {
	return fmt.Sprintf("itunes::%d", collectionID)
}

func upgradeArtworkURL(u string) string {
	if u == "" {
		return ""
	}
	return strings.Replace(u, "100x100bb.jpg", "300x300bb.jpg", 1)
}

func isStudioAlbumRecord(r itunesRecord) bool {
	if r.WrapperType != "collection" || r.CollectionID == 0 {
		return false
	}
	if r.TrackCount < 9 || r.TrackCount > 16 {
		return false
	}
	name := r.CollectionName
	for _, skip := range []string{"演唱會", "演唱会", "Live", "LIVE", "原聲帶", "原声带", "Remix", "Single", "EP"} {
		if strings.Contains(name, skip) {
			return false
		}
	}
	return true
}

func (c *itunesClient) fetchJSONCached(ctx context.Context, cacheRel, url string, ttl time.Duration, out any) error {
	var cachePath string
	if c.cacheDir != "" && cacheRel != "" {
		cachePath = filepath.Join(c.cacheDir, cacheRel)
		if info, err := os.Stat(cachePath); err == nil && time.Since(info.ModTime()) < ttl {
			if data, err := os.ReadFile(cachePath); err == nil {
				if json.Unmarshal(data, out) == nil {
					return nil
				}
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Swell/0.1 (MyGo)")
	resp, err := c.http.Do(req)
	if err != nil {
		// Fall back to stale cache if offline.
		if cachePath != "" {
			if data, rerr := os.ReadFile(cachePath); rerr == nil && json.Unmarshal(data, out) == nil {
				return nil
			}
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("iTunes API HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return err
	}
	if cachePath != "" {
		_ = os.MkdirAll(filepath.Dir(cachePath), 0o755)
		tmp := cachePath + ".tmp"
		if os.WriteFile(tmp, body, 0o600) == nil {
			_ = os.Rename(tmp, cachePath)
		}
	}
	return nil
}

// fetchArtistStudioAlbums retrieves an artist's studio albums ordered chronologically.
func (c *itunesClient) fetchArtistStudioAlbums(ctx context.Context, artistID int64) ([]remoteAlbum, error) {
	url := fmt.Sprintf("%s/lookup?id=%d&entity=album&country=%s&limit=100", c.baseURL, artistID, itunesCountry)
	var resp itunesResponse
	if err := c.fetchJSONCached(ctx, fmt.Sprintf("albums_%d.json", artistID), url, itunesCacheTTL, &resp); err != nil {
		return nil, err
	}
	albums := make([]remoteAlbum, 0, 20)
	seen := map[int64]bool{}
	for _, r := range resp.Results {
		if !isStudioAlbumRecord(r) || seen[r.CollectionID] {
			continue
		}
		seen[r.CollectionID] = true
		artist := cleanTagString(r.ArtistName)
		if artist == "" {
			artist = catalogArtistName(artistID)
		}
		albums = append(albums, remoteAlbum{
			collectionID: r.CollectionID,
			key:          makeRemoteAlbumKey(r.CollectionID),
			title:        cleanTagString(r.CollectionName),
			artist:       artist,
			year:         cleanYear(r.ReleaseDate),
			trackCount:   r.TrackCount,
			artworkURL:   upgradeArtworkURL(r.ArtworkURL100),
		})
	}
	slices.SortStableFunc(albums, func(a, b remoteAlbum) int {
		if a.year != b.year {
			return strings.Compare(a.year, b.year)
		}
		return strings.Compare(a.title, b.title)
	})
	return albums, nil
}

// fetchCatalogAlbums returns one subscribed artist's album shelf, tagged with the
// catalog name and a stable order. Curated catalogs are resolved with a single
// batched collection lookup (no track payload) and keep their curated order,
// titles and original release years.
func (c *itunesClient) fetchCatalogAlbums(ctx context.Context, cat artistCatalog, catIdx int) ([]remoteAlbum, error) {
	var albums []remoteAlbum
	if len(cat.curated) == 0 {
		var err error
		if albums, err = c.fetchArtistStudioAlbums(ctx, cat.artistID); err != nil {
			return nil, err
		}
	} else {
		parts := make([]string, len(cat.curated))
		for i, ca := range cat.curated {
			parts[i] = strconv.FormatInt(ca.id, 10)
		}
		idList := strings.Join(parts, ",")
		h := fnv.New32a()
		_, _ = h.Write([]byte(idList))
		url := fmt.Sprintf("%s/lookup?id=%s&country=%s", c.baseURL, idList, itunesCountry)
		var resp itunesResponse
		if err := c.fetchJSONCached(ctx, fmt.Sprintf("collections_%d_%08x.json", cat.artistID, h.Sum32()), url, itunesCacheTTL, &resp); err != nil {
			return nil, err
		}
		byID := make(map[int64]itunesRecord, len(resp.Results))
		for _, r := range resp.Results {
			if r.WrapperType == "collection" && r.CollectionID != 0 {
				byID[r.CollectionID] = r
			}
		}
		for _, ca := range cat.curated {
			r, ok := byID[ca.id]
			if !ok {
				continue // delisted from the storefront
			}
			artist := cleanTagString(r.ArtistName)
			if artist == "" {
				artist = cat.name
			}
			albums = append(albums, remoteAlbum{
				collectionID: ca.id,
				key:          makeRemoteAlbumKey(ca.id),
				title:        ca.title,
				artist:       artist,
				year:         ca.year,
				badge:        ca.badge,
				trackCount:   r.TrackCount,
				artworkURL:   upgradeArtworkURL(r.ArtworkURL100),
			})
		}
	}
	for i := range albums {
		albums[i].catalog = cat.name
		albums[i].order = catIdx*1000 + i
	}
	return albums, nil
}

// fetchAlbumsTracks retrieves all previewable tracks for one or more collection IDs
// in a single iTunes lookup call.
func (c *itunesClient) fetchAlbumsTracks(ctx context.Context, collectionIDs []int64) (map[int64][]track, error) {
	if len(collectionIDs) == 0 {
		return nil, nil
	}
	parts := make([]string, len(collectionIDs))
	for i, id := range collectionIDs {
		parts[i] = strconv.FormatInt(id, 10)
	}
	idList := strings.Join(parts, ",")
	url := fmt.Sprintf("%s/lookup?id=%s&entity=song&country=%s", c.baseURL, idList, itunesCountry)
	cacheRel := fmt.Sprintf("tracks_%s.json", strings.Join(parts, "_"))
	var resp itunesResponse
	if err := c.fetchJSONCached(ctx, cacheRel, url, itunesCacheTTL, &resp); err != nil {
		return nil, err
	}

	out := make(map[int64][]track, len(collectionIDs))
	for _, r := range resp.Results {
		if r.WrapperType != "track" || r.Kind != "song" || r.PreviewURL == "" || r.CollectionID == 0 {
			continue
		}
		artist := cleanTagString(r.ArtistName)
		if artist == "" {
			artist = catalogArtistName(r.ArtistID)
		}
		album := cleanTagString(r.CollectionName)
		year := cleanYear(r.ReleaseDate)
		if ca, ok := curatedAlbumIndex[r.CollectionID]; ok {
			album, year = ca.title, ca.year
		}
		tr := track{
			id:           fmt.Sprintf("itunes:%d", r.TrackID),
			remoteID:     r.TrackID,
			collectionID: r.CollectionID,
			title:        cleanTagString(r.TrackName),
			artist:       artist,
			albumArtist:  artist,
			album:        album,
			albumKey:     makeRemoteAlbumKey(r.CollectionID),
			year:         year,
			trackNo:      r.TrackNumber,
			discNo:       max(r.DiscNumber, 1),
			quality:      "Apple Music · 30s preview · AAC 44.1 kHz",
			duration:     itunesPreviewDur,
			previewURL:   r.PreviewURL,
			artworkURL:   upgradeArtworkURL(r.ArtworkURL100),
		}
		out[r.CollectionID] = append(out[r.CollectionID], tr)
	}
	for cid := range out {
		sortTracksInPlace(out[cid])
	}
	return out, nil
}

// fetchCover downloads (or reads from disk cache) an album artwork image.
func (c *itunesClient) fetchCover(ctx context.Context, collectionID int64, url string) (*ui.Bitmap, []byte, error) {
	if url == "" {
		return nil, nil, nil
	}
	var cachePath string
	if c.cacheDir != "" && collectionID != 0 {
		cachePath = filepath.Join(c.cacheDir, "covers", fmt.Sprintf("%d.jpg", collectionID))
		if data, err := os.ReadFile(cachePath); err == nil && isImageBytes(data) {
			bmp, decErr := ui.DecodeBitmapScaled(data, coverThumbMaxPx)
			if decErr == nil {
				return bmp, data, nil
			}
		}
	}
	// The artwork CDN occasionally drops a transfer mid-stream; retry once.
	var data []byte
	var err error
	for attempt := range 2 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-time.After(400 * time.Millisecond):
			}
		}
		if data, err = c.download(ctx, url, 4<<20); err == nil && !isImageBytes(data) {
			err = fmt.Errorf("artwork is not a valid image")
		}
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, nil, err
	}
	if cachePath != "" {
		_ = os.MkdirAll(filepath.Dir(cachePath), 0o755)
		tmp := cachePath + ".tmp"
		if os.WriteFile(tmp, data, 0o600) == nil {
			_ = os.Rename(tmp, cachePath)
		}
	}
	bmp, err := ui.DecodeBitmapScaled(data, coverThumbMaxPx)
	if err != nil {
		return nil, nil, err
	}
	return bmp, data, nil
}

func (c *itunesClient) download(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

// fetchPreviewAudio downloads (or reads from disk cache) an official 30s AAC preview (.m4a)
// and returns the local cached file path ready for streaming through mygo/audio.
func (c *itunesClient) fetchPreviewAudio(ctx context.Context, trackID int64, previewURL string) (string, error) {
	if previewURL == "" {
		return "", fmt.Errorf("missing preview URL")
	}
	dir := c.cacheDir
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "swell-itunes")
	}
	cachePath := filepath.Join(dir, "previews", fmt.Sprintf("%d.m4a", trackID))
	if info, err := os.Stat(cachePath); err == nil && info.Size() > 1024 {
		return cachePath, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, previewURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("preview HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	if len(data) < 1024 {
		return "", fmt.Errorf("preview audio too short")
	}
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		return "", err
	}
	tmp := cachePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, cachePath); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return cachePath, nil
}
