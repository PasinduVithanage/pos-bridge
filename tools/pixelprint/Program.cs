using System;
using System.IO;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using System.Windows.Forms;
using Microsoft.Web.WebView2.Core;
using Microsoft.Web.WebView2.WinForms;

namespace PosBridgePixelPrint
{
    internal sealed class PrintJob
    {
        public string ContentPath { get; set; }
        public string PrinterName { get; set; }
        public string UserDataFolder { get; set; }
        public string Orientation { get; set; }
        public string Duplex { get; set; }
        public string ColorMode { get; set; }
        public string PageRanges { get; set; }
        public double PageWidth { get; set; }
        public double PageHeight { get; set; }
        public double MarginTop { get; set; }
        public double MarginRight { get; set; }
        public double MarginBottom { get; set; }
        public double MarginLeft { get; set; }
        public double ScaleFactor { get; set; }
        public int Copies { get; set; }
        public int PagesPerSide { get; set; }
        public bool PrintBackgrounds { get; set; }
        public bool HeaderAndFooter { get; set; }
    }

    internal sealed class PrintForm : Form
    {
        private readonly PrintJob job;
        private readonly WebView2 webView;
        private bool finished;

        public int ExitCode { get; private set; }

        public PrintForm(PrintJob value)
        {
            job = value;
            webView = new WebView2 { Dock = DockStyle.Fill };
            Controls.Add(webView);
            Width = 1024;
            Height = 768;
            Left = -32000;
            Top = -32000;
            ShowInTaskbar = false;
            FormBorderStyle = FormBorderStyle.None;
            Shown += async delegate { await RunAsync(); };
        }

        private async Task RunAsync()
        {
            try
            {
                if (String.IsNullOrWhiteSpace(job.ContentPath) || !File.Exists(job.ContentPath))
                    throw new InvalidOperationException("print content file does not exist");
                if (String.IsNullOrWhiteSpace(job.PrinterName))
                    throw new InvalidOperationException("printer name is required");

                string userData = job.UserDataFolder;
                if (String.IsNullOrWhiteSpace(userData))
                    userData = Path.Combine(Path.GetTempPath(), "POS Device Bridge", "WebView2Print");
                Directory.CreateDirectory(userData);

                CoreWebView2Environment environment = await CoreWebView2Environment.CreateAsync(null, userData);
                await webView.EnsureCoreWebView2Async(environment);

                TaskCompletionSource<bool> loaded = new TaskCompletionSource<bool>();
                EventHandler<CoreWebView2NavigationCompletedEventArgs> handler = null;
                handler = delegate(object sender, CoreWebView2NavigationCompletedEventArgs args)
                {
                    webView.CoreWebView2.NavigationCompleted -= handler;
                    if (args.IsSuccess) loaded.TrySetResult(true);
                    else loaded.TrySetException(new InvalidOperationException("WebView2 navigation failed: " + args.WebErrorStatus));
                };
                webView.CoreWebView2.NavigationCompleted += handler;
                webView.Source = new Uri(Path.GetFullPath(job.ContentPath));
                await loaded.Task;
                await Task.Delay(500);

                CoreWebView2PrintSettings settings = environment.CreatePrintSettings();
                settings.PrinterName = job.PrinterName;
                settings.ShouldPrintBackgrounds = job.PrintBackgrounds;
                settings.ShouldPrintHeaderAndFooter = job.HeaderAndFooter;
                settings.Copies = job.Copies <= 0 ? 1 : job.Copies;
                settings.ScaleFactor = job.ScaleFactor <= 0 ? 1.0 : job.ScaleFactor;
                settings.PagesPerSide = job.PagesPerSide <= 0 ? 1 : job.PagesPerSide;
                settings.PageRanges = job.PageRanges ?? "";
                settings.MarginTop = Math.Max(0, job.MarginTop);
                settings.MarginRight = Math.Max(0, job.MarginRight);
                settings.MarginBottom = Math.Max(0, job.MarginBottom);
                settings.MarginLeft = Math.Max(0, job.MarginLeft);

                if (job.PageWidth > 0 && job.PageHeight > 0)
                {
                    settings.MediaSize = CoreWebView2PrintMediaSize.Custom;
                    settings.PageWidth = job.PageWidth;
                    settings.PageHeight = job.PageHeight;
                }
                settings.Orientation = String.Equals(job.Orientation, "landscape", StringComparison.OrdinalIgnoreCase)
                    ? CoreWebView2PrintOrientation.Landscape : CoreWebView2PrintOrientation.Portrait;
                settings.ColorMode = ParseColor(job.ColorMode);
                settings.Duplex = ParseDuplex(job.Duplex);

                CoreWebView2PrintStatus status = await webView.CoreWebView2.PrintAsync(settings);
                if (status != CoreWebView2PrintStatus.Succeeded)
                    throw new InvalidOperationException("WebView2 print failed: " + status);

                Console.Out.WriteLine("printed");
                Finish(0);
            }
            catch (Exception error)
            {
                Console.Error.WriteLine(error.GetBaseException().Message);
                Finish(1);
            }
        }

        private static CoreWebView2PrintColorMode ParseColor(string value)
        {
            if (String.Equals(value, "color", StringComparison.OrdinalIgnoreCase)) return CoreWebView2PrintColorMode.Color;
            if (String.Equals(value, "grayscale", StringComparison.OrdinalIgnoreCase)) return CoreWebView2PrintColorMode.Grayscale;
            return CoreWebView2PrintColorMode.Default;
        }

        private static CoreWebView2PrintDuplex ParseDuplex(string value)
        {
            if (String.Equals(value, "one_sided", StringComparison.OrdinalIgnoreCase)) return CoreWebView2PrintDuplex.OneSided;
            if (String.Equals(value, "long_edge", StringComparison.OrdinalIgnoreCase)) return CoreWebView2PrintDuplex.TwoSidedLongEdge;
            if (String.Equals(value, "short_edge", StringComparison.OrdinalIgnoreCase)) return CoreWebView2PrintDuplex.TwoSidedShortEdge;
            return CoreWebView2PrintDuplex.Default;
        }

        private void Finish(int code)
        {
            if (finished) return;
            finished = true;
            ExitCode = code;
            BeginInvoke(new Action(Close));
        }
    }

    internal static class Program
    {
        [STAThread]
        private static int Main(string[] args)
        {
            try
            {
                if (args.Length != 1) throw new ArgumentException("usage: posbridge-pixel-print.exe <job.json>");
                string json = File.ReadAllText(args[0]);
                PrintJob job = new JavaScriptSerializer().Deserialize<PrintJob>(json);
                Application.EnableVisualStyles();
                Application.SetCompatibleTextRenderingDefault(false);
                using (PrintForm form = new PrintForm(job))
                {
                    Application.Run(form);
                    return form.ExitCode;
                }
            }
            catch (Exception error)
            {
                Console.Error.WriteLine(error.GetBaseException().Message);
                return 1;
            }
        }
    }
}
