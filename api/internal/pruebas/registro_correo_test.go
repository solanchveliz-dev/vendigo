package pruebas

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/solanchveliz-dev/vendigo/api/internal/auth"
)

// buzonFalso guarda los correos en vez de enviarlos (los avisos de seguridad se envían en segundo plano).
type buzonFalso struct {
	mu                  sync.Mutex
	para, asunto, texto []string
}

func (b *buzonFalso) Enviar(_ context.Context, para, asunto, texto string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.para, b.asunto, b.texto = append(b.para, para), append(b.asunto, asunto), append(b.texto, texto)
	return nil
}

var reSeisDigitos = regexp.MustCompile(`\b(\d{6})\b`)

// Sin SMS: el código llega al correo, confirma la cuenta (correo, no celular) y sirve para recuperar la clave.
func TestRegistroConCodigoPorCorreo(t *testing.T) {
	necesitaBase(t)
	n := siguiente()
	celular := numeroLibre()
	correo := fmt.Sprintf("nueva%d@correo.pe", n)

	buzon := &buzonFalso{}
	copia := *app
	copia.Cfg.OTPCanal = "correo"
	copia.Cfg.JWTSecreto = "secreto-de-pruebas-suficientemente-largo-123"
	copia.Correo = buzon
	m := auth.Nuevo(&copia)
	rt := chi.NewRouter()
	m.RutasPublicas(rt)

	post := func(ruta, cuerpo string) (int, map[string]any) {
		req := httptest.NewRequest("POST", ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		var d map[string]any
		json.Unmarshal(rec.Body.Bytes(), &d)
		return rec.Code, d
	}

	// Sin correo no se puede: es a donde llega el código.
	if c, _ := post("/registro", `{"nombre":"Rosa Quispe","celular":"`+celular+`","password":"Clave-segura1","rol":"comprador"}`); c != 400 {
		t.Fatalf("sin correo debía pedirlo (respondió %d)", c)
	}
	c, d := post("/registro", `{"nombre":"Rosa Quispe","celular":"`+celular+`","email":"`+correo+`","password":"Clave-segura1","rol":"comprador"}`)
	if c != 200 || d["canal"] != "correo" || d["codigo_dev"] != nil {
		t.Fatalf("debía enviar el código al correo, sin mostrarlo (%d %v)", c, d)
	}
	if len(buzon.para) != 1 || buzon.para[0] != correo {
		t.Fatalf("el código debía llegar a %s: %v", correo, buzon.para)
	}
	codigo := reSeisDigitos.FindString(buzon.texto[0])

	// Antes de confirmar no entra.
	if c, d := post("/login", `{"usuario":"`+correo+`","password":"Clave-segura1"}`); c != 403 {
		t.Fatalf("sin confirmar no debía entrar (%d %v)", c, d)
	}
	if c, d := post("/verificar", `{"celular":"`+celular+`","codigo":"`+codigo+`"}`); c != 200 || d["access_token"] == nil {
		t.Fatalf("el código del correo debía confirmar la cuenta (%d %v)", c, d)
	}
	var celVer, mailVer bool
	base.QueryRow(`SELECT celular_verificado, email_verificado FROM usuarios WHERE celular=$1`, celular).Scan(&celVer, &mailVer)
	if celVer || !mailVer {
		t.Fatalf("se comprobó el correo, no el celular (celular=%v correo=%v)", celVer, mailVer)
	}
	if c, d := post("/login", `{"usuario":"`+correo+`","password":"Clave-segura1"}`); c != 200 {
		t.Fatalf("confirmada debía entrar (%d %v)", c, d)
	}

	// Olvidé mi contraseña, escribiendo el correo: el código llega al correo.
	base.Exec(`UPDATE codigos_otp SET creado_en = creado_en - interval '5 minutes' WHERE celular=$1`, celular)
	if c, d := post("/recuperar", `{"celular":"`+correo+`"}`); c != 200 {
		t.Fatalf("recuperar con correo falló (%d %v)", c, d)
	}
	codigo = reSeisDigitos.FindString(buzon.texto[len(buzon.texto)-1])
	if c, d := post("/restablecer", `{"celular":"`+correo+`","codigo":"`+codigo+`","password":"Otra-clave2"}`); c != 200 {
		t.Fatalf("restablecer con correo falló (%d %v)", c, d)
	}
	if c, _ := post("/login", `{"usuario":"`+celular+`","password":"Otra-clave2"}`); c != 200 {
		t.Fatal("debía entrar con la clave nueva")
	}
	_ = http.StatusOK
}
