package ia

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
)

// ---------- Google Gemini (plan gratuito de la API) ----------
//
// Usa la Interactions API de Gemini por HTTP, sin librerías extra.
// - La clave va en la cabecera x-goog-api-key y nunca se escribe en los registros.
// - store=false: Google no guarda la conversación para consultarla después.
// - En el plan gratuito Google puede usar lo enviado para mejorar sus productos, por eso a la IA
//   solo le llegan fotos de productos y números de ventas, nunca datos personales de clientes.
// - Si se pasa el límite gratuito, Gemini responde 429 y no cobra: avisamos y no se descuentan créditos.

const GeminiURLPorDefecto = "https://generativelanguage.googleapis.com/v1beta/interactions"

type Gemini struct {
	clave  string
	modelo string
	url    string
	http   *http.Client
}

func NuevoGemini(clave, modelo, url string) (*Gemini, error) {
	if clave == "" {
		return nil, errors.New("falta GEMINI_API_KEY")
	}
	if url == "" {
		url = GeminiURLPorDefecto
	}
	return &Gemini{clave: clave, modelo: modelo, url: url, http: &http.Client{Timeout: 60 * time.Second}}, nil
}

type parteGemini struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
}

type respuestaGemini struct {
	Status string `json:"status"`
	Steps  []struct {
		Type    string        `json:"type"`
		Content []parteGemini `json:"content"`
	} `json:"steps"`
	Outputs    []parteGemini `json:"outputs"`
	OutputText string        `json:"output_text"`
	Error      *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (g *Gemini) Preguntar(ctx context.Context, instruccion string, imagen []byte, formato string) (string, error) {
	entrada := []parteGemini{}
	if len(imagen) > 0 {
		if formato == "" {
			formato = "image/jpeg"
		}
		entrada = append(entrada, parteGemini{Type: "image", Data: base64.StdEncoding.EncodeToString(imagen), MimeType: formato})
	}
	entrada = append(entrada, parteGemini{Type: "text", Text: instruccion})

	cuerpo, _ := json.Marshal(map[string]any{
		"model": g.modelo,
		"input": entrada,
		"store": false,
		// El límite incluye lo que el modelo "piensa" antes de responder, por eso es holgado.
		"generation_config": map[string]any{"max_output_tokens": 2048, "temperature": 0.3},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.url, bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.clave)

	res, err := g.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("gemini: sin conexión: %w", err)
	}
	defer res.Body.Close()
	datos, _ := io.ReadAll(io.LimitReader(res.Body, 2<<20))

	var r respuestaGemini
	_ = json.Unmarshal(datos, &r)
	switch {
	case res.StatusCode == http.StatusTooManyRequests:
		return "", httpx.NuevoError(http.StatusTooManyRequests, "ia_ocupada",
			"La IA gratuita llegó a su límite por ahora. Inténtalo en un minuto. No se descontaron créditos.")
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		slog.Error("gemini: la clave fue rechazada; revisa GEMINI_API_KEY", "estado", res.StatusCode)
		return "", errors.New("gemini: clave rechazada")
	case res.StatusCode >= 300:
		msg := ""
		if r.Error != nil {
			msg = r.Error.Message
		}
		return "", fmt.Errorf("gemini: estado %d: %s", res.StatusCode, recortar(msg, 300))
	}

	if t := textoDe(r); t != "" {
		return t, nil
	}
	return "", fmt.Errorf("gemini: respuesta sin texto (estado %q)", r.Status)
}

// textoDe junta el texto que respondió el modelo (sin lo que "pensó").
func textoDe(r respuestaGemini) string {
	var b strings.Builder
	for _, s := range r.Steps {
		if s.Type != "" && s.Type != "model_output" {
			continue
		}
		for _, c := range s.Content {
			if c.Type == "" || c.Type == "text" {
				b.WriteString(c.Text)
			}
		}
	}
	if b.Len() == 0 {
		for _, o := range r.Outputs {
			if o.Type == "" || o.Type == "text" {
				b.WriteString(o.Text)
			}
		}
	}
	if b.Len() == 0 {
		b.WriteString(r.OutputText)
	}
	return strings.TrimSpace(b.String())
}

func recortar(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
