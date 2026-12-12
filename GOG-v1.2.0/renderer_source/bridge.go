package main

// Internal G033 renderer-only bridge. The actual encoder/decoder is the
// unmodified, previously checked K010 render.go. No game installation logic.
import (
    "fmt"
    "os"
    "path/filepath"
)
func run() (status int) {
    defer func() {
        if e := recover(); e != nil {
            fmt.Fprintln(os.Stderr, "G033 renderer refused:", e)
            status = 1
        }
    }()
    must(len(os.Args)==10, "source mask plan output source_sha mask_sha plan_sha target_sha audio_sha")
    src, mask, plan, dst := os.Args[1], os.Args[2], os.Args[3], os.Args[4]
    paths := []string{src,mask,plan,dst}
    seen := map[string]bool{}
    for _,p := range paths {
        a,e:=filepath.Abs(p); chk(e)
        must(!seen[a], "input/output path collision")
        seen[a]=true
    }
    for _,p := range paths[:3] {
        info,e:=os.Lstat(p); chk(e)
        must(info.Mode().IsRegular(),"nonregular input")
    }
    b,m,p:=read(src),read(mask),read(plan)
    must(sha(b)==os.Args[5],"source SHA")
    must(sha(m)==os.Args[6],"mask SHA")
    must(sha(p)==os.Args[7],"plan SHA")
    must(newFST(b).audioSHA()==os.Args[9],"source PCM SHA")
    out:=render(b,m,p)
    must(sha(out)==os.Args[8],"target SHA")
    must(newFST(out).audioSHA()==os.Args[9],"target PCM SHA")
    f,e:=os.OpenFile(dst,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600); chk(e)
    success:=false
    defer func(){ if !success { f.Close(); os.Remove(dst) } }()
    n,e:=f.Write(out); chk(e); must(n==len(out),"short write")
    chk(f.Sync()); chk(f.Close()); success=true
    return 0
}
func main(){os.Exit(run())}
