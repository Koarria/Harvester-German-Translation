// Harvester ScummVM data-layout converter: native Windows/.NET Framework candidate.
// Port of ScummVM-v1.1.1, with no executable launching or game modification.
using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Reflection;
using System.Security.Cryptography;
using System.Text;
using System.Text.RegularExpressions;
using System.Web.Script.Serialization;
using System.Xml;
using System.Xml.Linq;

namespace Harvester.ScummVM {
internal sealed class Settings {
    internal readonly long ExeSize;
    internal readonly string ExeSha, ExeMd5, RulesSha, ManifestSha;
    internal readonly int[] Counts;
    internal readonly byte[] Rules, Manifest;
    internal Settings(long exeSize, string exeSha, string exeMd5, int[] counts,
        string rulesSha, string manifestSha, byte[] rules, byte[] manifest) {
        ExeSize=exeSize; ExeSha=exeSha; ExeMd5=exeMd5; Counts=(int[])counts.Clone();
        RulesSha=rulesSha; ManifestSha=manifestSha; Rules=(byte[])rules.Clone(); Manifest=(byte[])manifest.Clone();
    }
    static byte[] Resource(string name) {
        using (var s=Assembly.GetExecutingAssembly().GetManifestResourceStream(name)) {
            if(s==null) throw new InvalidDataException("Ressource fehlt: "+name);
            using(var m=new MemoryStream()) { s.CopyTo(m); return m.ToArray(); }
        }
    }
    internal static Settings Production() {
        return new Settings(1173079,
            "6a9f3844254c6b18900685f10a83ca146bc1eec1a396d68eb7dff16cd217e72c",
            "787e43b868ebfaca614010af3ab66b6d",new[]{330,135,112},
            "9b4262f270ab65e1e3dd346f6809ad52b95b135c1aca89bd9008b72f87d5cb1c",
            "6228ad6bca1cd380acfd3943b37aea654b0cebdd10261570cf2998c293087dd1",
            Resource("Regeln.xml"), Resource("VideoManifest.xml"));
    }
}
internal sealed class Extent {
    internal readonly string Path;
    internal readonly long Offset, Size;
    internal readonly bool Dir;
    internal Extent(string p,long offset,long size,bool dir) { Path=p; Offset=offset; Size=size; Dir=dir; }
}
internal sealed class Disc : IDisposable {
    internal readonly string Name;
    internal readonly int Number;
    internal readonly FileStream Stream;
    internal readonly SortedDictionary<string,Extent> Entries;
    internal readonly List<string> Pairs=new List<string>();
    internal Disc(string path,string name,int number) {
        Name=name; Number=number; Stream=Core.OpenRead(path);
        try { Entries=Core.ScanIso(Stream); } catch { Stream.Dispose(); throw; }
    }
    public void Dispose() { Stream.Dispose(); }
}
internal sealed class Core {
    internal static readonly string[] Modes={"ohne","10px","11px"};
    internal static readonly string[] Images={"HARVEST.DAT","HARVEST3.DAT","HARVEST4.DAT"};
    internal const string TargetPrefix="Harvester ScummVM Deutsch";
    const string VideoRelease="HARVESTER_GOG_DEUTSCH_VIDEO_V1";
    const int Sector=2048, Chunk=2*1024*1024, XRecord=148;
    static readonly string[,] Pairs={{"INDEX.001","HARVEST.DAT"},{"INDEX.002","SOUND.DAT"},{"INDEX.003","HARVEST2.DAT"}};
    static readonly UTF8Encoding Utf8=new UTF8Encoding(false,true);
    static readonly Regex Digest=new Regex(@"\A[0-9a-f]{64}\z",RegexOptions.CultureInvariant);
    static readonly Regex Film=new Regex(@"\A[A-Z0-9_]{1,32}\z",RegexOptions.CultureInvariant);
    readonly Settings cfg;
    internal Core(Settings settings) { cfg=settings; }
    internal static void Require(bool ok,string msg) { if(!ok) throw new InvalidDataException(msg); }
    static string Hex(byte[] b) { return BitConverter.ToString(b).Replace("-","").ToLowerInvariant(); }
    internal static string Hash(byte[] b) { using(var h=SHA256.Create()) return Hex(h.ComputeHash(b)); }
    internal static string HashSpan(Stream s,long pos,long len) {
        Require(pos>=0 && len>=0 && pos<=s.Length && len<=s.Length-pos,"Ungültige Ressourcengrenze");
        s.Position=pos; var buf=new byte[(int)Math.Min(Chunk,Math.Max(1L,len))];
        using(var h=SHA256.Create()) {
            while(len>0) {
                int n=s.Read(buf,0,(int)Math.Min(buf.Length,len));
                Require(n>0,"Abgeschnittene Ressource");
                h.TransformBlock(buf,0,n,buf,0); len-=n;
            }
            h.TransformFinalBlock(new byte[0],0,0); return Hex(h.Hash);
        }
    }
    static string HashAll(Stream s) { return HashSpan(s,0,s.Length); }
    static string HashFile(string path) { using(var s=OpenRead(path)) return HashAll(s); }
    static byte[] ReadSpan(Stream s,long pos,int size) {
        Require(pos>=0 && size>=0 && pos<=s.Length && size<=s.Length-pos,"Abgeschnittene Ressource");
        s.Position=pos; var b=new byte[size]; int i=0;
        while(i<size) { int n=s.Read(b,i,size-i); Require(n>0,"Abgeschnittene Ressource"); i+=n; }
        return b;
    }
    static byte[] ReadBounded(string p,int max) {
        using(var s=OpenRead(p)) {
            Require(s.Length>0 && s.Length<max,"Ungültige Dateigröße: "+p);
            return ReadSpan(s,0,(int)s.Length);
        }
    }
    static void CheckAncestors(string path) {
        string p=Path.GetFullPath(path);
        while(!String.IsNullOrEmpty(p)) {
            Require((File.GetAttributes(p)&FileAttributes.ReparsePoint)==0,"Symbolischer Link oder Junction nicht erlaubt: "+p);
            p=Path.GetDirectoryName(p);
        }
    }
    internal static FileStream OpenRead(string path) {
        Require(File.Exists(path),"Datei fehlt: "+path);
        CheckAncestors(path);
        return new FileStream(path,FileMode.Open,FileAccess.Read,FileShare.Read,Chunk,FileOptions.SequentialScan);
    }
    static string CleanDir(string path,string label) {
        Require(!String.IsNullOrWhiteSpace(path),label+" fehlt");
        string p=Path.GetFullPath(path);
        Require(Directory.Exists(p),label+" ist kein Ordner");
        CheckAncestors(p);
        // Keep canonical names (including expanded long names where available).
        string full=new DirectoryInfo(p).FullName;
        return full.Equals(Path.GetPathRoot(full),StringComparison.OrdinalIgnoreCase)?full:full.TrimEnd(Path.DirectorySeparatorChar,Path.AltDirectorySeparatorChar);
    }
    static bool Within(string a,string b) {
        return a.Equals(b,StringComparison.OrdinalIgnoreCase) || a.StartsWith(b.EndsWith(Path.DirectorySeparatorChar.ToString())?b:b+Path.DirectorySeparatorChar,StringComparison.OrdinalIgnoreCase);
    }
    static void Separate(string a,string b,string msg) { Require(!Within(a,b)&&!Within(b,a),msg+" dürfen nicht ineinander liegen"); }
    static bool Exists(string path) {
        try { File.GetAttributes(path); return true; }
        catch(FileNotFoundException) { return false; }
        catch(DirectoryNotFoundException) { return false; }
    }
    static void SafeName(string name) {
        Require(!String.IsNullOrEmpty(name) && name!="." && name!=".." &&
            name.IndexOfAny(Path.GetInvalidFileNameChars())<0 && !name.EndsWith(".") && !name.EndsWith(" ") &&
            !Regex.IsMatch(name,@"\A(CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(\.|$)",RegexOptions.IgnoreCase|RegexOptions.CultureInvariant),
            "Unsicherer ISO-Dateiname: "+name);
    }
    static string OutputPath(string root,string relative) {
        var p=root;
        foreach(var part in relative.Split('/')) { SafeName(part); p=Path.Combine(p,part); }
        p=Path.GetFullPath(p);
        Require(Within(p,root)&&!p.Equals(root,StringComparison.OrdinalIgnoreCase),"Unsicherer Ausgabepfad");
        return p;
    }
    static long Both32(byte[] b,int at) {
        Require(at>=0 && at+8<=b.Length,"Ungültiges ISO-Feld");
        uint le=BitConverter.ToUInt32(b,at);
        uint be=((uint)b[at+4]<<24)|((uint)b[at+5]<<16)|((uint)b[at+6]<<8)|b[at+7];
        Require(le==be,"Inkonsistente ISO9660-Byte-Reihenfolge"); return le;
    }
    internal static SortedDictionary<string,Extent> ScanIso(Stream s) {
        var pvd=ReadSpan(s,16L*Sector,Sector);
        Require(pvd.Take(7).SequenceEqual(new byte[]{1,67,68,48,48,49,1}),"Kein ISO9660 Primary Volume Descriptor");
        Require(Both32(pvd,80)*Sector==s.Length,"ISO-Volumengröße stimmt nicht");
        var result=new SortedDictionary<string,Extent>(StringComparer.Ordinal);
        Recurse(s,Both32(pvd,158)*Sector,Both32(pvd,166),"",0,new HashSet<string>(),result);
        return result;
    }
    static void Recurse(Stream s,long at,long len,string prefix,int depth,HashSet<string> seen,SortedDictionary<string,Extent> result) {
        Require(depth<16 && at>=0 && len>0 && at<=s.Length && len<=s.Length-at && seen.Add(at+":"+len),"Ungültiges/rekursives ISO-Verzeichnis");
        long cursor=0;
        while(cursor<len) {
            int n=ReadSpan(s,at+cursor,1)[0];
            if(n==0) { cursor=(cursor/Sector+1)*Sector; continue; }
            Require(n>=34 && cursor+n<=len && cursor%Sector+n<=Sector,"Ungültiger ISO-Verzeichniseintrag");
            var rec=ReadSpan(s,at+cursor,n); cursor+=n;
            Require(rec[32]>0 && 33+rec[32]<=n && (rec[25]&128)==0,"Nicht unterstützter ISO-Eintrag");
            if(rec[32]==1 && (rec[33]==0 || rec[33]==1)) continue;
            var bytes=rec.Skip(33).Take(rec[32]).ToArray();
            Require(bytes.All(b=>b<128),"ISO-Dateiname ist nicht ASCII");
            string name=Encoding.ASCII.GetString(bytes).Split(';')[0].TrimEnd('.').ToUpperInvariant();
            SafeName(name);
            string key=prefix+name; long pos=Both32(rec,2)*Sector,size=Both32(rec,10);
            bool dir=(rec[25]&2)!=0;
            Require(pos<=s.Length && size<=s.Length-pos && !result.ContainsKey(key),"Ungültige/doppelte ISO-Ressource: "+key);
            result.Add(key,new Extent(key,pos,size,dir));
            if(dir) Recurse(s,pos,size,key+"/",depth+1,seen,result);
        }
    }
    static Extent FileEntry(Disc d,string key) {
        Extent e; Require(key!=null && d.Entries.TryGetValue(key,out e) && !d.Entries[key].Dir,"Datei fehlt: "+d.Name+"/"+key);
        return d.Entries[key];
    }
    static Dictionary<string,Extent> Xfile(Disc disc,HashSet<string> wanted) {
        var idx=FileEntry(disc,"INDEX.001"); var inner=FileEntry(disc,"HARVEST.DAT");
        Require(idx.Size<=16*1024*1024 && idx.Size%XRecord==0,"Ungültige XFILE-Indexlänge");
        var bytes=ReadSpan(disc.Stream,idx.Offset,(int)idx.Size);
        var found=new Dictionary<string,Extent>(StringComparer.Ordinal); long cursor=0;
        for(int at=0;at<bytes.Length;at+=XRecord) {
            var rec=new byte[XRecord]; Buffer.BlockCopy(bytes,at,rec,0,XRecord);
            Require(rec.Take(4).SequenceEqual(new byte[]{88,70,76,69}),"Unbekannter XFILE-Indexmarker");
            long offset=BitConverter.ToUInt32(rec,132),size=BitConverter.ToUInt32(rec,136);
            Require(offset==cursor+XRecord && offset<=inner.Size && size<=inner.Size-offset,"Unsichere XFILE-Indexgrenze");
            Require(ReadSpan(disc.Stream,inner.Offset+cursor,XRecord).SequenceEqual(rec),"XFILE-Index und Native-Ressourcenkopf widersprechen sich");
            int end=4; while(end<132 && rec[end]!=0) end++;
            string name=Encoding.GetEncoding(1252).GetString(rec,4,end-4).Replace('\\','/').ToUpperInvariant();
            if(wanted.Contains(name)) {
                Require(!found.ContainsKey(name),"Doppelte native Zielressource: "+name);
                Require(BitConverter.ToUInt32(rec,140)==0 && BitConverter.ToUInt32(rec,144)==size,"Ungültige XFILE-Zielmetadaten");
                found.Add(name,new Extent(name,inner.Offset+offset,size,false));
            }
            cursor=offset+size;
        }
        Require(cursor==inner.Size && wanted.SetEquals(found.Keys),"Native G033-Grafik fehlt oder XFILE-Abdeckung falsch");
        return found;
    }
    static XElement Xml(byte[] data) {
        var settings=new XmlReaderSettings { DtdProcessing=DtdProcessing.Prohibit,XmlResolver=null,MaxCharactersInDocument=16*1024*1024 };
        using(var m=new MemoryStream(data,false)) using(var r=XmlReader.Create(m,settings)) return XDocument.Load(r).Root;
    }
    static string A(XElement e,string attr) { return e==null?null:(string)e.Attribute(attr); }
    static string Asset(XElement e) {
        string a=A(e,"asset");
        Require(a!=null && a.EndsWith(".bin",StringComparison.Ordinal) && Digest.IsMatch(a.Substring(0,a.Length-4)),"Ungültiger Asset-Hash");
        return a.Substring(0,a.Length-4);
    }
    internal void SelfTest() {
        Require(cfg.Counts.Length==3 && Modes.SequenceEqual(new[]{"ohne","10px","11px"}),"Konfiguration ungültig");
        Require(Hash(cfg.Rules)==cfg.RulesSha && Hash(cfg.Manifest)==cfg.ManifestSha,"Eingebettete XML-Prüfsummen falsch");
        var rule=Xml(cfg.Rules); var m=Xml(cfg.Manifest);
        Require(rule.Name=="HarvesterPatch" && m.Name=="HarvesterVideoManifest" && A(m,"ready")=="internal_rc" && A(m,"release_ready")=="false","XML-Format ungültig");
        Require(m.Elements("Fst").Count()==196 && Modes.Skip(1).All(mode=>m.Elements("Fst").Count(e=>A(e,"mode")==mode)==98),"Videomatrix ungültig");
    }
    void VerifyExe(Stream s) {
        Require(s.Length==cfg.ExeSize && HashAll(s)==cfg.ExeSha,"HARVEST.EXE ist keine verifizierte englische GOG-Originaldatei");
        using(var md5=MD5.Create()) Require(Hex(md5.ComputeHash(ReadSpan(s,0,(int)Math.Min(5000,s.Length))))==cfg.ExeMd5,"HARVEST.EXE wird vom ScummVM-Detektor nicht erkannt");
    }
    void VerifyDisc(Disc d,XElement rules) {
        int count=d.Entries.Values.Count(e=>!e.Dir);
        Require(count==cfg.Counts[d.Number-1],"Falsche CD-Dateianzahl: "+d.Name+" ("+count+")");
        for(int i=0;i<3;i++) {
            bool ix=d.Entries.ContainsKey(Pairs[i,0]),dat=d.Entries.ContainsKey(Pairs[i,1]);
            Require(ix==dat,"Unvollständiges ScummVM-XFILE-Paar: "+d.Name);
            if(ix) {
                FileEntry(d,Pairs[i,0]); FileEntry(d,Pairs[i,1]); d.Pairs.Add(Pairs[i,0]+" + "+Pairs[i,1]);
            }
        }
        Require(d.Pairs.Count>0 && (d.Number!=1 || d.Pairs.Contains("INDEX.001 + HARVEST.DAT")),"ScummVM-Startarchiv fehlt");
        var rule=rules.Elements("Image").SingleOrDefault(e=>A(e,"name")==d.Name);
        Require(rule!=null && A(rule,"count")==count.ToString(CultureInfo.InvariantCulture),"Regelmanifest enthält falsche CD-Dateianzahl");
        foreach(var n in rule.Elements("Replace")) {
            var e=FileEntry(d,A(n,"path")); Require(HashSpan(d.Stream,e.Offset,e.Size)==Asset(n),"Übersetzte Datei falsch: "+e.Path);
        }
        var native=rule.Elements("Bitmap").ToArray();
        var wanted=new HashSet<string>(native.Select(n=>A(n,"path").Replace('\\','/').ToUpperInvariant()),StringComparer.Ordinal);
        Require(wanted.Count==native.Length,"Doppelte native Zielressource");
        if(wanted.Count>0) {
            var x=Xfile(d,wanted);
            foreach(var n in native) {
                string key=A(n,"path").Replace('\\','/').ToUpperInvariant(); var e=x[key];
                Require(HashSpan(d.Stream,e.Offset,e.Size)==Asset(n),"Native G033-Grafik falsch: "+key);
            }
        }
    }
    static Dictionary<string,object> Obj(object value) {
        var d=value as Dictionary<string,object>; Require(d!=null,"Unerwartetes JSON-Objekt"); return d;
    }
    static object J(Dictionary<string,object> o,string key) { object v; return o.TryGetValue(key,out v)?v:null; }
    static string S(Dictionary<string,object> o,string key) { return J(o,key) as string; }
    static bool Number(Dictionary<string,object> o,string key,int want) { return J(o,key) is int && (int)J(o,key)==want; }
    static bool IsHash(string s) { return s!=null && Digest.IsMatch(s); }
    static bool ValidRel(string raw) {
        return !String.IsNullOrEmpty(raw) && !raw.StartsWith("/") && !raw.Contains(":") &&
            raw.Split('/').All(p=>p!="" && p!="." && p!="..");
    }
    Dictionary<string,Dictionary<string,object>> VerifyLocalProof(string german,string mode,List<Disc> discs) {
        var proof=Xml(ReadBounded(Path.Combine(german,"Deutsch_Pruefnachweis.xml"),8*1024*1024));
        Require(proof.Name=="HarvesterDeutschInstallation" && A(proof,"regeln_sha256")==cfg.RulesSha &&
            A(proof,"video_untertitel_release")==VideoRelease && !String.IsNullOrEmpty(A(proof,"original")) &&
            !String.IsNullOrEmpty(A(proof,"ziel")),"Ungültiger GOG-Installationsnachweis");
        var registered=new Dictionary<string,string>(StringComparer.OrdinalIgnoreCase);
        const string archived="VideoUntertitel/ALTER_FIX2_STARTER.txt"; int archivedCount=0;
        foreach(var row in proof.Elements()) {
            Require(row.Name=="Datei" && row.Attributes().Count()==2 && row.Attribute("pfad")!=null && row.Attribute("sha256")!=null,"Unerwarteter Nachweiseintrag");
            string raw=A(row,"pfad").Replace('\\','/'),hash=A(row,"sha256");
            Require(ValidRel(raw) && IsHash(hash),"Unsicherer Nachweispfad oder SHA-256");
            bool isArchived=raw.Equals(archived,StringComparison.OrdinalIgnoreCase);
            if(registered.ContainsKey(raw)) {
                Require(isArchived && archivedCount==1 && registered[raw]==hash,"Unerwarteter oder widersprüchlicher Duplikat-Eintrag im Installationsnachweis");
                archivedCount=2;
            } else {
                registered.Add(raw,hash); if(isArchived) archivedCount=1;
            }
        }
        if(archivedCount>0) Require(HashFile(Path.Combine(german,"VideoUntertitel","ALTER_FIX2_STARTER.txt"))==registered[archived],"Archivierter Starter stimmt nicht");
        foreach(var d in discs) {
            string rel="VideoUntertitel/"+mode+"/"+d.Name;
            Require(registered.ContainsKey(rel) && HashAll(d.Stream)==registered[rel],"Video-CD stimmt nicht mit Installationsnachweis überein: "+d.Name);
        }
        const string qaRel="VideoUntertitel/LOKALE_RENDER_QA.json";
        var data=ReadBounded(Path.Combine(german,"VideoUntertitel","LOKALE_RENDER_QA.json"),2*1024*1024);
        Require(registered.ContainsKey(qaRel) && Hash(data)==registered[qaRel],"Lokale Render-QA stimmt nicht mit Installationsnachweis überein");
        string json=Utf8.GetString(data).TrimStart('\uFEFF');
        var ser=new JavaScriptSerializer {MaxJsonLength=2*1024*1024,RecursionLimit=64};
        var report=Obj(ser.DeserializeObject(json));
        Require(S(report,"release")==VideoRelease && Number(report,"films",66) && Number(report,"variant_render_jobs",132) && Number(report,"iso_fst_positions",196),"Unvollständige lokale Video-QA");
        var records=J(report,"qa") as object[];
        Require(records!=null && records.Length==132,"Lokale Render-QA besitzt nicht 132 Datensätze");
        var result=new Dictionary<string,Dictionary<string,object>>(StringComparer.Ordinal);
        var films=new HashSet<string>(StringComparer.Ordinal);
        foreach(var obj in records) {
            var row=Obj(obj); string film=S(row,"film"),variant=S(row,"mode");
            Require(film!=null && Film.IsMatch(film) && (variant=="10px" || variant=="11px") &&
                IsHash(S(row,"source_sha256")) && IsHash(S(row,"rendered_sha256")),"Ungültige Render-QA-Zeile");
            string key=film+"/"+variant; Require(!result.ContainsKey(key),"Doppelte Film-/Modus-Zeile");
            result.Add(key,row); films.Add(film);
        }
        Require(films.Count==66 && films.All(f=>result.ContainsKey(f+"/10px")&&result.ContainsKey(f+"/11px")),"Fehlende Untertitelvariante");
        return result;
    }
    int VerifyVideo(string german,string mode,List<Disc> discs) {
        if(mode=="ohne") return 0;
        var manifest=Xml(cfg.Manifest);
        var rows=manifest.Elements("Fst").Where(e=>A(e,"mode")==mode).ToArray();
        Require(rows.Length==98,"Unvollständige Videomatrix");
        var qa=VerifyLocalProof(german,mode,discs); var seen=new HashSet<string>(StringComparer.Ordinal);
        foreach(var row in rows) {
            string name=A(row,"cd"),path=A(row,"path"),film=A(row,"film_id");
            var disc=discs.SingleOrDefault(d=>d.Name==name);
            Require(disc!=null && path!=null && seen.Add(name+"/"+path),"Fehlende oder doppelte Videoposition");
            var e=FileEntry(disc,path); string key=film+"/"+mode;
            Require(qa.ContainsKey(key) && S(qa[key],"source_sha256")==A(row,"source_sha256") &&
                S(qa[key],"rendered_sha256")==A(row,"target_sha256"),"Render-QA stammt nicht aus der freigegebenen Pipeline: "+film);
            Require(HashSpan(disc.Stream,e.Offset,e.Size)==S(qa[key],"rendered_sha256"),"Videodatei weicht von freigegebener SHA-256 ab: "+path);
        }
        Require(seen.Count==98,"Nicht alle Videopositionen geprüft"); return seen.Count;
    }
    static string IsoPath(string german,string mode,string name) {
        return mode=="ohne"?Path.Combine(german,name):Path.Combine(german,"VideoUntertitel",mode,name);
    }
    static long CopySpan(Stream s,long pos,long len,string path) {
        Require(pos>=0 && len>=0 && pos<=s.Length && len<=s.Length-pos,"Ungültiger Kopierbereich");
        Directory.CreateDirectory(Path.GetDirectoryName(path)); CheckAncestors(Path.GetDirectoryName(path));
        var buf=new byte[(int)Math.Min(Chunk,Math.Max(1L,len))]; s.Position=pos; long remaining=len;
        string digest;
        using(var h=SHA256.Create()) {
            using(var output=new FileStream(path,FileMode.CreateNew,FileAccess.Write,FileShare.None,Chunk)) {
                while(remaining>0) {
                    int n=s.Read(buf,0,(int)Math.Min(remaining,buf.Length)); Require(n>0,"Abgeschnittene ISO-Kopie");
                    output.Write(buf,0,n); h.TransformBlock(buf,0,n,buf,0); remaining-=n;
                }
                output.Flush(true);
            }
            h.TransformFinalBlock(new byte[0],0,0); digest=Hex(h.Hash);
        }
        using(var read=OpenRead(path)) Require(read.Length==len && HashAll(read)==digest,"Kopierte Datei fehlerhaft: "+path);
        return len;
    }
    static void WriteNew(string path,string text) {
        CheckAncestors(Path.GetDirectoryName(path));
        using(var s=new FileStream(path,FileMode.CreateNew,FileAccess.Write,FileShare.None))
        using(var w=new StreamWriter(s,Utf8)) w.Write(text);
    }
    static void SafeCleanup(string directory) {
        // Only clean our own staging directory. Never traverse reparse points.
        if(!Directory.Exists(directory)) return;
        CheckAncestors(directory);
        foreach(var path in Directory.GetFiles(directory)) {
            if((File.GetAttributes(path)&FileAttributes.ReparsePoint)==0) File.Delete(path);
        }
        foreach(var path in Directory.GetDirectories(directory)) {
            if((File.GetAttributes(path)&FileAttributes.ReparsePoint)==0) SafeCleanup(path);
        }
        Directory.Delete(directory,false);
    }
    internal Dictionary<string,object> ConvertGame(string english,string german,string parent,string mode,bool execute,Action<string> progress) {
        Require(Modes.Contains(mode),"Ungültiger Untertitelmodus");
        SelfTest();
        english=CleanDir(english,"Englisches GOG-Original");
        german=CleanDir(german,"Deutsche GOG-Installation");
        parent=CleanDir(parent,"Ausgabe-Oberordner");
        Separate(english,german,"Englische und deutsche Installation"); Separate(parent,english,"Ausgabe und Original"); Separate(parent,german,"Ausgabe und deutsche Installation");
        string target=Path.Combine(parent,TargetPrefix+" "+mode);
        Require(!Exists(target),"Ziel existiert bereits: "+target);
        var discs=new List<Disc>(); string staged=null;
        Action<string> note=progress??delegate(string x){};
        try {
            using(var exe=OpenRead(Path.Combine(english,"HARVEST.EXE"))) {
                note("Prüfe englische Original-EXE."); VerifyExe(exe);
                var rules=Xml(cfg.Rules);
                for(int i=0;i<3;i++) {
                    note("Prüfe CD "+(i+1)+".");
                    var d=new Disc(IsoPath(german,mode,Images[i]),Images[i],i+1); discs.Add(d); VerifyDisc(d,rules);
                }
                note("Prüfe Videountertitel und Installationsnachweis.");
                int video=VerifyVideo(german,mode,discs);
                long bytes=discs.Sum(d=>d.Entries.Values.Where(e=>!e.Dir).Sum(e=>e.Size));
                Require(new DriveInfo(Path.GetPathRoot(parent)).AvailableFreeSpace>bytes+512L*1024*1024,"Zu wenig freier Speicherplatz (512 MiB Reserve)");
                var summary=new Dictionary<string,object> {
                    {"schema","harvester-gog-de-to-scummvm-conversion-v1"},{"scummvm_version","2026.4.0"},{"mode",mode},
                    {"verified_original_harvest_exe",true},{"verified_translated_iso_discs",3},{"verified_translated_fst_entries",video},
                    {"disc_file_counts",discs.Select(d=>d.Entries.Values.Count(e=>!e.Dir)).ToArray()},
                    {"archive_pairs",discs.Select(d=>d.Pairs.ToArray()).ToArray()},{"dry_run",!execute},
                    {"original_game_modified",false},{"source_game_saves_modified",false},{"dos_saves_convertible",false}};
                if(!execute) return summary;
                string pending=Path.Combine(parent,".HarvesterScummvmUnfertig_"+Guid.NewGuid().ToString("N"));
                Require(!Exists(pending) && !Exists(target),"Ausgabeordner entstand während Vorprüfung");
                Directory.CreateDirectory(pending); staged=pending; CheckAncestors(staged);
                CopySpan(exe,0,exe.Length,Path.Combine(staged,"HARVEST.EXE"));
                Require(HashFile(Path.Combine(staged,"HARVEST.EXE"))==cfg.ExeSha,"Kopierte Erkennungs-EXE falsch");
                long copied=0;
                foreach(var d in discs) {
                    note("Extrahiere und prüfe CD "+d.Number+".");
                    string root=Path.Combine(staged,"CD"+d.Number); Directory.CreateDirectory(root);
                    foreach(var e in d.Entries.Values) {
                        string dst=OutputPath(root,e.Path);
                        if(e.Dir) { Directory.CreateDirectory(dst); CheckAncestors(dst); }
                        else copied+=CopySpan(d.Stream,e.Offset,e.Size,dst);
                    }
                    for(int i=0;i<3;i++) if(d.Pairs.Contains(Pairs[i,0]+" + "+Pairs[i,1]))
                        Require(File.Exists(Path.Combine(root,Pairs[i,0])) && File.Exists(Path.Combine(root,Pairs[i,1])),"Archivpaar nach Extraktion unvollständig");
                }
                summary["bytes_copied"]=copied;
                WriteNew(Path.Combine(staged,"SCUMMVM_DEUTSCH_HINWEISE.txt"),Readme);
                WriteNew(Path.Combine(staged,"ScummVM_Deutsch_Pruefbericht.json"),new JavaScriptSerializer().Serialize(summary)+"\n");
                CheckAncestors(parent); Require(!Exists(target),"Ziel entstand während der Kopie; niemals überschreiben");
                Directory.Move(staged,target); staged=null; note("Datenkopie erfolgreich erstellt: "+target); return summary;
            }
        } finally {
            foreach(var d in discs) d.Dispose();
            if(staged!=null) {
                try { SafeCleanup(staged); } catch { /* Leave a visibly incomplete directory if safe cleanup is impossible. */ }
            }
        }
    }
    const string Readme=
        "HARVESTER GOG DEUTSCH - SCUMMVM\n\n"+
        "Diese Datenkopie wurde aus der separaten deutschen GOG-Installation\n"+
        "fuer ScummVM 2026.4.0 erzeugt.\n\n"+
        "ScummVM starten, 'Spiel hinzufuegen' waehlen und diesen Ordner\n"+
        "auswaehlen. Die englische Original-HARVEST.EXE ist ausschliesslich\n"+
        "fuer die ScummVM-Spielerkennung vorhanden.\n"+
        "CD1/CD2/CD3 enthalten die deutschen Spieldaten und die ausgewaehlte\n"+
        "Videountertitel-Variante (ohne, 10px oder 11px).\n"+
        "Eingebaute Untertitel sind bereits in die Videos gerendert.\n"+
        "Der ScummVM-Untertitel-Schalter aendert diese Videotexte nicht.\n\n"+
        "Empfohlene ScummVM-Grafik: pro Spiel OpenGL, 'An Fenster anpassen'\n"+
        "mit erhaltenem 4:3-Bildverhaeltnis, Grafikfilter anfangs AUS fuer\n"+
        "scharfe Schrift. Bei gewuenschter weicherer Grafik Filter EIN.\n"+
        "Das Seitenverhaeltnis nicht auf 16:9 verzerren. 320x200-Modi\n"+
        "koennen von Seitenverhaeltniskorrektur profitieren; bei 640x480\n"+
        "ist das Bild bereits 4:3. Soundgeraet auf 'Standard' belassen.\n"+
        "Die ScummVM-Spielstaende bleiben am gewohnten Speicherort und\n"+
        "konnten mit dieser deutschen Fassung bereits geladen werden.\n"+
        "DOSBox/GOG-Spielstaende werden NICHT automatisch uebernommen.\n"+
        "Dieses Programm ist eine inoffizielle Fanuebersetzung, kein\n"+
        "offizieller Bestandteil des ScummVM-Projekts.\n";
}
}
