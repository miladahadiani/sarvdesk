package utils

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

const (
	MailTls      = "tls"      // encrypted from the start, usually port 465
	MailStartTls = "starttls" // encrypted before anything private is sent, usually port 587
	MailPlain    = "none"     // for a mail server on the same machine or network
)

type MailServer struct {
	Host     string
	Port     int
	Security string
	Username string
	Password string
	From     string
	To       []string
	// Tls is only replaced by tests.
	Tls *tls.Config
}

func ParseMailList(s string) ([]string, error) {
	var list []string
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == '\n' }) {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		a, err := mail.ParseAddress(part)
		if err != nil {
			return nil, fmt.Errorf("%q is not an email address", part)
		}
		list = append(list, a.Address)
	}
	return list, nil
}

func (m *MailServer) Check() error {
	if m.Host == "" || strings.ContainsAny(m.Host, " /:@\r\n") {
		return errors.New("Enter the mail server's name only, such as smtp.example.com.")
	}
	if m.Port < 1 || m.Port > 65535 {
		return errors.New("Enter a port between 1 and 65535.")
	}
	switch m.Security {
	case MailTls, MailStartTls:
	case MailPlain:
		if m.Password != "" {
			return errors.New("A password is never sent without encryption. Choose STARTTLS or TLS.")
		}
	default:
		return errors.New("Choose how the connection is encrypted.")
	}
	if a, err := mail.ParseAddress(m.From); err != nil || a.Address == "" {
		return errors.New("Enter a valid sender address.")
	}
	if len(m.To) == 0 {
		return errors.New("Enter at least one address to alert.")
	}
	return nil
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

type MailFile struct {
	Name string
	Data []byte
}

func writeBase64(b *bytes.Buffer, data []byte) {
	body := base64.StdEncoding.EncodeToString(data)
	for len(body) > 76 {
		b.WriteString(body[:76] + "\r\n")
		body = body[76:]
	}
	b.WriteString(body + "\r\n")
}

func mailMessage(from *mail.Address, to []string, subject, text string, file *MailFile, at time.Time) []byte {
	var b bytes.Buffer
	id, _ := RandomHex(12)
	domain := from.Address[strings.LastIndex(from.Address, "@")+1:]
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\n", from.String(), strings.Join(to, ", "), mime.QEncoding.Encode("utf-8", oneLine(subject)))
	fmt.Fprintf(&b, "Date: %s\r\nMessage-ID: <%s@%s>\r\n", at.Format(time.RFC1123Z), id, domain)
	b.WriteString("MIME-Version: 1.0\r\nAuto-Submitted: auto-generated\r\n")
	const plain = "Content-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\n"
	if file == nil {
		b.WriteString(plain)
		writeBase64(&b, []byte(text))
		return b.Bytes()
	}
	fmt.Fprintf(&b, "Content-Type: multipart/mixed; boundary=%s\r\n\r\n--%s\r\n%s", id, id, plain)
	writeBase64(&b, []byte(text))
	fmt.Fprintf(&b, "--%s\r\nContent-Type: application/octet-stream\r\nContent-Transfer-Encoding: base64\r\nContent-Disposition: attachment; filename=%q\r\n\r\n", id, file.Name)
	writeBase64(&b, file.Data)
	fmt.Fprintf(&b, "--%s--\r\n", id)
	return b.Bytes()
}

// Send delivers one message, or says which step failed.
func (m *MailServer) Send(subject, text string) error {
	return m.SendFile(subject, text, nil)
}

func (m *MailServer) SendFile(subject, text string, file *MailFile) error {
	if err := m.Check(); err != nil {
		return err
	}
	from, err := mail.ParseAddress(m.From)
	if err != nil {
		return err
	}
	conf := &tls.Config{ServerName: m.Host, MinVersion: tls.VersionTLS12}
	if m.Tls != nil {
		conf = m.Tls
	}
	addr := net.JoinHostPort(m.Host, strconv.Itoa(m.Port))
	limit := 20 * time.Second
	if file != nil {
		limit = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	var conn net.Conn
	if m.Security == MailTls {
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: conf}).DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("could not connect: %w", err)
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		return fmt.Errorf("no mail server answered: %w", err)
	}
	defer c.Close()
	if m.Security == MailStartTls {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("the mail server does not offer STARTTLS on this port")
		}
		if err = c.StartTLS(conf); err != nil {
			return fmt.Errorf("encryption failed: %w", err)
		}
	}
	if m.Password != "" {
		auth := smtp.PlainAuth("", m.Username, m.Password, m.Host)
		if ok, methods := c.Extension("AUTH"); ok && !strings.Contains(methods, "PLAIN") && strings.Contains(methods, "LOGIN") {
			auth = &loginAuth{m.Username, m.Password}
		}
		if err = c.Auth(auth); err != nil {
			return fmt.Errorf("the mail server refused the username or password: %w", err)
		}
	}
	if err = c.Mail(from.Address); err != nil {
		return fmt.Errorf("the sender address was refused: %w", err)
	}
	for _, to := range m.To {
		if err = c.Rcpt(to); err != nil {
			return fmt.Errorf("%s was refused: %w", to, err)
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err = w.Write(mailMessage(from, m.To, subject, text, file, time.Now())); err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return fmt.Errorf("the message was refused: %w", err)
	}
	_ = c.Quit()
	return nil
}

// loginAuth is the older sign-in that some servers, such as Microsoft 365, offer instead of PLAIN.
type loginAuth struct{ username, password string }

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS {
		return "", nil, errors.New("unencrypted connection")
	}
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(prompt []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(string(prompt))) {
	case "username:":
		return []byte(a.username), nil
	case "password:":
		return []byte(a.password), nil
	}
	return nil, errors.New("unexpected question from the mail server")
}
