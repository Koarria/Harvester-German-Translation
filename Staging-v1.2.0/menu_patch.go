package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"os"
)

//go:embed MenuPatch.json
var menuPatchBytes []byte

// Keep the already approved U016 manifest immutable. These stages are applied
// only on exact hashes and the new GOG EXE is normalized in memory, never on disk.
type MenuEXE struct {
	Size      int
	SourceSHA string `json:"source_sha256"`
	TargetSHA string `json:"target_sha256"`
	Edits     []Edit
}
type MenuFont struct {
	Path       string
	SourceSHA  string `json:"source_sha256"`
	StagingSHA string `json:"staging_sha256"`
	TargetSHA  string `json:"target_sha256"`
	SourceSize int    `json:"source_size"`
	TargetSize int    `json:"target_size"`
	Edits      []Edit
}
type Bitmap struct {
	Path      string
	SourceSHA string `json:"source_sha256"`
	TargetSHA string `json:"target_sha256"`
	Size      int
	Edits     []Edit
}
type DialogFont struct {
	Path      string
	GOGSHA    string `json:"gog_sha256"`
	GOGSize   int    `json:"gog_size"`
	SourceSHA string `json:"source_sha256"`
	TargetSHA string `json:"target_sha256"`
	Size      int
	Edits     []Edit
}
type MenuPatch struct {
	Version    int
	GOG        []MenuEXE `json:"gog_exe"`
	Staging    []MenuEXE `json:"staging_exe"`
	Fonts      []MenuFont
	MenuSHA    string     `json:"menu_sha256"`
	SaveBitmap Bitmap     `json:"save_bitmap"`
	DialogFont DialogFont `json:"dialog_font"`
	Alias      string     `json:"menu_alias"`
}

var Q *MenuPatch

func loadMenuPatch() {
	var q MenuPatch
	must(json.Unmarshal(menuPatchBytes, &q))
	req(q.Version == 1 && len(q.GOG) == 2 && len(q.Staging) == 3 && len(q.Fonts) == 2 && q.Alias == "MNDE.INI" && q.DialogFont.Path == "GRAPHIC/FONT/TEXTFONT.CFT" && len(q.DialogFont.Edits) == 13 && q.SaveBitmap.Path == "1:/GRAPHIC/OTHER/SAVEGAME.BM" && q.SaveBitmap.Size == 307212, "Unbekannter Menue-Patch")
	req(q.GOG[0].SourceSHA == M.Stages[0].SourceSHA && q.Staging[0].SourceSHA == M.Stages[len(M.Stages)-1].TargetSHA, "Unbekannte Patchkette")
	Q = &q
}
func apply(b []byte, edits []Edit) []byte {
	out := bytes.Clone(b)
	last := 0
	for _, e := range edits {
		a, z := unhex(e.Old), unhex(e.New)
		p := e.Offset
		req(len(a) > 0 && len(a) == len(z) && p >= last && p <= len(out)-len(a) && bytes.Equal(out[p:p+len(a)], a), "Patchsignatur falsch: 0x%x", p)
		copy(out[p:], z)
		last = p + len(a)
	}
	return out
}
func menuExe(b []byte, s MenuEXE, reverse bool) []byte {
	if !reverse {
		check(b, s.Size, s.SourceSHA)
		out := apply(b, s.Edits)
		check(out, s.Size, s.TargetSHA)
		return out
	}
	check(b, s.Size, s.TargetSHA)
	edits := append([]Edit(nil), s.Edits...)
	for i := range edits {
		edits[i].Old, edits[i].New = edits[i].New, edits[i].Old
	}
	out := apply(b, edits)
	check(out, s.Size, s.SourceSHA)
	return out
}
func normalizeGOG(b []byte) []byte {
	if Q != nil && hash(b) == Q.GOG[len(Q.GOG)-1].TargetSHA {
		for i := len(Q.GOG) - 1; i >= 0; i-- {
			b = menuExe(b, Q.GOG[i], true)
		}
	}
	check(b, M.EXEsize, M.Stages[0].SourceSHA)
	return b
}
func patchMenuFont(b []byte, s Font) []byte {
	if Q != nil {
		for _, m := range Q.Fonts {
			if s.Path == m.Path {
				if hash(b) == m.TargetSHA {
					check(b, m.TargetSize, m.TargetSHA)
					return b
				}
				out := fontPatch(b, s)
				check(out, m.TargetSize, m.StagingSHA)
				out = apply(out, m.Edits)
				check(out, m.TargetSize, m.TargetSHA)
				return out
			}
		}
	}
	out := fontPatch(b, s)
	if Q != nil && s.Path == Q.DialogFont.Path {
		d := Q.DialogFont
		check(out, d.Size, d.SourceSHA)
		out = apply(out, d.Edits)
		check(out, d.Size, d.TargetSHA)
	}
	return out
}
func menuData(b []byte) []byte {
	req(Q != nil, "Menue-Patch fehlt")
	// The new GOG menu differs only in the same-length other= label.
	old, newer := []byte("other=Thema\r\n"), []byte("other=Oder:\r\n")
	req(len(b) == 825 && bytes.Count(b, []byte("Exit=Schlie\xdfen\r\n")) == 1, "Unbekannte MENU.INI")
	if hash(b) != Q.MenuSHA {
		req(bytes.Count(b, newer) == 1 && bytes.Count(b, old) == 0 && hash(bytes.Replace(b, newer, old, 1)) == Q.MenuSHA, "Unbekannte MENU.INI")
		return bytes.Clone(b)
	}
	req(bytes.Count(b, old) == 1 && bytes.Count(b, newer) == 0, "Unbekannte MENU.INI")
	return bytes.Replace(b, old, newer, 1)
}
func menuBitmap(f *os.File, es map[string]Extent) (int64, []byte) {
	if Q == nil {
		return 0, nil
	}
	s := Q.SaveBitmap
	p := locateSaveBitmap(f, es, s.Path, int64(s.Size))
	b := exact(f, p, int64(s.Size))
	if hash(b) == s.TargetSHA {
		return p, b
	}
	return inspectSaveBitmap(f, es, s)
}
