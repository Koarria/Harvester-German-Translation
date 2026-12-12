package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"strings"
)

// Validate the full native index against its resource headers. The patch
// changes only one same-size uncompressed bitmap; the index stays untouched.
func locateSaveBitmap(f *os.File, es map[string]Extent, want string, size int64) int64 {
	ix, ok := es["INDEX.001"]
	req(ok && !ix.Dir, "INDEX.001 fehlt")
	inner, ok := es["HARVEST.DAT"]
	req(ok && !inner.Dir, "Inneres HARVEST.DAT fehlt")
	idx := entry(f, ix)
	req(len(idx) > 0 && len(idx)%148 == 0, "Unbekannter XFILE-Index")
	// The native container must not alias any other ISO file or directory.
	for k, e := range es {
		if k != "HARVEST.DAT" && e.Size > 0 {
			req(inner.Pos+inner.Size <= e.Pos || e.Pos+e.Size <= inner.Pos, "Ueberlappender ISO-Eintrag: %s", k)
		}
	}
	cursor, found := int64(0), int64(-1)
	for i := 0; i < len(idx); i += 148 {
		r := idx[i : i+148]
		req(bytes.Equal(r[:4], []byte("XFLE")), "XFILE-Marker falsch")
		off := int64(binary.LittleEndian.Uint32(r[132:]))
		sz := int64(binary.LittleEndian.Uint32(r[136:]))
		req(off == cursor+148 && off <= inner.Size-sz, "XFILE-Grenze falsch")
		req(bytes.Equal(exact(f, inner.Pos+cursor, 148), r), "XFILE-Index und Header widersprechen sich")
		raw := r[4:132]
		if j := bytes.IndexByte(raw, 0); j >= 0 {
			raw = raw[:j]
		}
		name := strings.ToUpper(strings.ReplaceAll(string(raw), "\\", "/"))
		if name == want {
			req(found < 0 && sz == size && binary.LittleEndian.Uint32(r[140:]) == 0 && int64(binary.LittleEndian.Uint32(r[144:])) == sz, "Unbekannte oder doppelte Speicherbitmap")
			found = inner.Pos + off
		}
		cursor = off + sz
	}
	req(cursor == inner.Size && found >= 0, "XFILE unvollstaendig oder Speicherbitmap fehlt")
	return found
}
func inspectSaveBitmap(f *os.File, es map[string]Extent, sp Bitmap) (int64, []byte) {
	pos := locateSaveBitmap(f, es, sp.Path, int64(sp.Size))
	b := exact(f, pos, int64(sp.Size))
	check(b, sp.Size, sp.SourceSHA)
	req(binary.LittleEndian.Uint32(b[:4]) == 640 && binary.LittleEndian.Uint32(b[4:8]) == 480 && binary.LittleEndian.Uint32(b[8:12]) == 0, "Unbekanntes Bitmap-Format")
	// Only monochrome text pixels within the safe left footer may change.
	for _, e := range sp.Edits {
		a, z := unhex(e.Old), unhex(e.New)
		req(len(a) > 0 && len(a) == len(z) && e.Offset >= 12 && e.Offset <= len(b)-len(a), "Bitmap-Patchgrenze")
		for i := range a {
			p := e.Offset + i - 12
			req(p/640 >= 460 && p/640 < 476 && p%640 >= 5 && p%640 < 315 && (a[i] == 1 || a[i] == 15) && (z[i] == 1 || z[i] == 15), "Unzulaessige Pixelaenderung")
		}
	}
	out := apply(b, sp.Edits)
	check(out, sp.Size, sp.TargetSHA)
	return pos, out
}
