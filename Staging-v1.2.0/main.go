// Harvester optional Staging upgrade, U018d. Offline, standard library only.
// The exact U016 byte patches and launch configuration are embedded.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed U016_manifest.json
var manifestBytes []byte

//go:embed configs.json
var configBytes []byte

const sector int64 = 2048
const output = "StagingUpgrade"
const website = "https://www.dosbox-staging.org/"
const reportSchema = "harvester-staging-installation-v1"
const pendingPrefix = ".Harvester-Staging-pending-"
const proofName = "Pruefnachweis.json"
const activeMode = "11px" // Historical resource identifier, not a player-facing name.
const withoutMode = "ohne"

type modeLayout struct {
	Directory, Conf, Label string
}

var layouts = map[string]modeLayout{
	activeMode:  {"mit_Videountertiteln", "harvester_mit_VideoUT.conf", "mit Videountertiteln"},
	withoutMode: {"ohne_Videountertitel", "harvester_ohne_VideoUT.conf", "ohne Videountertitel"},
}

type Progress struct {
	Done, Total int
	Text        string
}
type modeConfig struct{ Conf, Launcher string }

// Only the two output path tokens are replaced; the pinned S001 settings and
// original shared cloud_saves overlay command remain byte-for-byte unchanged.
func configuration(mode string) modeConfig {
	layout, ok := layouts[mode]
	req(ok, "Unbekannte Startvariante")
	c, ok := C.Modes[mode]
	req(ok, "Konfiguration fehlt")
	oldPath := output + `\` + mode + `\`
	newPath := output + `\` + layout.Directory + `\`
	oldConf := "harvester_" + mode + ".conf"
	req(strings.Count(c.Conf, oldPath) == 3 && strings.Count(c.Launcher, oldConf) == 1,
		"Historische Konfiguration stimmt nicht")
	launcher := strings.Replace(c.Launcher, oldConf, layout.Conf, 1)
	if Q != nil {
		launcher = strings.Replace(launcher, "DOSBox Staging 0.83.1 Portable fehlt.", "DOSBox Staging Portable fehlt.", 1)
	}
	return modeConfig{strings.ReplaceAll(c.Conf, oldPath, newPath), launcher}
}

type Edit struct {
	Offset int    `json:"offset"`
	Old    string `json:"old"`
	New    string `json:"new"`
}
type Delta struct {
	SourceSize int    `json:"source_size"`
	SourceSHA  string `json:"source_sha256"`
	TargetSize int    `json:"target_size"`
	TargetSHA  string `json:"target_sha256"`
	Edits      []Edit `json:"edits"`
}
type Stage struct {
	Name string `json:"name"`
	Delta
}
type Font struct {
	Delta
	Path       string `json:"path"`
	Width      int    `json:"atlas_width"`
	Height     int    `json:"atlas_height"`
	GlyphWidth int    `json:"glyph_width"`
	Glyph      string `json:"glyph_hex"`
}
type Mode struct {
	Source string `json:"source_dir"`
	Label  string `json:"label"`
}
type Disc struct {
	Name string `json:"name"`
	RSP  string `json:"rsp"`
}
type Manifest struct {
	EXEsize int             `json:"exe_size"`
	EXEname string          `json:"exe_name"`
	RSPname string          `json:"rsp_name"`
	Stages  []Stage         `json:"exe_stages"`
	Fonts   []Font          `json:"fonts"`
	IDX     Delta           `json:"idx"`
	RSP1    Delta           `json:"rsp_cd1"`
	RSP3    Delta           `json:"rsp_cd3"`
	Modes   map[string]Mode `json:"modes"`
	Discs   []Disc          `json:"discs"`
}
type Configs struct {
	Staging string `json:"staging"`
	Modes   map[string]struct {
		Conf     string `json:"conf"`
		Launcher string `json:"launcher"`
	} `json:"modes"`
}

var M Manifest
var C Configs

// Errors are propagated by a single typed panic, recovered at the build boundary.
// Unexpected programming panics are also converted into installation failure.
func must(err error) {
	if err != nil {
		panic(err)
	}
}
func req(ok bool, msg string, args ...any) {
	if !ok {
		panic(fmt.Errorf(msg, args...))
	}
}
func hash(b []byte) string  { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func unhex(s string) []byte { b, e := hex.DecodeString(s); must(e); return b }
func read(p string) []byte  { b, e := os.ReadFile(p); must(e); return b }
func span(f *os.File, o, n int64) string {
	h := sha256.New()
	k, e := io.CopyN(h, io.NewSectionReader(f, o, n), n)
	must(e)
	req(k == n, "Unvollstaendige Datei beim Hashen")
	return hex.EncodeToString(h.Sum(nil))
}
func fileHash(p string) string {
	f, e := os.Open(p)
	must(e)
	defer f.Close()
	s, e := f.Stat()
	must(e)
	return span(f, 0, s.Size())
}
func check(b []byte, n int, h string) {
	req(len(b) == n && hash(b) == h, "Ressourcengroesse oder SHA-256 stimmt nicht ueberein")
}
func delta(b []byte, s Delta) []byte {
	check(b, s.SourceSize, s.SourceSHA)
	edits := append([]Edit(nil), s.Edits...)
	sort.Slice(edits, func(i, j int) bool { return edits[i].Offset < edits[j].Offset })
	out := make([]byte, 0, s.TargetSize)
	c := 0
	for _, e := range edits {
		old, n := unhex(e.Old), unhex(e.New)
		o := e.Offset
		req(o >= c && o <= len(b)-len(old) && bytes.Equal(b[o:o+len(old)], old), "Patchsignatur falsch bei 0x%x", o)
		out = append(out, b[c:o]...)
		out = append(out, n...)
		c = o + len(old)
	}
	out = append(out, b[c:]...)
	check(out, s.TargetSize, s.TargetSHA)
	return out
}
func exePatch(b []byte) []byte {
	b = bytes.Clone(normalizeGOG(b))
	for _, s := range M.Stages {
		req(hash(b) == s.SourceSHA, "Nicht unterstuetzter EXE-Stand. Gepruefte deutsche GOG-Release-Version erforderlich.")
		for _, e := range s.Edits {
			old, n := unhex(e.Old), unhex(e.New)
			o := e.Offset
			req(len(old) == len(n) && o >= 0 && o <= len(b)-len(old) && bytes.Equal(b[o:o+len(old)], old), "EXE-Patchsignatur falsch bei 0x%x", o)
			copy(b[o:], n)
		}
		req(hash(b) == s.TargetSHA, "EXE-Ziel-SHA-256 stimmt nicht")
	}
	if Q != nil {
		for _, st := range Q.Staging {
			b = menuExe(b, st, false)
		}
	}
	return b
}
func fontPatch(b []byte, s Font) []byte {
	check(b, s.SourceSize, s.SourceSHA)
	w, h, g := s.Width, s.Height, s.GlyphWidth
	le := binary.LittleEndian
	req(w > 0 && h > 0 && g > 0 && len(b) == 1108+w*h && int(le.Uint32(b[0x448:])) == w && int(le.Uint32(b[0x44c:])) == h && le.Uint16(b[0x42+2*0xdf:]) == 0 && le.Uint16(b[0x242+2*0xdf:]) == 0, "Unbekanntes Schriftformat")
	glyph := unhex(s.Glyph)
	req(len(glyph) == g*h, "Ungueltige Glyphengroesse")
	out := bytes.Clone(b[:1108])
	le.PutUint16(out[0x42+2*0xdf:], uint16(w))
	le.PutUint16(out[0x242+2*0xdf:], uint16(g))
	le.PutUint32(out[0x448:], uint32(w+g))
	for y := 0; y < h; y++ {
		out = append(out, b[1108+y*w:1108+(y+1)*w]...)
		out = append(out, glyph[y*g:(y+1)*g]...)
	}
	check(out, s.TargetSize, s.TargetSHA)
	return out
}

type Extent struct {
	Record, Pos, Size int64
	Dir               bool
	Ident             string
}
type Change struct {
	Name string
	Data []byte
}
type Source struct {
	Mode string
	Disc Disc
	Path string
	Size int64
	SHA  string
}
type Report struct {
	Schema                   string                          `json:"schema"`
	SourceEXE                string                          `json:"source_exe_sha256"`
	TargetEXE                string                          `json:"target_exe_sha256"`
	RSP                      string                          `json:"rsp_sha256"`
	SharedOverlay            string                          `json:"shared_overlay"`
	SourcesUnchanged         bool                            `json:"sources_unchanged"`
	InstallerRuntimeVerified bool                            `json:"installer_runtime_verified"`
	Modes                    map[string]map[string]ISOReport `json:"modes"`
}
type ISOReport struct {
	SourceSHA string                    `json:"source_sha256"`
	TargetSHA string                    `json:"target_sha256"`
	Replaced  map[string]ResourceReport `json:"replaced"`
	Protected int                       `json:"protected_other_file_count"`
}
type ResourceReport struct {
	Path  string `json:"path"`
	SHA   string `json:"sha256"`
	Bytes int    `json:"bytes"`
}

func exact(f *os.File, o, n int64) []byte {
	req(o >= 0 && n >= 0 && n <= 4*1024*1024, "Ungueltige ISO-Leseanforderung")
	b := make([]byte, int(n))
	k, e := f.ReadAt(b, o)
	must(e)
	req(k == len(b), "ISO unvollstaendig")
	return b
}
func both32(b []byte, o int) int64 {
	a := binary.LittleEndian.Uint32(b[o:])
	v := binary.BigEndian.Uint32(b[o+4:])
	req(a == v, "ISO-Byte-Reihenfolge widerspruechlich")
	return int64(a)
}
func scan(f *os.File) map[string]Extent {
	st, e := f.Stat()
	must(e)
	length := st.Size()
	pvd := exact(f, 16*sector, sector)
	req(bytes.Equal(pvd[:7], []byte{1, 'C', 'D', '0', '0', '1', 1}) && both32(pvd, 80)*sector == length, "Nicht unterstuetztes ISO9660-Abbild")
	entries := map[string]Extent{}
	seen := map[[2]int64]bool{}
	var descend func(int64, int64, string, int)
	descend = func(pos, size int64, prefix string, depth int) {
		key := [2]int64{pos, size}
		req(depth < 16 && size > 0 && pos >= 0 && pos <= length-size && !seen[key], "Ungueltiges/rekursives ISO-Verzeichnis")
		seen[key] = true
		for c := int64(0); c < size; {
			n := int64(exact(f, pos+c, 1)[0])
			if n == 0 {
				c = (c/sector + 1) * sector
				continue
			}
			req(n >= 34 && c+n <= size && c%sector+n <= sector, "Ungueltiger ISO-Verzeichniseintrag")
			at := pos + c
			r := exact(f, at, n)
			c += n
			idn := int(r[32])
			req(idn > 0 && 33+idn <= len(r) && r[25]&128 == 0, "Nicht unterstuetzter ISO-Eintrag")
			raw := string(r[33 : 33+idn])
			if raw == "\x00" || raw == "\x01" {
				continue
			}
			for _, ch := range []byte(raw) {
				req(ch >= 32 && ch < 127, "Nicht-ASCII-ISO-Dateiname")
			}
			name := strings.ToUpper(strings.TrimRight(strings.SplitN(raw, ";", 2)[0], "."))
			req(name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\"), "Ungueltiger ISO-Dateiname")
			k := prefix + name
			off, sz := both32(r, 2)*sector, both32(r, 10)
			_, exists := entries[k]
			req(!exists && off >= 0 && off <= length-sz, "Ungueltiger/doppelter ISO-Dateieintrag: %s", k)
			dir := r[25]&2 != 0
			entries[k] = Extent{at, off, sz, dir, raw}
			if dir {
				descend(off, sz, k+"/", depth+1)
			}
		}
	}
	descend(both32(pvd, 158)*sector, both32(pvd, 166), "", 0)
	return entries
}
func entry(f *os.File, e Extent) []byte {
	req(!e.Dir && e.Size <= 4*1024*1024, "Ungueltige Ressource")
	return exact(f, e.Pos, e.Size)
}
func replacements(f *os.File, disc Disc) (map[string]Extent, map[string]Change) {
	es := scan(f)
	out := map[string]Change{}
	get := func(k string) []byte { e, ok := es[k]; req(ok, "ISO-Ressource fehlt: %s", k); return entry(f, e) }
	for _, s := range M.Fonts {
		out[s.Path] = Change{s.Path, patchMenuFont(get(s.Path), s)}
	}
	k := "DIALOGUE.IDX"
	out[k] = Change{k, delta(get(k), M.IDX)}
	_, alias := es[M.RSPname]
	req(!alias, "ISO enthaelt bereits Staging-RSP")
	if disc.RSP != "" {
		s := M.RSP1
		if disc.RSP == "rsp_cd3" {
			s = M.RSP3
		} else {
			req(disc.RSP == "rsp_cd1", "Unbekannte RSP-Spezifikation")
		}
		out["DIALOG.RSP"] = Change{M.RSPname, delta(get("DIALOG.RSP"), s)}
	} else {
		_, exists := es["DIALOG.RSP"]
		req(!exists, "Unerwartete RSP auf CD2")
	}
	if Q != nil {
		_, alias := es[Q.Alias]
		req(!alias, "CD enthaelt bereits die Staging-Menue-Datei")
		if disc.Name == "HARVEST.DAT" {
			out["MENU.INI"] = Change{Q.Alias, menuData(get("MENU.INI"))}
		}
		menuBitmap(f, es)
	}
	return es, out
}
func writeAt(f *os.File, b []byte, o int64) {
	k, e := f.WriteAt(b, o)
	must(e)
	req(k == len(b), "Unvollstaendiger Schreibvorgang")
}
func writeBoth(f *os.File, o, v int64) {
	req(v >= 0 && v <= 0xffffffff, "ISO-Groesse zu gross")
	b := make([]byte, 8)
	binary.LittleEndian.PutUint32(b, uint32(v))
	binary.BigEndian.PutUint32(b[4:], uint32(v))
	writeAt(f, b, o)
}
func patchISO(src Source, dest string) ISOReport {
	a, e := os.Open(src.Path)
	must(e)
	defer a.Close()
	req(fileHash(src.Path) == src.SHA, "ISO-Quelle nach Vorpruefung veraendert")
	before, changes := replacements(a, src.Disc)
	bitmapPos, bitmap := menuBitmap(a, before)
	must(os.MkdirAll(filepath.Dir(dest), 0700))
	b, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	must(e)
	defer b.Close()
	n, e := io.Copy(b, io.NewSectionReader(a, 0, src.Size))
	must(e)
	req(n == src.Size && span(b, 0, n) == src.SHA, "ISO-Kopie stimmt nicht")
	// Preserve exact U016 append order: fonts, IDX, RSP.
	order := []string{}
	for _, s := range M.Fonts {
		order = append(order, s.Path)
	}
	order = append(order, "DIALOGUE.IDX")
	if src.Disc.RSP != "" {
		order = append(order, "DIALOG.RSP")
	}
	if Q != nil && src.Disc.Name == "HARVEST.DAT" {
		order = append(order, "MENU.INI")
	}
	rep := ISOReport{SourceSHA: src.SHA, Replaced: map[string]ResourceReport{}}
	if Q != nil {
		writeAt(b, bitmap, bitmapPos)
		rep.Replaced[Q.SaveBitmap.Path] = ResourceReport{Q.SaveBitmap.Path, hash(bitmap), len(bitmap)}
	}
	end := src.Size
	for _, old := range order {
		c := changes[old]
		ex := before[old]
		req(end%sector == 0, "ISO nicht sektorausrichtet")
		pad := (sector - int64(len(c.Data))%sector) % sector
		writeAt(b, c.Data, end)
		if pad > 0 {
			writeAt(b, make([]byte, pad), end+int64(len(c.Data)))
		}
		writeBoth(b, ex.Record+2, end/sector)
		writeBoth(b, ex.Record+10, int64(len(c.Data)))
		if old != c.Name {
			req(len(old) == len(c.Name) && len(ex.Ident) >= len(old) && strings.ToUpper(ex.Ident[:len(old)]) == old, "ISO-Aliasname ungueltig")
			writeAt(b, []byte(c.Name+ex.Ident[len(old):]), ex.Record+33)
		}
		end += int64(len(c.Data)) + pad
		rep.Replaced[old] = ResourceReport{c.Name, hash(c.Data), len(c.Data)}
	}
	writeBoth(b, 16*sector+80, end/sector)
	must(b.Sync())
	after := scan(b)
	req(len(after) == len(before), "ISO-Inventar unerwartet veraendert")
	for k, ex := range before {
		if c, ok := changes[k]; ok {
			ne, ok := after[c.Name]
			req(ok && ne.Size == int64(len(c.Data)) && bytes.Equal(entry(b, ne), c.Data), "ISO-Zielressource falsch: %s", c.Name)
		} else {
			ne, ok := after[k]
			req(ok && ne == ex, "Unbeteiligter ISO-Eintrag veraendert: %s", k)
			if !ex.Dir {
				if Q != nil && k == "HARVEST.DAT" {
					left := bitmapPos - ex.Pos
					right := left + int64(len(bitmap))
					req(left >= 0 && right <= ex.Size, "Bitmap ausserhalb Container")
					req(span(a, ex.Pos, left) == span(b, ne.Pos, left) && span(a, ex.Pos+right, ex.Size-right) == span(b, ne.Pos+right, ne.Size-right), "Unbeteiligte XFILE-Daten veraendert")
					req(locateSaveBitmap(b, after, Q.SaveBitmap.Path, int64(len(bitmap))) == bitmapPos && bytes.Equal(exact(b, bitmapPos, int64(len(bitmap))), bitmap), "Speicherbitmap nicht korrekt")
				} else {
					req(span(a, ex.Pos, ex.Size) == span(b, ne.Pos, ne.Size), "Unbeteiligte ISO-Datei veraendert: %s", k)
					rep.Protected++
				}
			}
		}
	}
	req(fileHash(src.Path) == src.SHA, "ISO-Quelle veraendert")
	rep.TargetSHA = span(b, 0, end)
	return rep
}

func exists(p string) bool {
	_, e := os.Lstat(p)
	if errors.Is(e, os.ErrNotExist) {
		return false
	}
	must(e)
	return true
}
func safe(root, p string, dir bool) string {
	rel, e := filepath.Rel(root, p)
	must(e)
	req(rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)), "Pfad ausserhalb der Installation")
	cur := root
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		must(noReparse(cur))
	}
	st, e := os.Stat(p)
	must(e)
	req(st.IsDir() == dir && (dir || st.Mode().IsRegular()), "Dateityp stimmt nicht: %s", p)
	return p
}
func writeNew(p string, b []byte) {
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	must(e)
	defer f.Close()
	n, e := f.Write(b)
	must(e)
	req(n == len(b), "Datei unvollstaendig")
	must(f.Sync())
}
func asciiConf(s string) []byte {
	return []byte(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n"))
}

// A root path and all its ancestors must be real directories, not junctions.
func checkedRoot(root string) string {
	req(strings.TrimSpace(root) != "", "Bitte deutschen Spielordner auswählen")
	root, e := filepath.Abs(root)
	must(e)
	for a := root; ; {
		must(noReparse(a))
		pa := filepath.Dir(a)
		if pa == a {
			break
		}
		a = pa
	}
	st, e := os.Stat(root)
	must(e)
	req(st.IsDir(), "Spielverzeichnis fehlt")
	return root
}

// Read-only candidate validation. Never select an English registry path.
func verifiedGermanFolder(root string) (valid bool) {
	defer func() {
		if recover() != nil {
			valid = false
		}
	}()
	root = checkedRoot(root)
	if len(M.Stages) == 0 {
		return false
	}
	get := func(rel string, dir bool) string {
		return safe(root, filepath.Join(root, filepath.FromSlash(rel)), dir)
	}
	b := read(get("HARVEST.EXE", false))
	normalizeGOG(b)
	rsp := read(get("DIALOG.RSP", false))
	check(rsp, M.RSP1.SourceSize, M.RSP1.SourceSHA)
	req(bytes.Equal(rsp, read(get("cloud_saves/DIALOG.RSP", false))), "RSP-Overlay stimmt nicht")
	get("dosbox_harvester.conf", false)
	if Q != nil {
		req(bytes.Equal(menuData(read(get("MENU.INI", false))), menuData(read(get("cloud_saves/MENU.INI", false)))), "Menue-Dateien unterscheiden sich")
	}
	for _, d := range M.Discs {
		get(d.Name, false)
	}
	return true
}

// Bounded search: only exact known install folder names, never a disk crawl.
// A drive with more than one verified German game copy remains ambiguous.
func commonInstallCandidates(bases []string) []string {
	out := []string{}
	for _, base := range bases {
		if strings.TrimSpace(base) == "" {
			continue
		}
		for _, parent := range []string{"", "Games", "GOG Games", "GOG.com", "Spiele", "Program Files/GOG Games", "Program Files (x86)/GOG Galaxy/Games", "GOG Galaxy/Games"} {
			out = append(out, filepath.Join(base, filepath.FromSlash(parent), "Harvester GOG Deutsch"))
		}
	}
	return out
}

func detectGermanFolder(candidates []string) string {
	found := ""
	seen := map[string]bool{}
	for _, c := range candidates {
		p, e := filepath.Abs(c)
		if e != nil {
			continue
		}
		key := strings.ToLower(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		if verifiedGermanFolder(p) {
			if found != "" {
				return ""
			} // no ambiguous automatic selection
			found = p
		}
	}
	return found
}

// A partial flat set or simultaneous flat/legacy sets are never mixed.
// Legacy 10px is ignored; the old input structure is strictly read-only.
func videoSourceDir(root string) string {
	video := filepath.Join(root, "VideoUntertitel")
	safe(root, video, true)
	old := filepath.Join(video, "11px")
	flatCount := 0
	for _, d := range M.Discs {
		if exists(filepath.Join(video, d.Name)) {
			flatCount++
		}
	}
	legacy := exists(old)
	req(!(legacy && flatCount > 0),
		"Mehrdeutige Videountertitel-Struktur: alte und neue Dateien vorhanden. Nichts geändert.")
	if legacy {
		safe(root, old, true)
		for _, d := range M.Discs {
			safe(root, filepath.Join(old, d.Name), false)
		}
		return old
	}
	req(flatCount == len(M.Discs), "Videountertitel-CDs fehlen oder sind unvollständig. Bitte deutsche GOG-Fassung prüfen.")
	for _, d := range M.Discs {
		safe(root, filepath.Join(video, d.Name), false)
	}
	return video
}

func conflictGuard(root, overlay string) {
	names := []string{M.EXEname, M.RSPname, "DIALOGUE.IDX"}
	if Q != nil {
		names = append(names, Q.Alias)
	}
	for _, pa := range []string{root, overlay} {
		for _, name := range names {
			req(!exists(filepath.Join(pa, name)), "Konflikt mit vorhandener Datei: %s", filepath.Join(pa, name))
		}
	}
	// Even an upgrade in a different mode must not be overwritten.
	for _, name := range []string{output,
		"Harvester_Deutsch_Staging_mit_Videountertiteln.cmd",
		"Harvester_Deutsch_Staging_ohne_Videountertitel.cmd",
		"Harvester_Deutsch_Staging_mit_11px_Videountertiteln.cmd",
		"Harvester_Deutsch_Staging_mit_10px_Videountertiteln.cmd"} {
		req(!exists(filepath.Join(root, name)), "Upgrade/Datei existiert bereits: %s. Nichts überschrieben.", name)
	}
	entries, e := os.ReadDir(root)
	must(e)
	for _, item := range entries {
		name := strings.ToLower(item.Name())
		req(!strings.HasPrefix(name, ".u018-pending-") && !strings.HasPrefix(name, ".u018d-pending-") && !strings.HasPrefix(name, strings.ToLower(pendingPrefix)),
			"Unvollständige frühere Staging-Installation gefunden. Nichts gelöscht: %s", item.Name())
	}
}

func build(root string, modes []string) (Report, error) {
	return buildProgress(root, modes, func(p Progress) { fmt.Printf("[%d/%d] %s\n", p.Done, p.Total, p.Text) })
}
func buildProgress(root string, modes []string, notify func(Progress)) (report Report, err error) {
	var work string
	var committed []string
	total := 2*len(modes)*len(M.Discs) + 3
	done := 0
	progress := func(text string) {
		if notify != nil {
			notify(Progress{done, total, text})
		}
	}
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("%v", v)
		}
		if err != nil {
			for i := len(committed) - 1; i >= 0; i-- {
				if e := os.RemoveAll(committed[i]); e != nil {
					err = errors.Join(err, fmt.Errorf("Rueckbau %s: %w", committed[i], e))
				}
			}
		}
		if work != "" {
			if e := os.RemoveAll(work); e != nil {
				warning := fmt.Errorf("Temporärer Arbeitsordner konnte nicht entfernt werden: %s: %w", work, e)
				if err != nil {
					err = errors.Join(err, warning)
				}
				progress("Hinweis: " + warning.Error())
			}
		}
	}()
	must(checkDOSBoxClosed())
	root = checkedRoot(root)
	var e error
	step := func(text string) { done++; progress(text) }
	progress("Prüfe Spielordner, DOSBox und Patchvoraussetzungen ...")
	get := func(rel string, dir bool) string {
		return safe(root, filepath.Join(root, filepath.FromSlash(rel)), dir)
	}
	req(exists(filepath.Join(root, "DOSBox-Staging", "dosbox.exe")), "DOSBox Staging fehlt. ZIP von %s entpacken, den enthaltenen Ordner in den Spielordner verschieben und in DOSBox-Staging umbenennen. dosbox.exe muss direkt darin liegen.", website)
	get("DOSBox-Staging/dosbox.exe", false)
	get("dosbox_harvester.conf", false)
	overlay := get("cloud_saves", true)
	exePath := get("HARVEST.EXE", false)
	conflictGuard(root, overlay)
	originalEXE := read(exePath)
	exe := exePatch(originalEXE)
	rspPath := get("DIALOG.RSP", false)
	overlayRSP := get("cloud_saves/DIALOG.RSP", false)
	originalRSP := read(rspPath)
	req(bytes.Equal(originalRSP, read(overlayRSP)), "DIALOG.RSP im Hauptordner und cloud_saves unterscheiden sich")
	rsp := delta(originalRSP, M.RSP1)
	var menu, originalMenu, overlayMenu []byte
	if Q != nil {
		originalMenu = read(get("MENU.INI", false))
		overlayMenu = read(get("cloud_saves/MENU.INI", false))
		menu = menuData(originalMenu)
		req(bytes.Equal(menu, menuData(overlayMenu)), "Menue-Dateien unterscheiden sich")
	}
	step("Spielbasis geprüft.")
	launch := map[string]string{}
	targets := []string{output, M.EXEname, M.RSPname}
	if Q != nil {
		targets = append(targets, Q.Alias)
	}
	seen := map[string]bool{}
	req(len(modes) > 0, "Keine Untertitelvariante ausgewaehlt")
	for _, mode := range modes {
		spec, ok := M.Modes[mode]
		_, supported := layouts[mode]
		req(ok && supported && !seen[mode], "Ungültige oder doppelte Startvariante")
		seen[mode] = true
		launch[mode] = "Harvester_Deutsch_Staging_" + spec.Label + ".cmd"
		targets = append(targets, launch[mode])
	}
	for _, t := range targets {
		req(!exists(filepath.Join(root, t)), "Upgrade/Datei existiert bereits: %s. Nichts ueberschrieben.", t)
	}
	var sources []Source
	needed := int64(8 * 1024 * 1024)
	for _, mode := range modes {
		dir := root
		if mode == activeMode {
			dir = videoSourceDir(root)
		}
		for _, disc := range M.Discs {
			progress("Prüfe " + layouts[mode].Label + " – " + disc.Name + " ...")
			path := safe(root, filepath.Join(dir, disc.Name), false)
			f, e := os.Open(path)
			must(e)
			func() {
				defer f.Close()
				replacements(f, disc)
				s, e := f.Stat()
				must(e)
				h := span(f, 0, s.Size())
				sources = append(sources, Source{mode, disc, path, s.Size(), h})
				needed += s.Size() + 2*1024*1024
			}()
			step("Geprüft: " + layouts[mode].Label + " – " + disc.Name)
		}
	}
	free, e := freeBytes(root)
	must(e)
	req(uint64(needed) <= free, "Nicht genug freier Speicherplatz. Benoetigt ca. %.2f GiB, frei %.2f GiB.", float64(needed)/(1<<30), float64(free)/(1<<30))
	work, e = os.MkdirTemp(root, pendingPrefix)
	must(e)
	out := filepath.Join(work, output)
	must(os.Mkdir(out, 0700))
	report = Report{reportSchema, hash(originalEXE), hash(exe), hash(rsp), "cloud_saves", true, false, map[string]map[string]ISOReport{}}
	for _, s := range sources {
		progress("Erstelle und prüfe " + layouts[s.Mode].Label + " – " + s.Disc.Name + " ...")
		if report.Modes[layouts[s.Mode].Directory] == nil {
			report.Modes[layouts[s.Mode].Directory] = map[string]ISOReport{}
		}
		report.Modes[layouts[s.Mode].Directory][s.Disc.Name] = patchISO(s, filepath.Join(out, layouts[s.Mode].Directory, s.Disc.Name))
		step("Fertig: " + layouts[s.Mode].Label + " – " + s.Disc.Name)
	}
	writeNew(filepath.Join(out, "dosbox_harvester_staging.conf"), asciiConf(C.Staging))
	for _, mode := range modes {
		c := configuration(mode)
		writeNew(filepath.Join(out, layouts[mode].Conf), asciiConf(c.Conf))
		writeNew(filepath.Join(work, launch[mode]), asciiConf(c.Launcher))
	}
	writeNew(filepath.Join(work, M.EXEname), exe)
	writeNew(filepath.Join(work, M.RSPname), rsp)
	if Q != nil {
		writeNew(filepath.Join(work, Q.Alias), menu)
	}
	jb, e := json.MarshalIndent(report, "", "  ")
	must(e)
	writeNew(filepath.Join(out, proofName), jb)
	step("Startdateien und Prüfnachweis erstellt.")
	must(checkDOSBoxClosed())
	req(fileHash(exePath) == hash(originalEXE) && fileHash(rspPath) == hash(originalRSP) &&
		fileHash(overlayRSP) == hash(originalRSP), "Spielbasis hat sich während der Installation geändert")
	if Q != nil {
		req(fileHash(get("MENU.INI", false)) == hash(originalMenu) && fileHash(get("cloud_saves/MENU.INI", false)) == hash(overlayMenu) && !exists(filepath.Join(overlay, Q.Alias)), "Menue-Quelle/Overlay veraendert")
	}
	for _, x := range sources {
		req(fileHash(x.Path) == x.SHA, "CD-Quelle wurde während der Installation geändert")
	}
	progress("Übernehme geprüfte Dateien in den Spielordner ...")
	for _, t := range targets {
		dst := filepath.Join(root, t)
		req(!exists(dst), "Ziel erschien waehrend Installation: %s", dst)
		must(renameNew(filepath.Join(work, t), dst))
		committed = append(committed, dst)
	}
	step("Installation erfolgreich.")
	return report, nil
}

func modesFrom(s string) []string {
	if s == "alle" || s == "all" {
		return []string{"11px", "ohne"}
	}
	parts := strings.Split(s, ",")
	for i, part := range parts {
		if part == "mit" {
			parts[i] = "11px"
		}
	}
	return parts
}
func initResources() {
	must(json.Unmarshal(manifestBytes, &M))
	must(json.Unmarshal(configBytes, &C))
	loadMenuPatch()
}
func runCLI() (code int) {
	var pause func()
	defer func() {
		if v := recover(); v != nil {
			fmt.Fprintln(os.Stderr, "FEHLER:", v)
			code = 1
		}
		if pause != nil {
			pause()
		}
	}()
	initResources()
	root := flag.String("root", "", "Pfad zur deutschen GOG-Installation")
	modes := flag.String("modes", "", "mit, ohne oder alle")
	yes := flag.Bool("yes", false, "Nichtinteraktive Installation")
	flag.Parse()
	fmt.Println("HARVESTER - Optionales DOSBox-Staging-Upgrade")
	fmt.Println("Voraussetzung: installierte deutsche GOG-Uebersetzung und DOSBox Staging Portable (Windows x64). Getestet mit 0.83.1; neuere Versionen sind nicht ausgeschlossen.")
	fmt.Println("Offizielle Webseite (nur Text):", website)
	fmt.Println("DOSBox-Staging-ZIP entpacken, enthaltenen Ordner in den deutschen Spielordner verschieben und in DOSBox-Staging umbenennen; dosbox.exe muss direkt darin liegen.")
	fmt.Println("Kein Download, keine Netzwerkverbindung, keine Python-Installation erforderlich.")
	fmt.Println("GOG-Dateien und cloud_saves bleiben unangetastet. DOSBox vorher beenden. Spielstaende vorsichtshalber sichern.")
	reader := bufio.NewReader(os.Stdin)
	ask := func(prompt string) string {
		fmt.Print(prompt)
		s, e := reader.ReadString('\n')
		if e != nil && len(s) == 0 {
			return ""
		}
		return strings.TrimSpace(s)
	}
	if !*yes {
		pause = func() { ask("\nEnter zum Beenden ...") }
		if *root == "" {
			ex, e := os.Executable()
			must(e)
			def := filepath.Dir(ex)
			r := ask("Deutscher Spielordner [" + def + "]: ")
			if r == "" {
				r = def
			}
			*root = strings.Trim(r, "\"")
		}
		if *modes == "" {
			fmt.Println("Untertitelvarianten: 1 = mit Videountertiteln (empfohlen), 2 = ohne Videountertitel, 3 = beide (mehr Speicherplatz)")
			r := ask("Auswahl [1]: ")
			switch r {
			case "", "1":
				*modes = "mit"
			case "2":
				*modes = "ohne"
			case "3":
				*modes = "alle"
			default:
				req(false, "Ungueltige Auswahl")
			}
		}
		fmt.Println("Ziel:", *root, "| Varianten:", *modes)
		r := ask("Staging-Zusatzinstallation starten? (J/N): ")
		if strings.ToLower(r) != "j" && strings.ToLower(r) != "ja" {
			fmt.Println("Abgebrochen. Keine Aenderungen.")
			return 0
		}
	} else {
		req(*root != "" && *modes != "", "--yes erfordert --root und --modes")
	}
	_, err := build(*root, modesFrom(*modes))
	if err != nil {
		fmt.Fprintln(os.Stderr, "INSTALLATION FEHLGESCHLAGEN:", err)
		return 1
	}
	fmt.Println("Installation erfolgreich. Pruefnachweis: StagingUpgrade\\" + proofName)
	fmt.Println("Starte die gewuenschte Harvester_Deutsch_Staging_*.cmd. Die bisherigen GOG-Starter bleiben verwendbar.")
	return 0
}
func main() { os.Exit(platformMain()) }
