package ia

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
)

// Un Gemini falso: comprueba lo que enviamos y responde como la Interactions API.
func TestGeminiEnviaImagenYLeeRespuesta(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-goog-api-key") != "clave-prueba" {
			t.Errorf("falta la clave en la cabecera")
		}
		var in struct {
			Model string        `json:"model"`
			Store *bool         `json:"store"`
			Input []parteGemini `json:"input"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		if in.Model != "modelo-x" || in.Store == nil || *in.Store {
			t.Errorf("modelo o store mal enviados: %+v", in)
		}
		if len(in.Input) != 2 || in.Input[0].Type != "image" || in.Input[0].MimeType != "image/png" || in.Input[0].Data == "" || in.Input[1].Text != "PRODUCTO" {
			t.Errorf("entrada mal armada: %+v", in.Input)
		}
		w.Write([]byte(`{"status":"completed","steps":[{"type":"thought","content":[{"type":"text","text":"pensando"}]},{"type":"model_output","content":[{"type":"text","text":"{\"nombre\":\"Aretes\"}"}]}]}`))
	}))
	defer srv.Close()

	g, err := NuevoGemini("clave-prueba", "modelo-x", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	txt, err := g.Preguntar(context.Background(), "PRODUCTO", []byte{1, 2, 3}, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	var s Sugerencia
	if err := extraerJSON(txt, &s); err != nil || s.Nombre != "Aretes" {
		t.Fatalf("no se leyó la respuesta: %q %v", txt, err)
	}
}

func TestGeminiLimiteGratuitoNoEsErrorGenerico(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":{"message":"quota"}}`))
	}))
	defer srv.Close()
	g, _ := NuevoGemini("k", "m", srv.URL)
	_, err := g.Preguntar(context.Background(), "hola", nil, "")
	var e *httpx.Error
	if !errors.As(err, &e) || e.Codigo != "ia_ocupada" {
		t.Fatalf("esperaba aviso de límite, salió %v", err)
	}
}

func TestGeminiSinClaveNoArranca(t *testing.T) {
	if _, err := NuevoGemini("", "m", ""); err == nil {
		t.Fatal("debió fallar sin clave")
	}
}

// La IA solo puede proponer colores del formulario: lo demás se descarta.
func TestLimpiarSugerenciaColores(t *testing.T) {
	s := Sugerencia{Colores: []string{"negro", "Fucsia neón", "Negro", "Plateado", "Rojo", "Verde"}, Material: "  Cuero "}
	limpiarSugerencia(&s)
	if len(s.Colores) != 3 || s.Colores[0] != "Negro" || s.Colores[1] != "Plateado" || s.Colores[2] != "Rojo" {
		t.Fatalf("colores mal filtrados: %v", s.Colores)
	}
	if s.Material != "Cuero" {
		t.Fatalf("material mal limpiado: %q", s.Material)
	}
}
