package web

import (
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

//go:embed assets/icon.svg
var downloadIcon []byte

//go:embed assets/download.html
var downloadHtml string

var downloadPage = template.Must(template.New("download").Parse(downloadHtml))

type downloadText struct {
	Lang, Dir, Other, OtherLang                         string
	Title, Lead, Button, Empty, Version, Warning, About string
	Steps                                               []string
}

var downloadTexts = map[string]downloadText{
	"en": {
		Lang: "en", Dir: "ltr", Other: "فارسی", OtherLang: "fa",
		Title: "Get help with your computer", Lead: "Sarvdesk lets our technician see your screen and help you, while you watch.",
		Button: "Download for Windows", Empty: "The app is not available yet. Please call us.", Version: "Version",
		Steps:   []string{"Open the file you downloaded.", "Tell our technician the ID and the password you see.", "Click Accept when the technician connects."},
		Warning: "Share the password only if you contacted us yourself. To end the session at any time, close Sarvdesk.",
		About:   "Sarvdesk is based on RustDesk. Source code",
	},
	"fa": {
		Lang: "fa", Dir: "rtl", Other: "English", OtherLang: "en",
		Title: "دریافت کمک برای رایانهٔ شما", Lead: "با سرودسک، کارشناس ما صفحهٔ شما را می‌بیند و جلوی چشم خودتان کمک می‌کند.",
		Button: "دانلود برای ویندوز", Empty: "برنامه هنوز آماده نیست. لطفاً با ما تماس بگیرید.", Version: "نسخهٔ",
		Steps:   []string{"فایل دانلودشده را باز کنید.", "شناسه و رمز عبوری را که می‌بینید به کارشناس ما بگویید.", "وقتی کارشناس وصل شد، روی «پذیرش» کلیک کنید."},
		Warning: "رمز عبور را فقط وقتی بدهید که خودتان با ما تماس گرفته‌اید. برای پایان دادن به ارتباط، هر زمان سرودسک را ببندید.",
		About:   "سرودسک بر پایهٔ RustDesk ساخته شده است. کد منبع",
	},
}

type Download struct{}

func (d *Download) Page(c *gin.Context) {
	lang := c.Query("lang")
	if lang == "" && strings.HasPrefix(strings.ToLower(c.GetHeader("Accept-Language")), "fa") {
		lang = "fa"
	}
	text, ok := downloadTexts[lang]
	if !ok {
		text = downloadTexts["en"]
	}
	a := service.AllService.AppFileService.AppFile(service.AppSupport)
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-cache")
	c.Header("Content-Type", "text/html; charset=utf-8")
	_ = downloadPage.Execute(c.Writer, gin.H{"T": text, "Ready": a.Id != 0, "Version": a.Version, "Size": fmt.Sprintf("%.0f MB", float64(a.Size)/1e6)})
}

func (d *Download) Icon(c *gin.Context) {
	c.Header("Cache-Control", "max-age=86400")
	c.Data(http.StatusOK, "image/svg+xml", downloadIcon)
}

func (d *Download) Support(c *gin.Context) {
	if !SendApp(c, service.AppSupport) {
		c.Redirect(http.StatusFound, "/download")
	}
}

// SendApp sends the newest version of an app, or reports that there is none.
func SendApp(c *gin.Context, edition string) bool {
	s := service.AllService.AppFileService
	a := s.AppFile(edition)
	if a.Id == 0 {
		return false
	}
	path, name := s.AppFilePath(a)
	if c.Request.Method == http.MethodGet && c.GetHeader("Range") == "" {
		s.CountAppDownload(a)
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-cache")
	c.Header("Content-Type", "application/vnd.microsoft.portable-executable")
	c.Header("Last-Modified", time.Unix(a.At, 0).UTC().Format(http.TimeFormat))
	c.FileAttachment(path, name)
	return true
}
