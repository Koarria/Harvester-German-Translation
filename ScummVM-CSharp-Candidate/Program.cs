using System;
using System.Drawing;
using System.IO;
using System.Collections.Generic;
using System.Reflection;
using System.Threading.Tasks;
using System.Windows.Forms;

[assembly: AssemblyTitle("Harvester ScummVM Deutsch - Konverter")]
[assembly: AssemblyProduct("Harvester Deutsche Fanübersetzung")]
[assembly: AssemblyDescription("Lokaler ScummVM-Datenkopie-Konverter, C# Testkandidat")]
[assembly: AssemblyVersion("1.1.1.1")]
[assembly: AssemblyFileVersion("1.1.1.1")]
[assembly: AssemblyInformationalVersion("1.1.1 C#-RC1")]

namespace Harvester.ScummVM {
internal static class Program {
    [STAThread]
    static int Main(string[] args) {
        try {
            var core=new Core(Settings.Production());
            core.SelfTest();
            if(args.Length==1 && args[0]=="--selftest") return 0;
            if(args.Length!=0) return 2;
            Application.EnableVisualStyles();
            Application.SetCompatibleTextRenderingDefault(false);
            Application.Run(new Wizard(core));
            return 0;
        } catch(Exception e) {
            if(args.Length==1 && args[0]=="--selftest") return 2;
            MessageBox.Show(e.Message,"ScummVM-Konverter",MessageBoxButtons.OK,MessageBoxIcon.Error);
            return 2;
        }
    }
}
internal sealed class Wizard : Form {
    readonly Core core;
    readonly TextBox english=new TextBox(),german=new TextBox(),parent=new TextBox();
    readonly ComboBox modes=new ComboBox();
    readonly Button start=new Button();
    readonly Label status=new Label();
    readonly TextBox log=new TextBox();
    readonly ProgressBar progress=new ProgressBar();
    readonly TableLayoutPanel fields=new TableLayoutPanel();
    bool running;
    internal Wizard(Core converter) {
        core=converter;
        Text="Harvester GOG Deutsch → ScummVM | C#-RC1 (v1.1.1)";
        StartPosition=FormStartPosition.CenterScreen;
        ClientSize=new Size(795,530); MinimumSize=new Size(680,480);
        Font=new Font("Segoe UI",10F); AutoScaleMode=AutoScaleMode.Font;
        var layout=new TableLayoutPanel {Dock=DockStyle.Fill,Padding=new Padding(16),ColumnCount=1,RowCount=7};
        layout.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        layout.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        layout.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        layout.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        layout.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        layout.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        layout.RowStyles.Add(new RowStyle(SizeType.Percent,100));
        var title=new Label {Text="Deutsche Harvester-GOG-Version für ScummVM vorbereiten",AutoSize=true,Font=new Font("Segoe UI",15F,FontStyle.Bold),Margin=new Padding(0,0,0,8)};
        layout.Controls.Add(title,0,0);
        layout.Controls.Add(new Label {Text="ScummVM 2026.4.0 · Testkandidat · Eigene GOG-Version erforderlich",AutoSize=true,Margin=new Padding(0,0,0,10)},0,1);
        fields.Dock=DockStyle.Fill; fields.AutoSize=true; fields.ColumnCount=2; fields.RowCount=6;
        fields.ColumnStyles.Add(new ColumnStyle(SizeType.Percent,100));
        fields.ColumnStyles.Add(new ColumnStyle(SizeType.AutoSize));
        AddFolder("Unveränderte englische GOG-Installation:",english,0);
        AddFolder("Installierte deutsche GOG-Version (Harvester GOG Deutsch):",german,2);
        AddFolder("Ausgabe-Oberordner (neue ScummVM-Kopie):",parent,4);
        layout.Controls.Add(fields,0,2);
        var modeRow=new FlowLayoutPanel {AutoSize=true,Dock=DockStyle.Fill,Margin=new Padding(0,7,0,5)};
        modeRow.Controls.Add(new Label {Text="Videountertitel:",AutoSize=true,Margin=new Padding(0,5,12,0)});
        modes.DropDownStyle=ComboBoxStyle.DropDownList; modes.Width=125; modes.Items.AddRange(Core.Modes); modes.SelectedIndex=2;
        modeRow.Controls.Add(modes); layout.Controls.Add(modeRow,0,3);
        var actions=new FlowLayoutPanel {AutoSize=true,Dock=DockStyle.Fill,Margin=new Padding(0,4,0,4)};
        start.Text="ScummVM-Kopie erstellen"; start.AutoSize=true; start.Height=32; start.Click+=Begin;
        actions.Controls.Add(start);
        progress.Style=ProgressBarStyle.Marquee; progress.MarqueeAnimationSpeed=0; progress.Width=220; progress.Height=19; progress.Margin=new Padding(12,9,0,0);
        actions.Controls.Add(progress); layout.Controls.Add(actions,0,4);
        status.AutoSize=true; status.Text="Bitte die drei Ordner auswählen."; status.Margin=new Padding(0,4,0,6); layout.Controls.Add(status,0,5);
        log.Multiline=true; log.ReadOnly=true; log.ScrollBars=ScrollBars.Vertical; log.Dock=DockStyle.Fill;
        log.Font=new Font("Consolas",9F); log.BackColor=SystemColors.Window; layout.Controls.Add(log,0,6);
        Controls.Add(layout);
        Append("Das englische Original, die deutsche DOSBox-Version und Spielstände bleiben unverändert.");
        Append("Die englische HARVEST.EXE wird nur für die ScummVM-Erkennung kopiert.");
        Append("DOSBox-Spielstände werden nicht übernommen.");
        FormClosing+=delegate(object sender,FormClosingEventArgs e) {
            if(running) { e.Cancel=true; MessageBox.Show(this,"Bitte nicht während der Extraktion schließen.","Prüfung läuft",MessageBoxButtons.OK,MessageBoxIcon.Information); }
        };
    }
    void AddFolder(string label,TextBox box,int row) {
        var caption=new Label {Text=label,AutoSize=true,Margin=new Padding(0,6,0,2)};
        fields.Controls.Add(caption,0,row); fields.SetColumnSpan(caption,2);
        box.Dock=DockStyle.Fill; box.Margin=new Padding(0,3,8,4); fields.Controls.Add(box,0,row+1);
        var browse=new Button {Text="Durchsuchen …",AutoSize=true,Margin=new Padding(0,0,0,4)};
        browse.Click+=delegate {
            using(var dlg=new FolderBrowserDialog {Description=label,ShowNewFolderButton=box==parent}) {
                if(Directory.Exists(box.Text)) dlg.SelectedPath=box.Text;
                if(dlg.ShowDialog(this)==DialogResult.OK) box.Text=dlg.SelectedPath;
            }
        };
        fields.Controls.Add(browse,1,row+1);
    }
    void Append(string s) { log.AppendText(s+Environment.NewLine); }
    async void Begin(object sender,EventArgs args) {
        if(running) return;
        string a=english.Text.Trim(),b=german.Text.Trim(),c=parent.Text.Trim(),mode=modes.SelectedItem as string;
        if(a.Length==0 || b.Length==0 || c.Length==0) { MessageBox.Show(this,"Bitte alle drei Ordner angeben.","Angaben fehlen",MessageBoxButtons.OK,MessageBoxIcon.Warning); return; }
        string target;
        try { target=Path.Combine(Path.GetFullPath(c),Core.TargetPrefix+" "+mode); }
        catch(Exception e) { MessageBox.Show(this,e.Message,"Ungültiger Zielordner"); return; }
        if(MessageBox.Show(this,"Es wird ausschließlich ein NEUER Ordner erstellt:\n\n"+target+"\n\nVorher laufen SHA-256- und ISO-Prüfungen. Die bestehenden GOG-Ordner bleiben unverändert.\n\nFortfahren?",
            "Neue ScummVM-Datenkopie anlegen",MessageBoxButtons.YesNo,MessageBoxIcon.Question)!=DialogResult.Yes) return;
        running=true; fields.Enabled=false; modes.Enabled=false; start.Enabled=false;
        progress.MarqueeAnimationSpeed=25; status.Text="Prüfung und Extraktion laufen.";
        var reporter=new Progress<string>(Append);
        try {
            var result=await Task.Run(()=>core.ConvertGame(a,b,c,mode,true,((IProgress<string>)reporter).Report));
            status.Text="Erfolgreich! Die deutsche ScummVM-Kopie ist einsatzbereit.";
            Append("Verifizierte Videopositionen: "+result["verified_translated_fst_entries"]);
            MessageBox.Show(this,"In ScummVM über 'Spiel hinzufügen' folgenden Ordner wählen:\n\n"+target+
                "\n\nVorhandene ScummVM-Spielstände werden nicht geändert. DOSBox-Spielstände werden nicht übernommen.",
                "Datenkopie erstellt",MessageBoxButtons.OK,MessageBoxIcon.Information);
        } catch(Exception e) {
            status.Text="Keine ScummVM-Kopie freigegeben.";
            Append("ABGEBROCHEN: "+e.Message);
            MessageBox.Show(this,e.Message,"ScummVM-Konverter abgebrochen",MessageBoxButtons.OK,MessageBoxIcon.Error);
        } finally {
            running=false; fields.Enabled=true; modes.Enabled=true; start.Enabled=true; progress.MarqueeAnimationSpeed=0;
        }
    }
}
}
