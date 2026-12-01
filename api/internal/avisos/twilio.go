package avisos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Twilio envía los SMS (códigos y avisos) con la API de mensajes de Twilio, sin librerías extra.
// - La cuenta (SID) y el token van en la autenticación básica; el token nunca se escribe en los registros.
// - Se envía desde un número de Twilio (TWILIO_DESDE) o desde un servicio de mensajería (TWILIO_SERVICIO).
// - Los errores más comunes se traducen a un mensaje claro para el panel de administración.
type Twilio struct {
	sid, token, desde, servicio string
	base                        string
	http                        *http.Client
}

const TwilioURLPorDefecto = "https://api.twilio.com"

func NuevoTwilio(sid, token, desde, servicio, base string) (*Twilio, error) {
	if sid == "" || token == "" {
		return nil, errors.New("faltan TWILIO_SID o TWILIO_TOKEN")
	}
	if desde == "" && servicio == "" {
		return nil, errors.New("falta TWILIO_DESDE (número de Twilio) o TWILIO_SERVICIO")
	}
	if base == "" {
		base = TwilioURLPorDefecto
	}
	return &Twilio{sid: sid, token: token, desde: desde, servicio: servicio, base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 15 * time.Second}}, nil
}

func (t *Twilio) EnviarCodigo(ctx context.Context, celular, codigo string) error {
	return t.EnviarTexto(ctx, celular, fmt.Sprintf("VendiGo: tu codigo es %s. Vence en 10 minutos. No lo compartas con nadie.", codigo))
}

func (t *Twilio) EnviarTexto(ctx context.Context, celular, texto string) error {
	form := url.Values{"To": {"+51" + celular}, "Body": {texto}}
	if t.servicio != "" {
		form.Set("MessagingServiceSid", t.servicio)
	} else {
		form.Set("From", t.desde)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		t.base+"/2010-04-01/Accounts/"+url.PathEscape(t.sid)+"/Messages.json", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.SetBasicAuth(t.sid, t.token)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := t.http.Do(req)
	if err != nil {
		return fmt.Errorf("twilio: sin conexión: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 300 {
		return nil
	}
	var e struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	datos, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	_ = json.Unmarshal(datos, &e)
	return errors.New(explicarTwilio(res.StatusCode, e.Code, e.Message))
}

// explicarTwilio convierte los errores frecuentes de Twilio en algo que se entienda.
func explicarTwilio(estado, codigo int, mensaje string) string {
	switch codigo {
	case 21608:
		return "twilio: la cuenta de prueba solo envía a números verificados. Verifica este celular en Twilio (Phone Numbers → Verified Caller IDs)."
	case 21408:
		return "twilio: los SMS a Perú no están habilitados. Actívalos en Twilio (Messaging → Settings → Geo permissions → Perú)."
	case 21211, 21614:
		return "twilio: el celular no es válido para SMS."
	case 20003:
		return "twilio: TWILIO_SID o TWILIO_TOKEN no son correctos."
	case 21606, 21212:
		return "twilio: TWILIO_DESDE no es un número de tu cuenta de Twilio que pueda enviar SMS."
	}
	if len(mensaje) > 200 {
		mensaje = mensaje[:200]
	}
	return fmt.Sprintf("twilio: estado %d, código %d: %s", estado, codigo, mensaje)
}
