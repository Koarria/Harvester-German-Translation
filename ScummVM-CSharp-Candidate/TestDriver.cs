// Test-only executable. Never included in the player artifact.
using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Web.Script.Serialization;
namespace Harvester.ScummVM {
internal static class TestDriver {
    static int Main(string[] args) {
        try {
            if(args.Length!=6) throw new ArgumentException("config, english, german, output, mode, dry/copy");
            var ser=new JavaScriptSerializer();
            var cfg=(Dictionary<string,object>)ser.DeserializeObject(File.ReadAllText(args[0]));
            var settings=new Settings(System.Convert.ToInt64(cfg["exe_size"]),(string)cfg["exe_sha"],(string)cfg["exe_md5"],
                ((object[])cfg["counts"]).Select(x=>System.Convert.ToInt32(x)).ToArray(),(string)cfg["rules_sha"],(string)cfg["manifest_sha"],
                File.ReadAllBytes((string)cfg["rules"]),(byte[])File.ReadAllBytes((string)cfg["manifest"]));
            var summary=new Core(settings).ConvertGame(args[1],args[2],args[3],args[4],args[5]=="copy",null);
            Console.WriteLine(ser.Serialize(summary)); return 0;
        } catch(Exception e) { Console.Error.WriteLine(e.GetType().Name+": "+e.Message); return 2; }
    }
}
}
