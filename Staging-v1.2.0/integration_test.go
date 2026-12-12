package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func rejects(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected rejection")
		}
	}()
	fn()
}
func menuFixture() []byte {
	b := []byte("[menu]\r\nExit=Schlie\xdfen\r\nother=Thema\r\n")
	return append(b, bytes.Repeat([]byte(" "), 825-len(b))...)
}
func xfileFixture(names []string, blobs [][]byte) ([]byte, []byte) {
	var idx, inner []byte
	for i, name := range names {
		b := blobs[i]
		r := make([]byte, 148)
		copy(r, []byte("XFLE"))
		copy(r[4:], []byte(name))
		binary.LittleEndian.PutUint32(r[132:], uint32(len(inner)+148))
		binary.LittleEndian.PutUint32(r[136:], uint32(len(b)))
		binary.LittleEndian.PutUint32(r[144:], uint32(len(b)))
		idx = append(idx, r...)
		inner = append(inner, r...)
		inner = append(inner, b...)
	}
	return idx, inner
}
func localMenu(t *testing.T, name string) []byte {
	t.Helper()
	p := os.Getenv("HARVESTER_MENU_ZIP")
	if p == "" {
		t.Skip("Local references required")
	}
	z, e := zip.OpenReader(p)
	must(e)
	defer z.Close()
	for _, f := range z.File {
		if f.Name == name {
			r, e := f.Open()
			must(e)
			defer r.Close()
			b, e := io.ReadAll(r)
			must(e)
			return b
		}
	}
	t.Fatal(name)
	return nil
}
func localRef(t *testing.T, name string) []byte {
	t.Helper()
	p := os.Getenv("HARVESTER_REFERENCE")
	if p == "" {
		t.Skip("Local references required")
	}
	return read(filepath.Join(p, name))
}
func withRealRecipes(t *testing.T) {
	t.Helper()
	m, c, q := M, C, Q
	t.Cleanup(func() { M, C, Q = m, c, q })
	initResources()
}
func TestPinnedExeChains(t *testing.T) {
	withRealRecipes(t)
	b := localRef(t, "GOG_DE.exe")
	g := b
	for _, p := range Q.GOG {
		g = menuExe(g, p, false)
	}
	req(bytes.Equal(normalizeGOG(g), b), "GOG normalization mismatch")
	a := exePatch(b)
	z := exePatch(g)
	if !bytes.Equal(a, z) || hash(a) != Q.Staging[2].TargetSHA {
		t.Fatal("Staging output differs by GOG generation")
	}
	if !bytes.Contains(a, []byte("mnde.ini\x00")) || bytes.Contains(a, []byte("menu.ini\x00")) {
		t.Fatal("menu alias")
	}
	for i := 1; i <= 25; i++ {
		want := []byte("SPIEL " + string([]byte{byte('0' + i/10), byte('0' + i%10), 0}))
		if bytes.Count(a, want) != 1 {
			t.Fatal(i)
		}
	}
	bad := bytes.Clone(g)
	bad[0] ^= 1
	rejects(t, func() { exePatch(bad) })
}
func TestPinnedFonts(t *testing.T) {
	withRealRecipes(t)
	for _, f := range M.Fonts {
		t.Run(f.Path, func(t *testing.T) {
			b := localRef(t, filepath.Base(f.Path)+".de")
			out := patchMenuFont(b, f)
			want := f.TargetSHA
			for _, s := range Q.Fonts {
				if f.Path == s.Path {
					want = s.TargetSHA
					if !bytes.Equal(patchMenuFont(out, f), out) {
						t.Fatal("new GOG font differs")
					}
				}
			}
			if f.Path == Q.DialogFont.Path {
				want = Q.DialogFont.TargetSHA
			}
			if hash(out) != want {
				t.Fatal("wrong font target")
			}
			bad := bytes.Clone(b)
			bad[0] ^= 1
			rejects(t, func() { patchMenuFont(bad, f) })
		})
	}
}
func TestMenuAliasAndNormalization(t *testing.T) {
	withRealRecipes(t)
	b := menuFixture()
	Q.MenuSHA = hash(b)
	z := menuData(b)
	if !bytes.Equal(z, menuData(z)) || !bytes.Contains(z, []byte("other=Oder:\r\n")) {
		t.Fatal("menu")
	}
	bad := bytes.Clone(z)
	bad[0] ^= 1
	rejects(t, func() { menuData(bad) })
}
func TestIntegratedOldAndNewGOG(t *testing.T) {
	// Actual checked EXE, CFT and bitmap inputs; synthetic IDX/RSP, menu and ISO layout.
	// No copyrighted reference data is included in this source package.
	for _, tc := range []struct {
		name, layout string
		newGOG       bool
	}{{"old-legacy", "legacy", false}, {"old-flat", "flat", false}, {"new-flat", "flat", true}} {
		t.Run(tc.name, func(t *testing.T) {
			withRealRecipes(t)
			r := t.TempDir()
			put := func(rel string, b []byte) {
				p := filepath.Join(r, filepath.FromSlash(rel))
				must(os.MkdirAll(filepath.Dir(p), 0700))
				must(os.WriteFile(p, b, 0600))
			}
			g := localRef(t, "GOG_DE.exe")
			if tc.newGOG {
				for _, p := range Q.GOG {
					g = menuExe(g, p, false)
				}
			}
			put("HARVEST.EXE", g)
			rsp := []byte("German synthetic dialog 1")
			rsp3 := []byte("German synthetic dialog 3")
			idx := []byte("German synthetic IDX")
			M.RSP1 = deltaSpec(rsp, append(bytes.Clone(rsp), []byte(" fixed")...), len(rsp))
			M.RSP3 = deltaSpec(rsp3, append(bytes.Clone(rsp3), []byte(" fixed")...), len(rsp3))
			M.IDX = deltaSpec(idx, append(bytes.Clone(idx), []byte(" fixed")...), len(idx))
			put("DIALOG.RSP", rsp)
			put("cloud_saves/DIALOG.RSP", rsp)
			put("cloud_saves/KEEP.SAV", []byte("protected game save"))
			put("dosbox_harvester.conf", []byte("config"))
			put("DOSBox-Staging/dosbox.exe", []byte("emulator"))
			menu := menuFixture()
			Q.MenuSHA = hash(menu)
			if tc.newGOG {
				menu = menuData(menu)
			}
			put("MENU.INI", menu)
			put("cloud_saves/MENU.INI", menu)
			bitmap := localMenu(t, "SAVEGAME.BM")
			if tc.newGOG {
				bitmap = apply(bitmap, Q.SaveBitmap.Edits)
			}
			ix, inner := xfileFixture([]string{Q.SaveBitmap.Path, "1:/GRAPHIC/OTHER/LOADGAME.BM", "1:/KEEP"}, [][]byte{bitmap, localMenu(t, "LOADGAME.BM"), []byte("protected native")})
			fonts := map[string][]byte{}
			for _, f := range M.Fonts {
				b := localRef(t, filepath.Base(f.Path)+".de")
				if tc.newGOG && strings.Contains(f.Path, "MEDFONT") {
					b = patchMenuFont(b, f)
				}
				fonts[f.Path] = b
			}
			for _, d := range M.Discs {
				for _, mode := range []string{withoutMode, activeMode} {
					files := map[string][]byte{"DIALOGUE.IDX": idx, "INDEX.001": ix, "HARVEST.DAT": inner, "GRAPHIC/FST/C001.FST": []byte("protected film " + mode + d.Name)}
					for k, b := range fonts {
						files[k] = b
					}
					if d.RSP == "rsp_cd1" {
						files["DIALOG.RSP"] = rsp
						files["MENU.INI"] = menu
					}
					if d.RSP == "rsp_cd3" {
						files["DIALOG.RSP"] = rsp3
					}
					rel := d.Name
					if mode == activeMode {
						rel = "VideoUntertitel/" + d.Name
						if tc.layout == "legacy" {
							rel = "VideoUntertitel/11px/" + d.Name
						}
					}
					put(rel, makeISO(files))
				}
			}
			before := snapshot(r)
			if !verifiedGermanFolder(r) {
				t.Fatal("folder not detected")
			}
			rep, e := buildProgress(r, []string{activeMode, withoutMode}, nil)
			if e != nil {
				t.Fatal(e)
			}
			after := snapshot(r)
			assertUnchanged(t, before, after)
			if len(newFiles(before, after)) != 15 || rep.TargetEXE != Q.Staging[2].TargetSHA || !bytes.Equal(read(filepath.Join(r, Q.Alias)), menuData(menu)) {
				t.Fatal("wrong final output")
			}
			if exists(filepath.Join(r, "cloud_saves", Q.Alias)) {
				t.Fatal("overlay changed")
			}
			for _, mode := range layouts {
				for _, d := range M.Discs {
					p := filepath.Join(r, output, mode.Directory, d.Name)
					f, e := os.Open(p)
					must(e)
					es := scan(f)
					for _, s := range Q.Fonts {
						if hash(entry(f, es[s.Path])) != s.TargetSHA {
							t.Fatal("font")
						}
					}
					if hash(entry(f, es[Q.DialogFont.Path])) != Q.DialogFont.TargetSHA {
						t.Fatal("white font")
					}
					pos := locateSaveBitmap(f, es, Q.SaveBitmap.Path, int64(Q.SaveBitmap.Size))
					if hash(exact(f, pos, int64(Q.SaveBitmap.Size))) != Q.SaveBitmap.TargetSHA {
						t.Fatal("bitmap")
					}
					if d.Name == "HARVEST.DAT" {
						if !bytes.Equal(entry(f, es[Q.Alias]), menuData(menu)) {
							t.Fatal("menu alias")
						}
					}
					must(f.Close())
				}
				conf := read(filepath.Join(r, output, mode.Conf))
				if !bytes.Contains(conf, []byte(`mount C "..\cloud_saves" -t overlay`)) {
					t.Fatal("overlay changed")
				}
			}
			if _, e := buildProgress(r, []string{activeMode}, nil); e == nil {
				t.Fatal("overwrite permitted")
			}
			if len(newFiles(after, snapshot(r))) != 0 {
				t.Fatal("overwrite added files")
			}
		})
	}
}
