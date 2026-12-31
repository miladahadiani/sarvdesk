package web

import (
	"embed"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"path"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

//go:embed assets/icon.svg
var downloadIcon []byte

//go:embed assets/*.woff2
var downloadFonts embed.FS

//go:embed assets/download.html
var downloadHtml string

//go:embed assets/license.html
var licenseHtml string

var licensePage = template.Must(template.New("license").Parse(licenseHtml))

var downloadPage = template.Must(template.New("download").Parse(downloadHtml))

type downloadStep struct{ No, Title, Text string }

type downloadText struct {
	Lang, Dir, Other, OtherLang, Staff                                   string
	Title, Lead, Button, Empty, Version, Warning, Company                string
	Steps                                                                []downloadStep
	Brand, NoInstall                                                     string
	WinReady, WinId, WinPassword, WinAsks, WinAccept, WinRefuse, WinDone string
	Only, Ask, Name, Contact, Message, Send                              string
	Sent, Wrong, Many                                                    string
	Based, LicenseTitle, SourceFile                                      string
	LicenseText                                                          []string
}

var downloadTexts = map[string]downloadText{
	"en": {
		Lang: "en", Dir: "ltr", Other: "فارسی", OtherLang: "fa", Staff: "Staff sign-in",
		Title: "Remote help, while you watch", Lead: "Our technician sees your screen and solves the problem while you watch. Nobody connects until you accept.",
		Button: "Download for Windows", Empty: "The app is not available yet. Please call us.", Version: "Version",
		Steps: []downloadStep{{"1", "Open the file", "Double-click the file you downloaded."}, {"2", "Read us the ID and password", "Tell them to our technician on the phone."}, {"3", "Click Accept", "The session starts only after your click."}},
		Brand: "Sarvdesk", NoInstall: "Nothing to install.",
		WinReady: "Ready", WinId: "Your ID", WinPassword: "One-time password", WinAsks: "Our technician wants to connect", WinAccept: "Accept", WinRefuse: "Dismiss", WinDone: "Connected",
		Warning: "Share the password only if you contacted us yourself. To end the session at any time, close Sarvdesk.",
		Company: "Sarvsepid Company",
		Based:   "Based on RustDesk", LicenseTitle: "License", SourceFile: "Download the source",
		LicenseText: []string{"Sarvdesk is a product of Sarvsepid Company. It is a modified version of RustDesk, which is copyright of Purslane Tech Pte. Ltd. Its server also uses rustdesk-api by lejianwen.", "The apps and the server are free software under the GNU Affero General Public License, version 3 (AGPL-3.0). They come without any warranty.", "You can read, change and share the source under that license. You can get it from this server:"},
		Only:        "Sarvdesk is available only for Windows at the moment.",
		Ask:         "Do you need it for Mac, a phone or another system, or do you have a comment? Tell us.",
		Name:        "Your name (optional)", Contact: "Your phone number or email", Message: "Your message", Send: "Send",
		Sent:  "Thank you. We have your message and will contact you.",
		Wrong: "Please enter your phone number or email, and a message of up to 2000 characters.",
		Many:  "Too many messages were sent. Please try again in an hour, or call us.",
	},
	"fa": {
		Lang: "fa", Dir: "rtl", Other: "English", OtherLang: "en", Staff: "ورود همکاران",
		Title: "کمک از راه دور، جلوی چشم خودتان", Lead: "کارشناس ما صفحهٔ رایانهٔ شما را می‌بیند و مشکل را همان‌جا حل می‌کند. تا شما نپذیرید، کسی وصل نمی‌شود.",
		Button: "دانلود برای ویندوز", Empty: "برنامه هنوز آماده نیست. لطفاً با ما تماس بگیرید.", Version: "نسخهٔ",
		Steps: []downloadStep{{"۱", "فایل را باز کنید", "روی فایلی که دانلود شد دو بار کلیک کنید."}, {"۲", "شناسه و رمز را بخوانید", "آن‌ها را پشت تلفن به کارشناس ما بگویید."}, {"۳", "«پذیرش» را بزنید", "ارتباط فقط پس از کلیک شما آغاز می‌شود."}},
		Brand: "سرودسک", NoInstall: "نیازی به نصب نیست.",
		WinReady: "آماده", WinId: "شناسهٔ شما", WinPassword: "رمز یک‌بارمصرف", WinAsks: "کارشناس ما می‌خواهد وصل شود", WinAccept: "پذیرش", WinRefuse: "رد کردن", WinDone: "وصل شد",
		Warning: "رمز عبور را فقط وقتی بدهید که خودتان با ما تماس گرفته‌اید. برای پایان دادن به ارتباط، هر زمان سرودسک را ببندید.",
		Company: "شرکت سروسپید",
		Based:   "بر پایهٔ RustDesk", LicenseTitle: "مجوز", SourceFile: "دریافت کد منبع",
		LicenseText: []string{"سرودسک محصول شرکت سروسپید است. این نرم‌افزار نسخهٔ تغییریافتهٔ RustDesk است که حق نشر آن از Purslane Tech Pte. Ltd. است. سرور آن از rustdesk-api اثر lejianwen نیز استفاده می‌کند.", "برنامه‌ها و سرور، نرم‌افزار آزاد با مجوز GNU Affero General Public License نسخهٔ ۳ (AGPL-3.0) هستند و بدون هیچ ضمانتی ارائه می‌شوند.", "با همین مجوز می‌توانید کد منبع را بخوانید، تغییر دهید و منتشر کنید. آن را از همین سرور بگیرید:"},
		Only:        "سرودسک فعلاً فقط برای ویندوز آماده است.",
		Ask:         "برای مک، گوشی یا سیستم دیگری به آن نیاز دارید، یا نظری دارید؟ برای ما بنویسید.",
		Name:        "نام شما (اختیاری)", Contact: "شمارهٔ تلفن یا ایمیل شما", Message: "پیام شما", Send: "ارسال",
		Sent:  "سپاسگزاریم. پیام شما به ما رسید و با شما تماس می‌گیریم.",
		Wrong: "لطفاً شمارهٔ تلفن یا ایمیل خود و پیامی تا ۲۰۰۰ نویسه بنویسید.",
		Many:  "پیام‌های زیادی فرستاده شده است. لطفاً یک ساعت دیگر دوباره تلاش کنید یا با ما تماس بگیرید.",
	},
}

type Download struct{}

func (d *Download) Page(c *gin.Context) {
	showDownload(c, http.StatusOK, nil, "")
}

// Message takes the form on the page. It answers with the same page, so it works without scripts.
func (d *Download) Message(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	r := &model.HelpRequest{Name: c.PostForm("name"), Contact: c.PostForm("contact"), Message: c.PostForm("message"), Ip: c.ClientIP()}
	// People never see this field, so only a program fills it in.
	if c.PostForm("website") != "" {
		c.Redirect(http.StatusSeeOther, "/download?lang="+pageLang(c)+"&sent=1#message")
		return
	}
	err := service.AllService.HelpRequestService.AddHelpRequest(r)
	switch {
	case err == nil:
		c.Redirect(http.StatusSeeOther, "/download?lang="+pageLang(c)+"&sent=1#message")
	case errors.Is(err, service.ErrRequestText):
		showDownload(c, http.StatusBadRequest, r, "text")
	default:
		showDownload(c, http.StatusTooManyRequests, r, "many")
	}
}

func pageLang(c *gin.Context) string {
	// Most customers read Persian, whatever language their browser asks for.
	if c.Query("lang") == "en" {
		return "en"
	}
	return "fa"
}

// License says what Sarvdesk is made of and where its source is, as its license asks.
func (d *Download) License(c *gin.Context) {
	pageHeaders(c)
	c.Status(http.StatusOK)
	_ = licensePage.Execute(c.Writer, gin.H{"T": downloadTexts[pageLang(c)], "Year": time.Now().Year()})
}

func pageHeaders(c *gin.Context) {
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src 'self'; font-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-cache")
	c.Header("Content-Type", "text/html; charset=utf-8")
}

func showDownload(c *gin.Context, status int, form *model.HelpRequest, problem string) {
	text := downloadTexts[pageLang(c)]
	if form == nil {
		form = &model.HelpRequest{}
	}
	notice := map[string]string{"text": text.Wrong, "many": text.Many}[problem]
	a := service.AllService.AppFileService.AppFile(service.AppSupport)
	pageHeaders(c)
	c.Status(status)
	_ = downloadPage.Execute(c.Writer, gin.H{"T": text, "Year": time.Now().Year(), "Form": form, "Notice": notice, "Sent": c.Query("sent") == "1", "Ready": a.Id != 0, "Version": a.Version, "Size": fmt.Sprintf("%.0f MB", float64(a.Size)/1e6)})
}

func (d *Download) Font(c *gin.Context) {
	font, err := downloadFonts.ReadFile("assets/" + path.Base(c.Param("name")))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "max-age=31536000")
	c.Data(http.StatusOK, "font/woff2", font)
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
	file, name := s.AppFilePath(a)
	if c.Request.Method == http.MethodGet && c.GetHeader("Range") == "" {
		s.CountAppDownload(a)
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-cache")
	c.Header("Content-Type", "application/vnd.microsoft.portable-executable")
	c.Header("Last-Modified", time.Unix(a.At, 0).UTC().Format(http.TimeFormat))
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.File(file)
	return true
}
