package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const maxTagBytes = 16 << 20 // cap single tag block / artwork read at 16 MiB

type audioTags struct {
	title         string
	artist        string
	albumArtist   string
	album         string
	year          string
	trackNo       int
	discNo        int
	bitDepth      int
	replayGainDB  float64
	hasReplayGain bool
	cover         []byte
}

// readAudioTags parses embedded metadata (and optionally front cover art) from
// MP3/ID3v2, ID3v1, FLAC, MP4/M4A, WAV, and Ogg Vorbis files without external deps.
func readAudioTags(path string, wantCover bool) audioTags {
	f, err := os.Open(path)
	if err != nil {
		return audioTags{}
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.Size() < 12 {
		return audioTags{}
	}

	var head [12]byte
	if _, err := io.ReadFull(f, head[:]); err != nil {
		return audioTags{}
	}

	var out audioTags
	ext := strings.ToLower(filepath.Ext(path))

	// ID3v2 header can lead MP3, AAC, or some FLAC/AIFF files.
	if string(head[0:3]) == "ID3" {
		out = parseID3v2(f, wantCover)
	}

	switch {
	case string(head[0:4]) == "fLaC" || ext == ".flac":
		fl := parseFLAC(f, wantCover && len(out.cover) == 0)
		out.mergeMissing(fl)
	case string(head[4:8]) == "ftyp" || ext == ".m4a" || ext == ".mp4":
		mp := parseMP4(f, info.Size(), wantCover && len(out.cover) == 0)
		out.mergeMissing(mp)
	case string(head[0:4]) == "RIFF" && string(head[8:12]) == "WAVE":
		wv := parseWAV(f, info.Size(), wantCover && len(out.cover) == 0)
		out.mergeMissing(wv)
	case string(head[0:4]) == "OggS" || ext == ".ogg" || ext == ".oga":
		og := parseOggVorbis(f)
		out.mergeMissing(og)
	}

	// Fallback to trailing ID3v1 when MP3 lacks an ID3v2 header.
	if (ext == ".mp3" || string(head[0:3]) == "ID3") && out.title == "" && info.Size() >= 128 {
		out.mergeMissing(parseID3v1(f, info.Size()))
	}

	out.title = cleanTagString(out.title)
	out.artist = cleanTagString(out.artist)
	out.albumArtist = cleanTagString(out.albumArtist)
	out.album = cleanTagString(out.album)
	out.year = cleanYear(out.year)
	if len(out.cover) > 0 && !isImageBytes(out.cover) {
		out.cover = nil
	}
	return out
}

func (t *audioTags) mergeMissing(other audioTags) {
	if t.title == "" {
		t.title = other.title
	}
	if t.artist == "" {
		t.artist = other.artist
	}
	if t.albumArtist == "" {
		t.albumArtist = other.albumArtist
	}
	if t.album == "" {
		t.album = other.album
	}
	if t.year == "" {
		t.year = other.year
	}
	if t.trackNo == 0 {
		t.trackNo = other.trackNo
	}
	if t.discNo == 0 {
		t.discNo = other.discNo
	}
	if t.bitDepth == 0 {
		t.bitDepth = other.bitDepth
	}
	if !t.hasReplayGain && other.hasReplayGain {
		t.replayGainDB = other.replayGainDB
		t.hasReplayGain = true
	}
	if len(t.cover) == 0 && len(other.cover) > 0 {
		t.cover = other.cover
	}
}

func readSynchsafe(b []byte) int {
	return int(b[0]&0x7f)<<21 | int(b[1]&0x7f)<<14 | int(b[2]&0x7f)<<7 | int(b[3]&0x7f)
}

func unsyncBytes(src []byte) []byte {
	out := make([]byte, 0, len(src))
	for i := 0; i < len(src); i++ {
		out = append(out, src[i])
		if src[i] == 0xff && i+1 < len(src) && src[i+1] == 0x00 {
			i++
		}
	}
	return out
}

func parseID3v2(rs io.ReadSeeker, wantCover bool) audioTags {
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return audioTags{}
	}
	return parseID3v2At(rs, wantCover)
}

func parseID3v2At(r io.Reader, wantCover bool) audioTags {
	var hdr [10]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil || string(hdr[0:3]) != "ID3" {
		return audioTags{}
	}
	ver := hdr[3]
	if ver < 2 || ver > 4 {
		return audioTags{}
	}
	flags := hdr[5]
	tagSize := readSynchsafe(hdr[6:10])
	if tagSize <= 0 || tagSize > maxTagBytes {
		return audioTags{}
	}
	data := make([]byte, tagSize)
	if _, err := io.ReadFull(r, data); err != nil {
		return audioTags{}
	}
	if ver < 4 && (flags&0x80) != 0 {
		data = unsyncBytes(data)
	}
	pos := 0
	if ver >= 3 && (flags&0x40) != 0 && len(data) >= 4 {
		extSize := int(binary.BigEndian.Uint32(data[0:4]))
		if ver == 4 {
			extSize = readSynchsafe(data[0:4])
		} else {
			extSize += 4
		}
		if extSize > 0 && extSize < len(data) {
			pos = extSize
		}
	}

	var out audioTags
	bestPicRank := -1
	for pos < len(data) {
		if data[pos] == 0 {
			break
		}
		var id string
		var fsize int
		var fflags uint16
		if ver == 2 {
			if pos+6 > len(data) {
				break
			}
			id = string(data[pos : pos+3])
			fsize = int(data[pos+3])<<16 | int(data[pos+4])<<8 | int(data[pos+5])
			pos += 6
		} else {
			if pos+10 > len(data) {
				break
			}
			id = string(data[pos : pos+4])
			if ver == 4 {
				fsize = readSynchsafe(data[pos+4 : pos+8])
				if fsize > len(data)-(pos+10) {
					alt := int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
					if alt >= 0 && alt <= len(data)-(pos+10) {
						fsize = alt
					}
				}
			} else {
				fsize = int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
			}
			fflags = binary.BigEndian.Uint16(data[pos+8 : pos+10])
			pos += 10
		}
		if fsize <= 0 || pos+fsize > len(data) {
			break
		}
		payload := data[pos : pos+fsize]
		pos += fsize

		if ver == 4 {
			if (fflags & 0x0002) != 0 {
				payload = unsyncBytes(payload)
			}
			if (fflags&0x0001) != 0 && len(payload) >= 4 {
				payload = payload[4:] // data length indicator
			}
		}

		switch id {
		case "TIT2", "TT2":
			out.title = decodeID3Text(payload)
		case "TPE1", "TP1":
			out.artist = decodeID3Text(payload)
		case "TPE2", "TP2":
			out.albumArtist = decodeID3Text(payload)
		case "TALB", "TAL":
			out.album = decodeID3Text(payload)
		case "TDRC", "TYER", "TYE":
			if out.year == "" {
				out.year = decodeID3Text(payload)
			}
		case "TRCK", "TRK":
			out.trackNo = parseSlashInt(decodeID3Text(payload))
		case "TPOS", "TPA":
			out.discNo = parseSlashInt(decodeID3Text(payload))
		case "TXXX":
			if k, v, ok := decodeID3TXXX(payload); ok {
				if db, ok := parseReplayGain(k, v); ok {
					out.replayGainDB = db
					out.hasReplayGain = true
				}
			}
		case "APIC", "PIC":
			if !wantCover {
				continue
			}
			pic, rank := parseID3Picture(payload, id == "PIC")
			if len(pic) > 0 && rank > bestPicRank {
				out.cover = append([]byte(nil), pic...)
				bestPicRank = rank
			}
		}
	}
	return out
}

func parseID3Picture(payload []byte, isV22 bool) ([]byte, int) {
	if len(payload) < 6 {
		return nil, -1
	}
	enc := payload[0]
	i := 1
	if isV22 {
		i += 3 // "JPG" / "PNG"
	} else {
		nul := bytes.IndexByte(payload[i:], 0)
		if nul < 0 {
			return nil, -1
		}
		i += nul + 1
	}
	if i >= len(payload) {
		return nil, -1
	}
	picType := payload[i]
	i++
	// Skip NUL-terminated description according to encoding width.
	if enc == 1 || enc == 2 {
		found := false
		for i+1 < len(payload) {
			if payload[i] == 0 && payload[i+1] == 0 {
				i += 2
				found = true
				break
			}
			i += 2
		}
		if !found {
			return nil, -1
		}
	} else {
		nul := bytes.IndexByte(payload[i:], 0)
		if nul < 0 {
			return nil, -1
		}
		i += nul + 1
	}
	if i >= len(payload) {
		return nil, -1
	}
	img := payload[i:]
	if !isImageBytes(img) {
		return nil, -1
	}
	rank := 1
	if picType == 3 { // Cover (front)
		rank = 10
	} else if picType == 0 {
		rank = 5
	}
	return img, rank
}

func decodeID3Text(payload []byte) string {
	if len(payload) < 2 {
		return ""
	}
	enc := payload[0]
	raw := payload[1:]
	switch enc {
	case 0:
		raw = bytes.TrimRight(raw, "\x00")
		return decodeLegacyString(raw)
	case 1:
		return decodeUTF16(raw, true)
	case 2:
		return decodeUTF16(raw, false)
	case 3:
		raw = bytes.TrimRight(raw, "\x00")
		return string(raw)
	default:
		return decodeLegacyString(bytes.TrimRight(raw, "\x00"))
	}
}

func decodeUTF16(raw []byte, hasBOM bool) string {
	le := false
	if hasBOM && len(raw) >= 2 {
		switch {
		case raw[0] == 0xff && raw[1] == 0xfe:
			le = true
			raw = raw[2:]
		case raw[0] == 0xfe && raw[1] == 0xff:
			raw = raw[2:]
		}
	}
	u16 := make([]uint16, 0, len(raw)/2)
	for i := 0; i+1 < len(raw); i += 2 {
		var v uint16
		if le {
			v = binary.LittleEndian.Uint16(raw[i : i+2])
		} else {
			v = binary.BigEndian.Uint16(raw[i : i+2])
		}
		if v == 0 {
			break
		}
		u16 = append(u16, v)
	}
	return string(utf16.Decode(u16))
}

// decodeLegacyString prefers valid UTF-8, then GB18030 (very common in Chinese MP3 libraries),
// and finally ISO-8859-1.
func decodeLegacyString(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	if utf8.Valid(raw) {
		return string(raw)
	}
	if decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(raw); err == nil && utf8.Valid(decoded) {
		return string(decoded)
	}
	runes := make([]rune, len(raw))
	for i, b := range raw {
		runes[i] = rune(b)
	}
	return string(runes)
}

func parseID3v1(rs io.ReadSeeker, size int64) audioTags {
	if _, err := rs.Seek(size-128, io.SeekStart); err != nil {
		return audioTags{}
	}
	var buf [128]byte
	if _, err := io.ReadFull(rs, buf[:]); err != nil || string(buf[0:3]) != "TAG" {
		return audioTags{}
	}
	trim := func(b []byte) string { return strings.TrimSpace(decodeLegacyString(bytes.TrimRight(b, "\x00 "))) }
	var out audioTags
	out.title = trim(buf[3:33])
	out.artist = trim(buf[33:63])
	out.album = trim(buf[63:93])
	out.year = trim(buf[93:97])
	if buf[125] == 0 && buf[126] != 0 {
		out.trackNo = int(buf[126])
	}
	return out
}

func parseFLAC(rs io.ReadSeeker, wantCover bool) audioTags {
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return audioTags{}
	}
	// Skip optional leading ID3v2 header.
	var probe [10]byte
	if _, err := io.ReadFull(rs, probe[:]); err != nil {
		return audioTags{}
	}
	if string(probe[0:3]) == "ID3" {
		skip := int64(10 + readSynchsafe(probe[6:10]))
		if _, err := rs.Seek(skip, io.SeekStart); err != nil {
			return audioTags{}
		}
		var sig [4]byte
		if _, err := io.ReadFull(rs, sig[:]); err != nil || string(sig[:]) != "fLaC" {
			return audioTags{}
		}
	} else if string(probe[0:4]) == "fLaC" {
		if _, err := rs.Seek(4, io.SeekStart); err != nil {
			return audioTags{}
		}
	} else {
		return audioTags{}
	}

	var out audioTags
	bestPicRank := -1
	for range 64 {
		var bh [4]byte
		if _, err := io.ReadFull(rs, bh[:]); err != nil {
			break
		}
		last := (bh[0] & 0x80) != 0
		btype := bh[0] & 0x7f
		blen := int64(bh[1])<<16 | int64(bh[2])<<8 | int64(bh[3])
		if blen < 0 || blen > maxTagBytes {
			break
		}
		switch btype {
		case 0: // STREAMINFO
			if blen >= 18 {
				var si [18]byte
				if _, err := io.ReadFull(rs, si[:]); err != nil {
					return out
				}
				// Bits 12..16 of the 8-byte packed field starting at si[10]: bps - 1.
				bps := int(((uint16(si[12])&0x01)<<4)|uint16(si[13]>>4)) + 1
				if bps >= 8 && bps <= 32 {
					out.bitDepth = bps
				}
				if _, err := rs.Seek(blen-18, io.SeekCurrent); err != nil {
					return out
				}
			} else {
				_, _ = rs.Seek(blen, io.SeekCurrent)
			}
		case 4: // VORBIS_COMMENT
			buf := make([]byte, blen)
			if _, err := io.ReadFull(rs, buf); err != nil {
				return out
			}
			applyVorbisComments(buf, &out)
		case 6: // PICTURE
			if !wantCover {
				if _, err := rs.Seek(blen, io.SeekCurrent); err != nil {
					return out
				}
				break
			}
			buf := make([]byte, blen)
			if _, err := io.ReadFull(rs, buf); err != nil {
				return out
			}
			pic, rank := parseFLACPicture(buf)
			if len(pic) > 0 && rank > bestPicRank {
				out.cover = pic
				bestPicRank = rank
			}
		default:
			if _, err := rs.Seek(blen, io.SeekCurrent); err != nil {
				return out
			}
		}
		if last {
			break
		}
	}
	return out
}

func applyVorbisComments(buf []byte, out *audioTags) {
	if len(buf) < 8 {
		return
	}
	vlen := int(binary.LittleEndian.Uint32(buf[0:4]))
	pos := 4 + vlen
	if vlen < 0 || pos+4 > len(buf) {
		return
	}
	count := int(binary.LittleEndian.Uint32(buf[pos : pos+4]))
	pos += 4
	for i := 0; i < count && pos+4 <= len(buf); i++ {
		clen := int(binary.LittleEndian.Uint32(buf[pos : pos+4]))
		pos += 4
		if clen < 0 || pos+clen > len(buf) {
			break
		}
		entry := string(buf[pos : pos+clen])
		pos += clen
		k, v, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		switch strings.ToUpper(strings.TrimSpace(k)) {
		case "TITLE":
			out.title = v
		case "ARTIST":
			out.artist = v
		case "ALBUMARTIST", "ALBUM ARTIST":
			out.albumArtist = v
		case "ALBUM":
			out.album = v
		case "DATE", "YEAR":
			if out.year == "" {
				out.year = v
			}
		case "TRACKNUMBER":
			out.trackNo = parseSlashInt(v)
		case "DISCNUMBER":
			out.discNo = parseSlashInt(v)
		case "REPLAYGAIN_TRACK_GAIN", "REPLAYGAIN_ALBUM_GAIN":
			if db, ok := parseReplayGain(k, v); ok && (!out.hasReplayGain || strings.EqualFold(strings.TrimSpace(k), "REPLAYGAIN_TRACK_GAIN")) {
				out.replayGainDB = db
				out.hasReplayGain = true
			}
		}
	}
}

func decodeID3TXXX(payload []byte) (key, val string, ok bool) {
	if len(payload) < 2 {
		return "", "", false
	}
	enc := payload[0]
	body := payload[1:]
	var rawK, rawV []byte
	if enc == 1 || enc == 2 {
		for i := 0; i+1 < len(body); i += 2 {
			if body[i] == 0 && body[i+1] == 0 {
				rawK = body[:i]
				rawV = body[i+2:]
				break
			}
		}
	} else {
		if idx := bytes.IndexByte(body, 0); idx >= 0 {
			rawK = body[:idx]
			rawV = body[idx+1:]
		}
	}
	if len(rawK) == 0 || len(rawV) == 0 {
		return "", "", false
	}
	return cleanTagString(decodeID3Text(append([]byte{enc}, rawK...))),
		cleanTagString(decodeID3Text(append([]byte{enc}, rawV...))),
		true
}

func parseReplayGain(key, val string) (float64, bool) {
	k := strings.ToUpper(strings.TrimSpace(key))
	if k != "REPLAYGAIN_TRACK_GAIN" && k != "REPLAYGAIN_ALBUM_GAIN" {
		return 0, false
	}
	s := strings.TrimSpace(val)
	s = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(s), "dB"), "db")
	s = strings.TrimSpace(strings.TrimSuffix(s, "DB"))
	db, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(db) || math.IsInf(db, 0) || db < -24 || db > 18 {
		return 0, false
	}
	return db, true
}

func parseFLACPicture(buf []byte) ([]byte, int) {
	if len(buf) < 32 {
		return nil, -1
	}
	picType := binary.BigEndian.Uint32(buf[0:4])
	mimeLen := int(binary.BigEndian.Uint32(buf[4:8]))
	pos := 8 + mimeLen
	if mimeLen < 0 || pos+4 > len(buf) {
		return nil, -1
	}
	descLen := int(binary.BigEndian.Uint32(buf[pos : pos+4]))
	pos += 4 + descLen + 16 // skip width, height, depth, indexed colors
	if descLen < 0 || pos+4 > len(buf) {
		return nil, -1
	}
	dataLen := int(binary.BigEndian.Uint32(buf[pos : pos+4]))
	pos += 4
	if dataLen <= 0 || pos+dataLen > len(buf) {
		return nil, -1
	}
	img := buf[pos : pos+dataLen]
	if !isImageBytes(img) {
		return nil, -1
	}
	rank := 1
	if picType == 3 {
		rank = 10
	} else if picType == 0 {
		rank = 5
	}
	return img, rank
}

func parseMP4(rs io.ReadSeeker, fileSize int64, wantCover bool) audioTags {
	var out audioTags
	walkMP4Atoms(rs, 0, fileSize, 0, wantCover, &out)
	return out
}

func walkMP4Atoms(rs io.ReadSeeker, start, end int64, depth int, wantCover bool, out *audioTags) {
	if depth > 6 {
		return
	}
	pos := start
	for pos+8 <= end {
		if _, err := rs.Seek(pos, io.SeekStart); err != nil {
			return
		}
		var hdr [8]byte
		if _, err := io.ReadFull(rs, hdr[:]); err != nil {
			return
		}
		size := int64(binary.BigEndian.Uint32(hdr[0:4]))
		typ := string(hdr[4:8])
		hdrLen := int64(8)
		if size == 1 && pos+16 <= end {
			var ext [8]byte
			if _, err := io.ReadFull(rs, ext[:]); err != nil {
				return
			}
			size = int64(binary.BigEndian.Uint64(ext[:]))
			hdrLen = 16
		} else if size == 0 {
			size = end - pos
		}
		if size < hdrLen || pos+size > end {
			return
		}
		bodyStart := pos + hdrLen
		bodyEnd := pos + size
		switch typ {
		case "moov", "udta":
			walkMP4Atoms(rs, bodyStart, bodyEnd, depth+1, wantCover, out)
		case "meta":
			if bodyStart+4 <= bodyEnd {
				walkMP4Atoms(rs, bodyStart+4, bodyEnd, depth+1, wantCover, out)
			}
		case "ilst":
			bodyLen := bodyEnd - bodyStart
			if bodyLen > 0 && bodyLen <= maxTagBytes {
				buf := make([]byte, bodyLen)
				if _, err := io.ReadFull(rs, buf); err == nil {
					parseMP4Ilst(buf, wantCover, out)
				}
			}
		}
		pos = bodyEnd
	}
}

func parseMP4Ilst(buf []byte, wantCover bool, out *audioTags) {
	pos := 0
	for pos+8 <= len(buf) {
		size := int(binary.BigEndian.Uint32(buf[pos : pos+4]))
		typ := string(buf[pos+4 : pos+8])
		if size < 8 || pos+size > len(buf) {
			break
		}
		item := buf[pos+8 : pos+size]
		pos += size
		// Locate inner "data" atom (4 size + 4 "data" + 4 type + 4 locale + value).
		if len(item) < 16 || string(item[4:8]) != "data" {
			continue
		}
		dsize := int(binary.BigEndian.Uint32(item[0:4]))
		if dsize < 16 || dsize > len(item) {
			dsize = len(item)
		}
		val := item[16:dsize]
		switch typ {
		case "\xa9nam":
			out.title = string(val)
		case "\xa9ART":
			out.artist = string(val)
		case "aART":
			out.albumArtist = string(val)
		case "\xa9alb":
			out.album = string(val)
		case "\xa9day":
			out.year = string(val)
		case "trkn":
			if len(val) >= 4 {
				out.trackNo = int(binary.BigEndian.Uint16(val[2:4]))
			}
		case "disk":
			if len(val) >= 4 {
				out.discNo = int(binary.BigEndian.Uint16(val[2:4]))
			}
		case "covr":
			if wantCover && len(out.cover) == 0 && isImageBytes(val) {
				out.cover = append([]byte(nil), val...)
			}
		}
	}
}

func parseWAV(rs io.ReadSeeker, fileSize int64, wantCover bool) audioTags {
	if _, err := rs.Seek(12, io.SeekStart); err != nil {
		return audioTags{}
	}
	var out audioTags
	pos := int64(12)
	for pos+8 <= fileSize {
		var ch [8]byte
		if _, err := io.ReadFull(rs, ch[:]); err != nil {
			break
		}
		id := string(ch[0:4])
		size := int64(binary.LittleEndian.Uint32(ch[4:8]))
		pos += 8
		if size < 0 || pos+size > fileSize+1 {
			break
		}
		switch {
		case id == "fmt " && size >= 16:
			var fb [16]byte
			if _, err := io.ReadFull(rs, fb[:]); err == nil {
				bps := int(binary.LittleEndian.Uint16(fb[14:16]))
				if bps >= 8 && bps <= 64 {
					out.bitDepth = bps
				}
			}
		case id == "LIST" && size >= 4 && size <= maxTagBytes:
			buf := make([]byte, size)
			if _, err := io.ReadFull(rs, buf); err == nil && string(buf[0:4]) == "INFO" {
				p := 4
				for p+8 <= len(buf) {
					sid := string(buf[p : p+4])
					slen := int(binary.LittleEndian.Uint32(buf[p+4 : p+8]))
					p += 8
					if slen < 0 || p+slen > len(buf) {
						break
					}
					val := decodeLegacyString(bytes.TrimRight(buf[p:p+slen], "\x00 "))
					p += slen
					if slen%2 == 1 {
						p++
					}
					switch sid {
					case "INAM":
						out.title = val
					case "IART":
						out.artist = val
					case "IPRD":
						out.album = val
					case "ICRD":
						out.year = val
					case "ITRK":
						out.trackNo = parseSlashInt(val)
					}
				}
			}
		case (id == "id3 " || id == "ID3 ") && size >= 10 && size <= maxTagBytes:
			id3 := parseID3v2At(io.LimitReader(rs, size), wantCover)
			out.mergeMissing(id3)
		}
		pad := size & 1
		pos += size + pad
		if _, err := rs.Seek(pos, io.SeekStart); err != nil {
			break
		}
	}
	return out
}

func parseOggVorbis(rs io.ReadSeeker) audioTags {
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return audioTags{}
	}
	var out audioTags
	for page := range 4 {
		var hdr [27]byte
		if _, err := io.ReadFull(rs, hdr[:]); err != nil || string(hdr[0:4]) != "OggS" {
			break
		}
		nseg := int(hdr[26])
		segs := make([]byte, nseg)
		if _, err := io.ReadFull(rs, segs); err != nil {
			break
		}
		var bodyLen int
		for _, s := range segs {
			bodyLen += int(s)
		}
		if bodyLen <= 0 || bodyLen > 1<<20 {
			break
		}
		if page == 1 {
			buf := make([]byte, bodyLen)
			if _, err := io.ReadFull(rs, buf); err == nil && len(buf) > 7 && buf[0] == 3 && string(buf[1:7]) == "vorbis" {
				applyVorbisComments(buf[7:], &out)
			}
			break
		}
		if _, err := rs.Seek(int64(bodyLen), io.SeekCurrent); err != nil {
			break
		}
	}
	return out
}

// findFolderCover searches dir for common album-art filenames (case-insensitive).
func findFolderCover(dir string) ([]byte, string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, ""
	}
	priority := map[string]int{
		"cover.jpg": 1, "cover.jpeg": 2, "cover.png": 3,
		"folder.jpg": 4, "folder.jpeg": 5, "folder.png": 6,
		"front.jpg": 7, "front.jpeg": 8, "front.png": 9,
		"album.jpg": 10, "album.png": 11,
	}
	bestName := ""
	bestRank := 999
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if r, ok := priority[strings.ToLower(e.Name())]; ok && r < bestRank {
			bestRank = r
			bestName = e.Name()
		}
	}
	if bestName == "" {
		return nil, ""
	}
	p := filepath.Join(dir, bestName)
	info, err := os.Stat(p)
	if err != nil || info.Size() <= 0 || info.Size() > maxTagBytes {
		return nil, ""
	}
	data, err := os.ReadFile(p)
	if err != nil || !isImageBytes(data) {
		return nil, ""
	}
	return data, p
}

func isImageBytes(b []byte) bool {
	if len(b) < 8 {
		return false
	}
	// JPEG or PNG.
	if b[0] == 0xff && b[1] == 0xd8 && b[2] == 0xff {
		return true
	}
	if bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		return true
	}
	return false
}

func parseSlashInt(s string) int {
	s = strings.TrimSpace(s)
	if head, _, ok := strings.Cut(s, "/"); ok {
		s = strings.TrimSpace(head)
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func cleanTagString(s string) string {
	s = strings.ReplaceAll(s, "\x00", "")
	s = strings.TrimSpace(s)
	return s
}

func cleanYear(s string) string {
	s = strings.TrimSpace(s)
	if len(s) < 4 {
		return ""
	}
	for i := 0; i <= len(s)-4; i++ {
		sub := s[i : i+4]
		if sub[0] >= '1' && sub[0] <= '2' && unicode.IsDigit(rune(sub[1])) && unicode.IsDigit(rune(sub[2])) && unicode.IsDigit(rune(sub[3])) {
			return sub
		}
	}
	return ""
}

// stripLeadingTrackNo parses prefixes like "01. Title", "01 - Title", "1-02 Title", or "03_Title".
func stripLeadingTrackNo(base string) (disc, num int, rest string) {
	s := strings.TrimSpace(base)
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 || i > 3 || i >= len(s) {
		return 0, 0, base
	}
	first, _ := strconv.Atoi(s[:i])
	after := s[i:]
	// Optional disc-track prefix like "1-02 Title".
	if (after[0] == '-' || after[0] == '.') && len(after) > 2 && after[1] >= '0' && after[1] <= '9' {
		j := 1
		for j < len(after) && after[j] >= '0' && after[j] <= '9' {
			j++
		}
		if j <= 3 && j < len(after) && (after[j] == ' ' || after[j] == '.' || after[j] == '_' || after[j] == '-') {
			second, _ := strconv.Atoi(after[1:j])
			tail := strings.TrimLeft(after[j:], " ._-")
			if tail != "" {
				return first, second, tail
			}
		}
	}
	if after[0] == '.' || after[0] == '_' || after[0] == '-' || after[0] == ' ' || after[0] == ')' {
		tail := strings.TrimLeft(after, " ._-)")
		// Avoid stripping 4-digit years or turning numeric-only titles empty.
		if tail != "" && first > 0 && first <= 199 && (first < 100 || after[0] == '.') {
			return 0, first, tail
		}
	}
	return 0, 0, base
}

// stripFolderYear turns "2001 - 范特西" or "范特西 (2001)" into ("范特西", "2001").
func stripFolderYear(name string) (album, year string) {
	s := strings.TrimSpace(name)
	if len(s) > 6 && (s[0] == '1' || s[0] == '2') {
		if y := cleanYear(s[:4]); y != "" {
			sep := strings.TrimSpace(s[4:])
			if strings.HasPrefix(sep, "-") || strings.HasPrefix(sep, ".") || strings.HasPrefix(sep, "_") {
				if rest := strings.TrimSpace(sep[1:]); rest != "" {
					return rest, y
				}
			}
		}
	}
	if open := strings.LastIndexAny(s, "(["); open > 0 {
		closeIdx := strings.LastIndexAny(s, ")]")
		if closeIdx > open {
			if y := cleanYear(s[open+1 : closeIdx]); y != "" {
				if rest := strings.TrimSpace(s[:open]); rest != "" {
					return rest, y
				}
			}
		}
	}
	return s, ""
}

func isGenericFolderName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", ".", "/", "music", "downloads", "desktop", "documents", "audio", "songs", "media", "library", "albums", "users", "home", "tmp", "temp":
		return true
	}
	return false
}
