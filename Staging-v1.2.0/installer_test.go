package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Measured from the unchanged U018c Linux test build on the exact same fixture.
const baselineJSON = `{"DIALDE.RSP":"5f1738d89061adf7a33b51c5c97145a0ee5bc3df4305465e76011b0f22c0ad44","HARVSTDE.EXE":"52b3608d51dc77debfd7e28bb5668a55e15752a67e9af60e82e6f2661e442b1c","Harvester_Deutsch_Staging_mit_Videountertiteln.cmd":"8c76d22ff6218cc502842ab74580e5448f701fd14ea10822b55cdfd5aaee64a9","Harvester_Deutsch_Staging_ohne_Videountertitel.cmd":"eba637fefed4ac91add3c9e78658210316444a315e3067af72bea126d7b18e8f","StagingUpgrade/11px/HARVEST.DAT":"1afb1dfdec9fc7f6c08759318d6d0d5c6b0040e4150c0e584f7a9405617f9e91","StagingUpgrade/11px/HARVEST3.DAT":"f2389a4651e1d573a43b7d3671eb6020bfdcf39fa66a93d79997e068f46e2dfc","StagingUpgrade/11px/HARVEST4.DAT":"1b7e292cf6cd226bf71697592db5724e1c454ae07c4c9bc4646b6286ad0fda23","StagingUpgrade/U018c_Pruefnachweis.json":"07a6e223fa2b9db6e216edd2eabf69462da9760552142a621f0f028219b751a0","StagingUpgrade/dosbox_harvester_staging.conf":"aa8085c6d5208bcfae09b9fa9599bfd02b5573828a975d8694cfb9420ea9fc43","StagingUpgrade/harvester_11px.conf":"2b5d81701cb2b5bc74220224dda0eb46f92e55bf63af0b5e0e0292d049f8ae37","StagingUpgrade/harvester_ohne.conf":"751dc86d589819d82ad1f21515f09931da7b3bc477268772c87f068136c73b75","StagingUpgrade/ohne/HARVEST.DAT":"cd54ddd26cc80ee1343a4aac28ea1d57d44099e33250f82185dfe45bada800e0","StagingUpgrade/ohne/HARVEST3.DAT":"3fe2c9357eee23d9687d78bbdaa12fda4f5d6e878e19aaac3e9e685e69046256","StagingUpgrade/ohne/HARVEST4.DAT":"3b45b8b67f1dff7751ff953caaf4b30fee7653e88b0b3ebfe212778c0fe1022f"}`

func assertParity(t *testing.T, root string, before, after map[string]string) {
	t.Helper()
	var baseline map[string]string
	must(json.Unmarshal([]byte(baselineJSON), &baseline))
	added := newFiles(before, after)
	if len(added) != 14 {
		t.Fatalf("expected 13 game/start files + proof, got %v", added)
	}
	for old, want := range baseline {
		if strings.HasSuffix(old, "U018c_Pruefnachweis.json") {
			continue
		}
		newPath := old
		for mode, layout := range layouts {
			newPath = strings.Replace(newPath, "StagingUpgrade/"+mode+"/", "StagingUpgrade/"+layout.Directory+"/", 1)
			newPath = strings.Replace(newPath, "StagingUpgrade/harvester_"+mode+".conf", "StagingUpgrade/"+layout.Conf, 1)
		}
		got, ok := added[newPath]
		if !ok {
			t.Fatalf("missing output %s", newPath)
		}
		if strings.HasSuffix(old, ".conf") || strings.HasSuffix(old, ".cmd") {
			b := read(filepath.Join(root, filepath.FromSlash(newPath)))
			s := string(b)
			for mode, layout := range layouts {
				s = strings.ReplaceAll(s, `StagingUpgrade\`+layout.Directory+`\`, `StagingUpgrade\`+mode+`\`)
				s = strings.ReplaceAll(s, layout.Conf, "harvester_"+mode+".conf")
			}
			got = hash([]byte(s))
		}
		if got != want {
			t.Fatalf("U018c parity mismatch: %s (%s != %s)", old, got, want)
		}
	}
	for k := range added {
		if strings.Contains(k, "11px") || strings.Contains(k, "10px") {
			t.Fatal("visible historical mode:", k)
		}
	}
	if _, ok := added["StagingUpgrade/Pruefnachweis.json"]; !ok {
		t.Fatal("neutral proof missing")
	}
	proof := read(filepath.Join(root, output, proofName))
	if strings.Contains(string(proof), "U018d") || strings.Contains(string(proof), `"11px"`) {
		t.Fatal("internal labels in proof")
	}
	assertUnchanged(t, before, after)
}
func TestBothLayoutsExactParity(t *testing.T) {
	for _, layout := range []string{"legacy", "flat"} {
		t.Run(layout, func(t *testing.T) {
			root := fixture(t, layout)
			before := snapshot(root)
			progress := []Progress{}
			rep, e := buildProgress(root, []string{activeMode, withoutMode}, func(p Progress) { progress = append(progress, p) })
			if e != nil {
				t.Fatal(e)
			}
			if rep.Schema != reportSchema || len(rep.Modes) != 2 || !rep.SourcesUnchanged || rep.SharedOverlay != "cloud_saves" {
				t.Fatalf("bad report %+v", rep)
			}
			for _, discs := range rep.Modes {
				if len(discs) != 3 {
					t.Fatal("missing CD")
				}
				for _, d := range discs {
					if d.Protected < 2 {
						t.Fatal("protected resources not verified")
					}
				}
			}
			if len(progress) < 14 || progress[0].Done != 0 || progress[len(progress)-1].Done != 15 || progress[len(progress)-1].Total != 15 {
				t.Fatal("bad progress", progress)
			}
			for i, p := range progress {
				if i > 0 && p.Done < progress[i-1].Done {
					t.Fatal("regressing progress")
				}
			}
			assertParity(t, root, before, snapshot(root))
			installed := snapshot(root)
			if _, e = buildProgress(root, []string{activeMode}, nil); e == nil {
				t.Fatal("overwrite permitted")
			}
			if !reflect.DeepEqual(installed, snapshot(root)) {
				t.Fatal("overwrite rejection modified files")
			}
		})
	}
}
func TestSingleModes(t *testing.T) {
	for _, layout := range []string{"legacy", "flat"} {
		for _, mode := range []string{activeMode, withoutMode} {
			t.Run(layout+"/"+mode, func(t *testing.T) {
				root := fixture(t, layout)
				before := snapshot(root)
				rep, e := buildProgress(root, []string{mode}, nil)
				if e != nil {
					t.Fatal(e)
				}
				if len(rep.Modes) != 1 || len(rep.Modes[layouts[mode].Directory]) != 3 {
					t.Fatal("wrong variant")
				}
				after := snapshot(root)
				assertUnchanged(t, before, after)
				added := newFiles(before, after)
				if len(added) != 9 {
					t.Fatalf("expected 8 files + proof, got %d", len(added))
				}
				for _, d := range M.Discs {
					if _, ok := added["StagingUpgrade/"+layouts[mode].Directory+"/"+d.Name]; !ok {
						t.Fatal("missing selected CD", d.Name)
					}
				}
				for _, other := range []string{activeMode, withoutMode} {
					if other != mode && exists(filepath.Join(root, output, layouts[other].Directory)) {
						t.Fatal("unselected CD directory created")
					}
				}
			})
		}
	}
}
func TestFailuresLeaveInputsUntouched(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(string)
		modes   []string
	}{
		{"ambiguous layouts", func(r string) {
			p := filepath.Join(r, "VideoUntertitel", "11px")
			must(os.Mkdir(p, 0700))
			must(os.WriteFile(filepath.Join(p, "HARVEST.DAT"), []byte("ambiguous"), 0600))
		}, []string{activeMode}},
		{"partial flat CDs", func(r string) { must(os.Remove(filepath.Join(r, "VideoUntertitel", "HARVEST3.DAT"))) }, []string{activeMode}},
		{"damaged CD", func(r string) {
			must(os.WriteFile(filepath.Join(r, "VideoUntertitel", "HARVEST3.DAT"), []byte("not an ISO"), 0600))
		}, []string{activeMode}},
		{"valid ISO wrong IDX", func(r string) {
			p := filepath.Join(r, "VideoUntertitel", "HARVEST.DAT")
			f, e := os.Open(p)
			must(e)
			x := scan(f)["DIALOGUE.IDX"]
			must(f.Close())
			b := read(p)
			b[x.Pos] ^= 0xff
			must(os.WriteFile(p, b, 0600))
		}, []string{activeMode}},
		{"wrong EXE", func(r string) { must(os.WriteFile(filepath.Join(r, "HARVEST.EXE"), []byte("English/changed"), 0600)) }, []string{activeMode}},
		{"RSP overlay conflict", func(r string) {
			must(os.WriteFile(filepath.Join(r, "cloud_saves", "DIALOG.RSP"), []byte("changed"), 0600))
		}, []string{activeMode}},
		{"old starter", func(r string) {
			must(os.WriteFile(filepath.Join(r, "Harvester_Deutsch_Staging_mit_11px_Videountertiteln.cmd"), []byte("keep"), 0600))
		}, []string{withoutMode}},
		{"pending old upgrade", func(r string) {
			must(os.Mkdir(filepath.Join(r, ".U018-pending-legacy"), 0700))
			must(os.WriteFile(filepath.Join(r, ".U018-pending-legacy", "KEEP"), []byte("keep"), 0600))
		}, []string{activeMode}},
		{"pending new upgrade", func(r string) {
			must(os.Mkdir(filepath.Join(r, ".U018d-pending-new"), 0700))
			must(os.WriteFile(filepath.Join(r, ".U018d-pending-new", "KEEP"), []byte("keep"), 0600))
		}, []string{activeMode}},
		{"neutral pending upgrade", func(r string) {
			must(os.Mkdir(filepath.Join(r, pendingPrefix+"new"), 0700))
			must(os.WriteFile(filepath.Join(r, pendingPrefix+"new", "KEEP"), []byte("keep"), 0600))
		}, []string{activeMode}},
		{"existing upgrade", func(r string) {
			must(os.Mkdir(filepath.Join(r, output), 0700))
			must(os.WriteFile(filepath.Join(r, output, "KEEP"), []byte("keep"), 0600))
		}, []string{activeMode}},
		{"loose IDX", func(r string) { must(os.WriteFile(filepath.Join(r, "DIALOGUE.IDX"), []byte("keep"), 0600)) }, []string{activeMode}},
		{"overlay EXE", func(r string) { must(os.WriteFile(filepath.Join(r, "cloud_saves", M.EXEname), []byte("keep"), 0600)) }, []string{activeMode}},
		{"missing portable", func(r string) { must(os.Remove(filepath.Join(r, "DOSBox-Staging", "dosbox.exe"))) }, []string{activeMode}},
		{"invalid mode", func(string) {}, []string{"10px"}},
		{"duplicate mode", func(string) {}, []string{activeMode, activeMode}},
		{"no modes", func(string) {}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := fixture(t, "flat")
			c.prepare(root)
			before := snapshot(root)
			if _, e := buildProgress(root, c.modes, nil); e == nil {
				t.Fatal("expected rejection")
			}
			if !reflect.DeepEqual(before, snapshot(root)) {
				t.Fatal("changed files after rejection")
			}
		})
	}
}
func TestCommitCollisionRollback(t *testing.T) {
	root := fixture(t, "flat")
	before := snapshot(root)
	collision := filepath.Join(root, M.EXEname)
	wrote := false
	_, e := buildProgress(root, []string{activeMode}, func(p Progress) {
		if strings.HasPrefix(p.Text, "Übernehme") && !wrote {
			must(os.WriteFile(collision, []byte("foreign concurrent file"), 0600))
			wrote = true
		}
	})
	if e == nil || !wrote {
		t.Fatal("expected commit conflict", e)
	}
	after := snapshot(root)
	assertUnchanged(t, before, after)
	if len(newFiles(before, after)) != 1 || string(read(collision)) != "foreign concurrent file" || exists(filepath.Join(root, output)) {
		t.Fatal("rollback deleted a foreign file or left partial installation")
	}
	entries, err := os.ReadDir(root)
	must(err)
	for _, d := range entries {
		if strings.HasPrefix(d.Name(), pendingPrefix) {
			t.Fatal("scratch not removed")
		}
	}
}
func TestVerifiedDetection(t *testing.T) {
	a := fixture(t, "flat")
	b := fixture(t, "legacy")
	if !verifiedGermanFolder(a) || !verifiedGermanFolder(b) {
		t.Fatal("valid folder refused")
	}
	if detectGermanFolder([]string{a, a}) != a {
		t.Fatal("same folder counted twice")
	}
	if detectGermanFolder([]string{a, b}) != "" {
		t.Fatal("ambiguous selection")
	}
	must(os.WriteFile(filepath.Join(b, "HARVEST.EXE"), []byte("wrong"), 0600))
	if verifiedGermanFolder(b) || detectGermanFolder([]string{b, a}) != a {
		t.Fatal("unverified candidate accepted")
	}
}
func TestCommonInstallCandidates(t *testing.T) {
	a := fixture(t, "flat")
	drive := t.TempDir()
	dst := filepath.Join(drive, "Games", "Harvester GOG Deutsch")
	must(os.MkdirAll(filepath.Dir(dst), 0700))
	must(os.Rename(a, dst))
	if got := detectGermanFolder(commonInstallCandidates([]string{drive})); got != dst {
		t.Fatal("Games folder not detected", got)
	}
	// Foreign/English installation with the same folder name is not accepted.
	other := filepath.Join(drive, "Spiele", "Harvester GOG Deutsch")
	must(os.MkdirAll(other, 0700))
	must(os.WriteFile(filepath.Join(other, "HARVEST.EXE"), []byte("wrong"), 0600))
	if got := detectGermanFolder(commonInstallCandidates([]string{drive})); got != dst {
		t.Fatal("unverified match", got)
	}
}
func TestModeParser(t *testing.T) {
	if !reflect.DeepEqual(modesFrom("mit"), []string{activeMode}) || !reflect.DeepEqual(modesFrom("alle"), []string{activeMode, withoutMode}) ||
		!reflect.DeepEqual(modesFrom("11px"), []string{activeMode}) {
		t.Fatal("CLI mode compatibility")
	}
}

func TestLinkedVideoSourceRefused(t *testing.T) {
	root := fixture(t, "flat")
	p := filepath.Join(root, "VideoUntertitel", "HARVEST.DAT")
	dst := filepath.Join(t.TempDir(), "foreign.dat")
	must(os.Rename(p, dst))
	if e := os.Symlink(dst, p); e != nil {
		t.Skip("Symlink creation unavailable:", e)
	}
	before := snapshot(root)
	foreign := fileHash(dst)
	if _, e := buildProgress(root, []string{activeMode}, nil); e == nil {
		t.Fatal("symlink accepted")
	}
	if !reflect.DeepEqual(before, snapshot(root)) || fileHash(dst) != foreign {
		t.Fatal("linked source or foreign file changed")
	}
}
func TestLegacyIncompleteRejected(t *testing.T) {
	root := fixture(t, "legacy")
	must(os.Remove(filepath.Join(root, "VideoUntertitel", "11px", "HARVEST4.DAT")))
	before := snapshot(root)
	if _, e := buildProgress(root, []string{activeMode}, nil); e == nil {
		t.Fatal("incomplete legacy set accepted")
	}
	if !reflect.DeepEqual(before, snapshot(root)) {
		t.Fatal("failed preflight wrote files")
	}
}
func TestNoVideoModeDoesNotRequireVideoFolder(t *testing.T) {
	root := fixture(t, "flat")
	must(os.RemoveAll(filepath.Join(root, "VideoUntertitel")))
	before := snapshot(root)
	if _, e := buildProgress(root, []string{withoutMode}, nil); e != nil {
		t.Fatal(e)
	}
	assertUnchanged(t, before, snapshot(root))
}
