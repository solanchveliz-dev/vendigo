package avisos

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Un Twilio falso: revisa lo que enviamos y responde como la API real.
func TestTwilioEnviaCodigo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sid, token, ok := r.BasicAuth()
		if !ok || sid != "AC123" || token != "secreto" {
			t.Errorf("autenticación mal enviada")
		}
		if r.URL.Path != "/2010-04-01/Accounts/AC123/Messages.json" {
			t.Errorf("ruta inesperada %s", r.URL.Path)
		}
		r.ParseForm()
		if r.Form.Get("To") != "+51987654321" || r.Form.Get("From") != "+15550001111" || !strings.Contains(r.Form.Get("Body"), "123456") {
			t.Errorf("formulario mal armado: %v", r.Form)
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"sid":"SM1","status":"queued"}`))
	}))
	defer srv.Close()
	tw, err := NuevoTwilio("AC123", "secreto", "+15550001111", "", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := tw.EnviarCodigo(context.Background(), "987654321", "123456"); err != nil {
		t.Fatal(err)
	}
}

// Los errores frecuentes llegan explicados (por ejemplo, número no verificado en la cuenta de prueba).
func TestTwilioErrorExplicado(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"code":21608,"message":"The number is unverified"}`))
	}))
	defer srv.Close()
	tw, _ := NuevoTwilio("AC1", "t", "", "MG1", srv.URL)
	err := tw.EnviarTexto(context.Background(), "987654321", "hola")
	if err == nil || !strings.Contains(err.Error(), "verificados") {
		t.Fatalf("esperaba el aviso de número no verificado, salió %v", err)
	}
}

func TestTwilioSinDatosNoArranca(t *testing.T) {
	if _, err := NuevoTwilio("AC1", "", "+1", "", ""); err == nil {
		t.Fatal("debió fallar sin token")
	}
	if _, err := NuevoTwilio("AC1", "t", "", "", ""); err == nil {
		t.Fatal("debió fallar sin número ni servicio")
	}
}
