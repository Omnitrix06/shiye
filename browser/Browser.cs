using System;
using System.Drawing;
using System.IO;
using System.Text;
using System.Reflection;
using System.Threading.Tasks;
using System.Windows.Forms;
using System.Web.Script.Serialization;
using Microsoft.Web.WebView2.Core;
using Microsoft.Web.WebView2.WinForms;

// A single, private WebView2 controller. Only the parent process can send
// commands, and extraction can only be initiated from the native toolbar.
sealed class Browser : Form {
    sealed class Command {
        public string Op {get;set;}
        public string Id {get;set;}
        public string Link {get;set;}
        public string Key {get;set;}
        public string Range {get;set;}
        public int Epoch {get;set;}
    }
    readonly JavaScriptSerializer json = new JavaScriptSerializer { MaxJsonLength = 16000000 };
    readonly StreamWriter output = new StreamWriter(Console.OpenStandardOutput(), new UTF8Encoding(false)) {AutoFlush=true};
    readonly StreamReader input = new StreamReader(Console.OpenStandardInput(), Encoding.UTF8);
    readonly WebView2 view = new WebView2();
    readonly TextBox address = new TextBox();
    readonly Label info = new Label();
    readonly Button capture = MakeButton("提取当前页", true);
    readonly Button back = MakeButton("后退", false);
    readonly Button reload = MakeButton("刷新", false);
    readonly Button go = MakeButton("前往", false);
    readonly string collect = Script("collect.js");
    readonly string transfer = Script("transfer.js");
    int epoch;
    bool navigating;
    bool closing;
    const string Guide = "请先在网站内登录并打开目标页面，再点右上角「提取当前页」。下载完成前请保持此页打开。";

    static string Script(string name){
        using(var f = Assembly.GetExecutingAssembly().GetManifestResourceStream(name))
        using(var reader=new StreamReader(f,Encoding.UTF8)) return reader.ReadToEnd();
    }
    static Button MakeButton(string title,bool highlight) {
        var b=new Button { Text=title, AccessibleName=title, Dock=DockStyle.Fill, FlatStyle=FlatStyle.Flat,
            BackColor=highlight?Color.FromArgb(37,109,245):Color.FromArgb(235,243,255),
            ForeColor=highlight?Color.White:Color.FromArgb(33,72,123),Cursor=Cursors.Hand,Margin=new Padding(4,5,4,5)};
        b.FlatAppearance.BorderSize=0;
        return b;
    }
    Browser(){
        Text="拾页  ·  登录浏览器";
        StartPosition=FormStartPosition.CenterScreen;
        AutoScaleMode=AutoScaleMode.Dpi;
        Font=new Font("Microsoft YaHei UI",10F);
        MinimumSize=new Size(770,510);
        Size=new Size(Math.Min(1180,Screen.PrimaryScreen.WorkingArea.Width-24),Math.Min(800,Screen.PrimaryScreen.WorkingArea.Height-36));
        BackColor=Color.White;
        var tool=new TableLayoutPanel {Dock=DockStyle.Top,Height=57,Padding=new Padding(9,4,9,4),ColumnCount=5,RowCount=1};
        foreach(int n in new int[]{69,69,0,72,129}) tool.ColumnStyles.Add(n==0?new ColumnStyle(SizeType.Percent,100):new ColumnStyle(SizeType.Absolute,n));
        address.Dock=DockStyle.Fill;address.Margin=new Padding(9,11,8,5);address.AccessibleName="网址";
        tool.Controls.Add(back,0,0);tool.Controls.Add(reload,1,0);tool.Controls.Add(address,2,0);tool.Controls.Add(go,3,0);tool.Controls.Add(capture,4,0);
        info.Dock=DockStyle.Top;info.Height=36;info.Padding=new Padding(14,0,12,0);
        info.BackColor=Color.FromArgb(240,246,255);info.ForeColor=Color.FromArgb(32,79,134);info.TextAlign=ContentAlignment.MiddleLeft;
        info.Text="正在启动临时浏览窗口…";
        view.Dock=DockStyle.Fill;
        Controls.Add(view);Controls.Add(info);Controls.Add(tool);
        capture.Enabled=back.Enabled=reload.Enabled=go.Enabled=false;
        go.Click+=(s,e)=>Navigate(address.Text);
        back.Click+=(s,e)=>{if(view.CanGoBack)view.GoBack();};
        reload.Click+=(s,e)=>view.Reload();
        address.KeyDown+=(s,e)=>{ if(e.KeyCode==Keys.Enter){e.SuppressKeyPress=true;Navigate(address.Text);} };
        capture.Click+=async(s,e)=>await CollectPage();
        Shown+=async(s,e)=>await StartSession();
        FormClosing+=(s,e)=>{closing=true;view.Dispose();};
    }

    void Send(object data) {
        if(closing)return;
        try { output.WriteLine(json.Serialize(data)); }
        catch { Close(); }
    }
    static bool Allowed(string value) {
        Uri u;
        return Uri.TryCreate(value,UriKind.Absolute,out u) && (u.Scheme=="https"||u.Scheme=="http")
            && !u.IsLoopback && u.UserInfo=="" && u.Host.Contains(".") && !u.Host.EndsWith(".local",StringComparison.OrdinalIgnoreCase)
            && (u.Port==80 || u.Port==443 || u.Port==8080 || u.Port==8443);
    }
    void Navigate(string value) {
        string link=(value??"").Trim();
        if(link==""){address.Focus();return;}
        if(!link.Contains("://"))link="https://"+link;
        if(!Allowed(link)){info.Text="请输入有效的 HTTP 或 HTTPS 网站地址。";return;}
        view.CoreWebView2.Navigate(link);
    }
    static void Configure(CoreWebView2 core) {
        core.Settings.IsWebMessageEnabled=false;
        core.Settings.AreHostObjectsAllowed=false;
        core.Settings.IsPasswordAutosaveEnabled=false;
        core.Settings.IsGeneralAutofillEnabled=false;
        core.Settings.AreDevToolsEnabled=false;
        core.NavigationStarting+=(s,e)=>{if(!Allowed(e.Uri)&&e.Uri!="about:blank")e.Cancel=true;};
    }

    async Task StartSession(){
        try {
            view.CreationProperties=new CoreWebView2CreationProperties {
                UserDataFolder=Path.Combine(AppDomain.CurrentDomain.BaseDirectory,"profile"),
                IsInPrivateModeEnabled=true, ProfileName="Shiye"
            };
            await view.EnsureCoreWebView2Async(null);
            var core=view.CoreWebView2;
            Configure(core);
            if (!core.Profile.IsInPrivateModeEnabled) throw new InvalidOperationException();
            core.NavigationStarting+=(s,e)=>{
                if(e.Cancel){ info.Text="此窗口仅支持网页链接。";return; }
                epoch++; navigating=true;
                capture.Enabled=false;
                info.Text="正在加载网页…";
                address.Text=e.Uri;
                Send(new {Event="navigating",Epoch=epoch});
            };
            core.SourceChanged+=(s,e)=>{address.Text=core.Source;};
            core.NavigationCompleted+=(s,e)=>{
                navigating=false;back.Enabled=core.CanGoBack;
                capture.Enabled=e.IsSuccess&&Allowed(core.Source);
                info.Text=e.IsSuccess?Guide:"页面未能打开，请检查地址或刷新重试。";
            };
            core.NewWindowRequested+=Popup;
            core.WindowCloseRequested+=(s,e)=>Close();
            go.Enabled=reload.Enabled=true;
            info.Text="临时浏览窗口  ·  输入网址后按回车，关闭此窗口将结束登录会话。";
            Send(new {Event="ready"});
            await ReadCommands();
        } catch {
            Send(new {Event="error"});
            if(!closing) Close();
        }
    }

    async void Popup(object sender,CoreWebView2NewWindowRequestedEventArgs e){
        if(!e.IsUserInitiated || !Allowed(e.Uri)){ e.Handled=true;return; }
        // Ordinary target=_blank links should stay in the extractable main tab.
        if(!e.WindowFeatures.HasSize && string.IsNullOrEmpty(e.Name)){
            e.Handled=true;Navigate(e.Uri);return;
        }
        var deferral=e.GetDeferral();
        try{
            var popup=new Form{Text="拾页 · 网站弹窗",Width=720,Height=740,StartPosition=FormStartPosition.CenterParent};
            var target=new WebView2{Dock=DockStyle.Fill,CreationProperties=view.CreationProperties};
            var caption=new TextBox{Dock=DockStyle.Top,ReadOnly=true};
            popup.Controls.Add(target);popup.Controls.Add(caption);popup.Show(this);
            await target.EnsureCoreWebView2Async(view.CoreWebView2.Environment);
            Configure(target.CoreWebView2);
            target.CoreWebView2.SourceChanged+=(s,a)=>{caption.Text=target.CoreWebView2.Source;};
            target.CoreWebView2.WindowCloseRequested+=(s,a)=>popup.Close();
            e.NewWindow=target.CoreWebView2;
        } catch {e.Handled=true;info.Text="未能打开网站弹窗，请尝试在当前页面登录。";}
        finally {deferral.Complete();}
    }

    async Task CollectPage(){
        if(navigating||!capture.Enabled)return;
        int at=epoch;
        capture.Enabled=false;info.Text="正在读取当前页面的资源链接…";
        try {
            var core=view.CoreWebView2;
            var origin=new Uri(core.Source).GetLeftPart(UriPartial.Authority);
            var result=await core.ExecuteScriptAsync(collect);
            if(at!=epoch||closing)return;
            if(string.IsNullOrEmpty(result)||result=="null"||result.Length>6500000)throw new InvalidOperationException();
            Send(new {Event="capture",Epoch=at,Origin=origin,Payload=result});
            info.Text="已发送到拾页。请在主界面选择资源，下载完成前请勿跳转或关闭本窗口。";
            WindowState=FormWindowState.Minimized;
        } catch {info.Text="提取失败，请等待页面加载完毕再试。";}
        finally {if(!closing&&at==epoch)capture.Enabled=true;}
    }
    async Task ReadCommands() {
        while(!closing) {
            string line=await Task.Run(()=>input.ReadLine());
            if(line==null){Close();return;}
            var req=json.Deserialize<Command>(line);
            switch(req.Op) {
            case "open":Navigate(req.Link);break;
            case "focus":WindowState=FormWindowState.Normal;Activate();break;
            case "close":Close();return;
            case "start":case "next":case "abort":Transfer(req);break;
            }
        }
    }
    async void Transfer(Command req) {
        string result=null;
        try {
            if(req.Epoch!=epoch || navigating)throw new InvalidOperationException();
            if(req.Op=="start" && (!Allowed(req.Link)||Uri.Compare(new Uri(req.Link),view.Source,UriComponents.SchemeAndServer,UriFormat.Unescaped,StringComparison.OrdinalIgnoreCase)!=0))
                throw new InvalidOperationException();
            string js=transfer+"("+json.Serialize(req)+")";
            result=await view.CoreWebView2.ExecuteScriptAsync(js);
            if(req.Epoch!=epoch||result==null||result.Length>512000)result=null;
        } catch {result=null;}
        if(!string.IsNullOrEmpty(req.Id))Send(new {Id=req.Id,Payload=result});
    }

    [STAThread] static void Main(){
        Application.EnableVisualStyles();
        Application.SetCompatibleTextRenderingDefault(false);
        Application.Run(new Browser());
    }
}
