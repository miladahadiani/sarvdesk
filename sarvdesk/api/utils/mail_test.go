package utils

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"io"
	"math/big"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"strings"
	"testing"
	"time"
)

type fakeMail struct {
	port     int
	pool     *x509.CertPool
	commands chan string
	message  chan string
}

// startFakeMail speaks just enough SMTP for one message.
func startFakeMail(t *testing.T, security, methods string) *fakeMail {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"localhost"}, NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	f := &fakeMail{pool: x509.NewCertPool(), commands: make(chan string, 50), message: make(chan string, 1)}
	f.pool.AddCert(cert)
	conf := &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	f.port = l.Addr().(*net.TCPAddr).Port
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		if security == MailTls {
			conn = tls.Server(conn, conf)
		}
		r := bufio.NewReader(conn)
		say := func(s string) { io.WriteString(conn, s+"\r\n") }
		say("220 fake")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimSpace(line)
			f.commands <- line
			switch strings.ToUpper(strings.Fields(line + " x")[0]) {
			case "EHLO":
				say("250-localhost")
				if security == MailStartTls {
					say("250-STARTTLS")
				}
				say("250 AUTH " + methods)
			case "STARTTLS":
				say("220 go")
				conn = tls.Server(conn, conf)
				r = bufio.NewReader(conn)
				security = "done"
			case "AUTH":
				if strings.Contains(line, "LOGIN") {
					say("334 " + base64.StdEncoding.EncodeToString([]byte("Username:")))
					u, _ := r.ReadString('\n')
					say("334 " + base64.StdEncoding.EncodeToString([]byte("Password:")))
					p, _ := r.ReadString('\n')
					f.commands <- "login " + strings.TrimSpace(u) + " " + strings.TrimSpace(p)
				}
				say("235 ok")
			case "DATA":
				say("354 go")
				var b strings.Builder
				for {
					l, err := r.ReadString('\n')
					if err != nil || l == ".\r\n" {
						break
					}
					b.WriteString(l)
				}
				f.message <- b.String()
				say("250 ok")
			case "QUIT":
				say("221 bye")
				return
			default:
				say("250 ok")
			}
		}
	}()
	return f
}

func (f *fakeMail) server(security string) *MailServer {
	return &MailServer{Host: "localhost", Port: f.port, Security: security, Username: "u", Password: "secret",
		From: "Sarvdesk <alerts@example.com>", To: []string{"a@example.com", "b@example.com"}, Tls: &tls.Config{ServerName: "localhost", RootCAs: f.pool}}
}

func (f *fakeMail) sawPassword() bool {
	for len(f.commands) > 0 {
		c := <-f.commands
		if strings.HasPrefix(c, "AUTH") || strings.HasPrefix(c, "login") {
			return true
		}
	}
	return false
}

func TestMailIsDelivered(t *testing.T) {
	for _, security := range []string{MailTls, MailStartTls} {
		for _, methods := range []string{"PLAIN LOGIN", "LOGIN"} {
			f := startFakeMail(t, security, methods)
			text := "سلام\nA line longer than the limit " + strings.Repeat("x", 200) + "\n.\nafter a dot"
			if err := f.server(security).Send("Sign-in by علی\r\nBcc: evil@example.com", text); err != nil {
				t.Fatal(security, methods, err)
			}
			m, err := mail.ReadMessage(strings.NewReader(<-f.message))
			if err != nil {
				t.Fatal(err)
			}
			subject, _ := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
			if m.Header.Get("Bcc") != "" || subject != "Sign-in by علی Bcc: evil@example.com" {
				t.Error("a name must not add headers:", m.Header)
			}
			body, _ := io.ReadAll(base64.NewDecoder(base64.StdEncoding, m.Body))
			if string(body) != text {
				t.Errorf("got %q", body)
			}
		}
	}
}

func TestMailAttachment(t *testing.T) {
	f := startFakeMail(t, MailTls, "PLAIN")
	data := []byte(strings.Repeat("\x00\xffbackup", 5000))
	if err := f.server(MailTls).SendFile("Backup", "See the file.", &MailFile{"a.sarvdesk", data}); err != nil {
		t.Fatal(err)
	}
	m, err := mail.ReadMessage(strings.NewReader(<-f.message))
	if err != nil {
		t.Fatal(err)
	}
	_, params, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	r := multipart.NewReader(m.Body, params["boundary"])
	for _, want := range []string{"See the file.", string(data)} {
		p, err := r.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		if b, _ := io.ReadAll(base64.NewDecoder(base64.StdEncoding, p)); string(b) != want {
			t.Error("part differs", p.Header)
		}
	}
}

func TestMailRefusesAnUntrustedServer(t *testing.T) {
	for _, security := range []string{MailTls, MailStartTls} {
		f := startFakeMail(t, security, "PLAIN")
		s := f.server(security)
		s.Tls = nil
		if err := s.Send("x", "x"); err == nil || f.sawPassword() {
			t.Error(security, "accepted an unknown certificate", err)
		}
	}
}

func TestMailNeverSendsAPasswordInTheClear(t *testing.T) {
	f := startFakeMail(t, MailPlain, "PLAIN LOGIN")
	if err := f.server(MailStartTls).Send("x", "x"); err == nil || !strings.Contains(err.Error(), "STARTTLS") || f.sawPassword() {
		t.Error("continued without encryption:", err)
	}
	if err := (&fakeMail{port: 25}).server(MailPlain).Check(); err == nil {
		t.Error("accepted a password without encryption")
	}
}

func TestParseMailList(t *testing.T) {
	list, err := ParseMailList(" a@example.com, Ali <b@example.com>;\nc@example.com ")
	if err != nil || strings.Join(list, " ") != "a@example.com b@example.com c@example.com" {
		t.Error(list, err)
	}
	if _, err := ParseMailList("a@example.com, nonsense"); err == nil {
		t.Error("accepted nonsense")
	}
}
