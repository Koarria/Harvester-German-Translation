package main

// Synthetic fixtures only. No original Harvester bytes or external tools.
import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func putBoth32(b []byte, at int, v int) {
	binary.LittleEndian.PutUint32(b[at:], uint32(v))
	binary.BigEndian.PutUint32(b[at+4:], uint32(v))
}

type node struct {
	name     string
	dir      bool
	data     []byte
	children map[string]*node
	sector   int
}

func makeISO(files map[string][]byte) []byte {
	root := &node{dir: true, children: map[string]*node{}}
	for path, b := range files {
		n := root
		parts := strings.Split(path, "/")
		for i, k := range parts {
			child := n.children[k]
			if child == nil {
				child = &node{name: k, dir: i < len(parts)-1, children: map[string]*node{}}
				n.children[k] = child
			}
			n = child
		}
		n.data = b
	}
	const sec = 2048
	ordered := []*node{}
	next := 20
	var assign func(*node)
	assign = func(n *node) {
		n.sector = next
		if n.dir {
			next++
		} else {
			next += (len(n.data) + sec - 1) / sec
		}
		ordered = append(ordered, n)
		names := []string{}
		for k := range n.children {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			assign(n.children[k])
		}
	}
	assign(root)
	image := make([]byte, next*sec)
	record := func(n *node, id string) []byte {
		size := 33 + len(id)
		if size%2 != 0 {
			size++
		}
		b := make([]byte, size)
		b[0] = byte(size)
		putBoth32(b, 2, n.sector)
		if n.dir {
			putBoth32(b, 10, sec)
			b[25] = 2
		} else {
			putBoth32(b, 10, len(n.data))
		}
		b[28] = 1
		b[31] = 1
		b[32] = byte(len(id))
		copy(b[33:], id)
		return b
	}
	pvd := image[16*sec : 17*sec]
	copy(pvd, []byte{1, 'C', 'D', '0', '0', '1', 1})
	putBoth32(pvd, 80, next)
	copy(pvd[156:], record(root, "\x00"))
	copy(image[17*sec:], []byte{255, 'C', 'D', '0', '0', '1', 1})
	for _, n := range ordered {
		at := n.sector * sec
		if !n.dir {
			copy(image[at:], n.data)
			continue
		}
		names := []string{}
		for k := range n.children {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			c := n.children[k]
			id := c.name
			if !c.dir {
				id += ";1"
			}
			r := record(c, id)
			copy(image[at:], r)
			at += len(r)
		}
	}
	return image
}
func deltaSpec(before, after []byte, offset int) Delta {
	return Delta{SourceSize: len(before), SourceSHA: hash(before), TargetSize: len(after), TargetSHA: hash(after),
		Edits: []Edit{{Offset: offset, Old: hex.EncodeToString(before[offset:]), New: hex.EncodeToString(after[offset:])}}}
}
func fixture(t *testing.T, layout string) string {
	t.Helper()
	oldM, oldC, oldQ := M, C, Q
	Q = nil // Explicit baseline parity fixtures; integration fixtures enable actual recipe.
	t.Cleanup(func() { M, C, Q = oldM, oldC, oldQ })
	// Read the exact same pinned configurations as the release.
	must(jsonUnmarshalFixture())
	root := t.TempDir()
	write := func(rel string, b []byte) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		must(os.MkdirAll(filepath.Dir(p), 0700))
		must(os.WriteFile(p, b, 0600))
	}
	exeBefore := []byte("HARVEST-FAKE-EXE-A")
	exeAfter := []byte("HARVEST-FAKE-EXE-B")
	M.EXEsize = len(exeBefore)
	M.Stages = []Stage{{Name: "U016 synthetic", Delta: deltaSpec(exeBefore, exeAfter, len(exeBefore)-1)}}
	rspBefore := []byte("German synthetic dialog 1")
	rspAfter := []byte("German synthetic dialog 1 corrected")
	M.RSP1 = deltaSpec(rspBefore, rspAfter, 7)
	rsp3Before := []byte("German synthetic dialog 3")
	M.RSP3 = deltaSpec(rsp3Before, []byte("German synthetic dialog 3 corrected"), 7)
	idxBefore := []byte("German synthetic IDX")
	M.IDX = deltaSpec(idxBefore, []byte("German synthetic IDX corrected"), 7)
	fontBefore := make([]byte, 1108+4)
	binary.LittleEndian.PutUint32(fontBefore[0x448:], 2)
	binary.LittleEndian.PutUint32(fontBefore[0x44c:], 2)
	copy(fontBefore[1108:], []byte{1, 2, 3, 4})
	fontAfter := bytes.Clone(fontBefore[:1108])
	binary.LittleEndian.PutUint16(fontAfter[0x42+2*0xdf:], 2)
	binary.LittleEndian.PutUint16(fontAfter[0x242+2*0xdf:], 1)
	binary.LittleEndian.PutUint32(fontAfter[0x448:], 3)
	fontAfter = append(fontAfter, 1, 2, 5, 3, 4, 6)
	for i := range M.Fonts {
		f := &M.Fonts[i]
		f.Delta = Delta{SourceSize: len(fontBefore), SourceSHA: hash(fontBefore), TargetSize: len(fontAfter), TargetSHA: hash(fontAfter)}
		f.Width = 2
		f.Height = 2
		f.GlyphWidth = 1
		f.Glyph = "0506"
	}
	write("HARVEST.EXE", exeBefore)
	write("DIALOG.RSP", rspBefore)
	write("cloud_saves/DIALOG.RSP", rspBefore)
	write("cloud_saves/USER.SAV", []byte("NEVER TOUCH THIS SAVE"))
	write("DOSBox-Staging/dosbox.exe", []byte("FAKE PORTABLE"))
	write("dosbox_harvester.conf", []byte("ORIGINAL GOG CONF"))
	write("dosbox_harvester_single.conf", []byte("ORIGINAL GOG SINGLE CONF"))
	write("Harvester_Deutsch_mit_Videountertiteln.cmd", []byte("ORIGINAL GOG START"))
	write("Harvester_Deutsch_ohne_Videountertitel.cmd", []byte("ORIGINAL GOG START"))
	write("VideoUntertitel/10px/KEEP.txt", []byte("historical reference must survive"))
	for _, disc := range M.Discs {
		for _, mode := range []string{"ohne", "11px"} {
			files := map[string][]byte{
				"DIALOGUE.IDX":         idxBefore,
				"GRAPHIC/FST/C001.FST": []byte("protected film " + mode + " " + disc.Name),
				"KEEP.BIN":             []byte("protected bitmap " + disc.Name),
			}
			for _, f := range M.Fonts {
				files[f.Path] = fontBefore
			}
			if disc.RSP == "rsp_cd1" {
				files["DIALOG.RSP"] = rspBefore
			}
			if disc.RSP == "rsp_cd3" {
				files["DIALOG.RSP"] = rsp3Before
			}
			path := disc.Name
			if mode == "11px" {
				path = "VideoUntertitel/" + disc.Name
				if layout == "legacy" {
					path = "VideoUntertitel/11px/" + disc.Name
				}
			}
			write(path, makeISO(files))
		}
	}
	return root
}
func snapshot(root string) map[string]string {
	result := map[string]string{}
	must(filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			rel, e := filepath.Rel(root, p)
			if e != nil {
				return e
			}
			result[filepath.ToSlash(rel)] = fileHash(p)
		}
		return nil
	}))
	return result
}
func newFiles(before, after map[string]string) map[string]string {
	result := map[string]string{}
	for k, v := range after {
		if _, ok := before[k]; !ok {
			result[k] = v
		}
	}
	return result
}
func assertUnchanged(t *testing.T, before, after map[string]string) {
	t.Helper()
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("protected file changed: %s", k)
		}
	}
}
func jsonUnmarshalFixture() error {
	if e := json.Unmarshal(manifestBytes, &M); e != nil {
		return e
	}
	return json.Unmarshal(configBytes, &C)
}
