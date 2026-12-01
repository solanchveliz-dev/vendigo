package avisos

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/solanchveliz-dev/vendigo/api/internal/config"
	"github.com/solanchveliz-dev/vendigo/api/internal/core"
)

// SMTP envía correos con un servidor SMTP (por ejemplo, Gmail con una contraseña de aplicación).
// Usa STARTTLS en el puerto 587 o TLS directo en el 465; nunca envía la clave sin cifrar.
type SMTP struct {
	host, puerto, usuario, clave, desde, nombre string
}

func NuevoSMTP(host, puerto, usuario, clave, desde, nombre string) (*SMTP, error) {
	if host == "" || usuario == "" || clave == "" {
		return nil, errors.New("faltan SMTP_HOST, SMTP_USUARIO o SMTP_CLAVE")
	}
	if puerto == "" {
		puerto = "587"
	}
	if desde == "" {
		desde = usuario
	}
	if nombre == "" {
		nombre = "VendiGo"
	}
	return &SMTP{host: host, puerto: puerto, usuario: usuario, clave: clave, desde: desde, nombre: nombre}, nil
}

// limpio evita que un dato meta cabeceras extra en el correo (saltos de línea).
func limpio(s string) string { return strings.NewReplacer("\r", "", "\n", "").Replace(s) }

func (s *SMTP) mensaje(para, asunto, texto string) []byte {
	var b strings.Builder
	b.WriteString("From: " + mime.QEncoding.Encode("utf-8", s.nombre) + " <" + limpio(s.desde) + ">\r\n")
	b.WriteString("To: " + limpio(para) + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", limpio(asunto)) + "\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(strings.ReplaceAll(texto, "\n", "\r\n"))
	return []byte(b.String())
}

func (s *SMTP) Enviar(ctx context.Context, para, asunto, texto string) error {
	para = limpio(strings.TrimSpace(para))
	if !strings.Contains(para, "@") {
		return errors.New("correo: destinatario no válido")
	}
	d := net.Dialer{Timeout: 15 * time.Second}
	direccion := net.JoinHostPort(s.host, s.puerto)
	var conn net.Conn
	var err error
	if s.puerto == "465" {
		conn, err = tls.DialWithDialer(&d, "tcp", direccion, &tls.Config{ServerName: s.host})
	} else {
		conn, err = d.DialContext(ctx, "tcp", direccion)
	}
	if err != nil {
		return fmt.Errorf("correo: sin conexión con %s: %w", s.host, err)
	}
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("correo: %w", err)
	}
	defer c.Close()
	if s.puerto != "465" {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("correo: el servidor no ofrece cifrado (STARTTLS)")
		}
		if err := c.StartTLS(&tls.Config{ServerName: s.host}); err != nil {
			return fmt.Errorf("correo: %w", err)
		}
	}
	if err := c.Auth(smtp.PlainAuth("", s.usuario, s.clave, s.host)); err != nil {
		return errors.New("correo: el servidor rechazó el usuario o la clave (revisa SMTP_USUARIO y la contraseña de aplicación)")
	}
	if err := c.Mail(s.desde); err != nil {
		return fmt.Errorf("correo: %w", err)
	}
	if err := c.Rcpt(para); err != nil {
		return fmt.Errorf("correo: destinatario rechazado: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("correo: %w", err)
	}
	if _, err := w.Write(s.mensaje(para, asunto, texto)); err != nil {
		return fmt.Errorf("correo: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("correo: %w", err)
	}
	return c.Quit()
}

// ElegirCorreo devuelve por dónde salen los correos: SMTP si está configurado, si no la consola.
func ElegirCorreo(cfg config.Config) (core.Correo, error) {
	if cfg.SMTPUsuario == "" {
		return core.CorreoConsola{}, nil
	}
	s, err := NuevoSMTP(cfg.SMTPHost, cfg.SMTPPuerto, cfg.SMTPUsuario, cfg.SMTPClave, cfg.CorreoDesde, "VendiGo")
	if err != nil {
		return nil, err
	}
	slog.Info("correo: usando SMTP", "servidor", cfg.SMTPHost)
	return s, nil
}
