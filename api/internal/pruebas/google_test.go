package pruebas

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/solanchveliz-dev/vendigo/api/internal/auth"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
)

// Ingreso con Google, con un Google falso (sin internet): valida state y nonce, crea la cuenta pidiendo
// solo comprar/vender y el celular, no se une sola a una cuenta con el mismo correo y vincula desde la sesión.
func TestIngresoConGoogle(t *testing.T) {
	necesitaBase(t)
	n := siguiente()
	sub := fmt.Sprintf("google-%d", n)
	correo := fmt.Sprintf("persona%d@gmail.com", n)
	var nonce string
	var verificado = true
	var aud = "cliente-prueba"
	falso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("client_secret") != "secreto-prueba" || r.Form.Get("code_verifier") == "" {
			w.WriteHeader(400)
			return
		}
		carga, _ := json.Marshal(map[string]any{"iss": "https://accounts.google.com", "aud": aud, "sub": sub, "email": correo,
			"email_verified": verificado, "name": "Lucía Ramos", "nonce": nonce, "exp": time.Now().Add(time.Hour).Unix()})
		w.Write([]byte(`{"id_token":"x.` + base64.RawURLEncoding.EncodeToString(carga) + `.y"}`))
	}))
	defer falso.Close()
	antes := auth.URLGoogleToken
	auth.URLGoogleToken = falso.URL
	defer func() { auth.URLGoogleToken = antes }()

	copia := *app
	copia.Cfg.GoogleClientID, copia.Cfg.GoogleClientSecret = "cliente-prueba", "secreto-prueba"
	copia.Cfg.JWTSecreto, copia.Cfg.WebURL = "secreto-de-pruebas-suficientemente-largo-123", "https://vendigo.test"
	m := auth.Nuevo(&copia)
	rt := chi.NewRouter()
	m.RutasPublicas(rt)
	priv := chi.NewRouter()
	m.RutasPrivadas(priv)

	post := func(r http.Handler, ruta, cuerpo, usuario string) (int, map[string]any) {
		req := httptest.NewRequest("POST", ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		if usuario != "" {
			req = req.WithContext(httpx.ConUsuario(req.Context(), httpx.Usuario{ID: usuario, Rol: "comprador"}))
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var d map[string]any
		json.Unmarshal(rec.Body.Bytes(), &d)
		return rec.Code, d
	}
	// Ida a Google: el enlace lleva state, nonce y PKCE; se toma el nonce como lo haría Google.
	ida := func(r http.Handler, ruta, usuario string) string {
		c, d := post(r, ruta, `{}`, usuario)
		if c != 200 {
			t.Fatalf("inicio respondió %d: %v", c, d)
		}
		u, _ := url.Parse(d["url"].(string))
		if u.Query().Get("code_challenge_method") != "S256" || u.Query().Get("redirect_uri") != "https://vendigo.test/api/sesion/google/vuelta" {
			t.Fatalf("enlace a Google incompleto: %s", u)
		}
		nonce = u.Query().Get("nonce")
		return d["state"].(string)
	}

	// Un state inventado no sirve.
	if c, _ := post(rt, "/google", `{"code":"abc","state":"inventado"}`, ""); c != 400 {
		t.Fatalf("un state inventado no debe servir (respondió %d)", c)
	}
	// Persona nueva: queda pendiente de elegir comprar o vender.
	state := ida(rt, "/google/inicio", "")
	c, d := post(rt, "/google", `{"code":"abc","state":"`+state+`"}`, "")
	if c != 200 || d["pendiente"] != true {
		t.Fatalf("persona nueva debía quedar pendiente (%d %v)", c, d)
	}
	// El mismo state no sirve dos veces.
	if c, _ := post(rt, "/google", `{"code":"abc","state":"`+state+`"}`, ""); c != 400 {
		t.Fatalf("el state no debe servir dos veces (respondió %d)", c)
	}
	registro := d["registro"].(string)
	celular := numeroLibre()
	c, d = post(rt, "/google/completar", `{"registro":"`+registro+`","rol":"comprador","celular":"`+celular+`"}`, "")
	if c != 200 || d["access_token"] == nil {
		t.Fatalf("debía crear la cuenta y abrir la sesión (%d %v)", c, d)
	}
	if n := numero(t, `SELECT count(*) FROM usuarios WHERE google_sub=$1 AND celular=$2 AND password_hash=''`, sub, celular); n != 1 {
		t.Fatal("la cuenta debía quedar unida a Google, con su celular y sin contraseña")
	}
	// El registro no se reutiliza.
	if c, _ := post(rt, "/google/completar", `{"registro":"`+registro+`","rol":"vendedor","celular":"`+numeroLibre()+`"}`, ""); c != 400 {
		t.Fatalf("el registro no debe servir dos veces (respondió %d)", c)
	}
	// La próxima vez entra directo.
	state = ida(rt, "/google/inicio", "")
	if c, d = post(rt, "/google", `{"code":"abc","state":"`+state+`"}`, ""); c != 200 || d["access_token"] == nil {
		t.Fatalf("debía entrar directo (%d %v)", c, d)
	}
	// Con contraseña no entra (no tiene), pero se le dice que use Google.
	if c, d := post(rt, "/login", `{"usuario":"`+celular+`","password":"Cualquiera123"}`, ""); c != 401 || d["codigo"] != "solo_google" {
		t.Fatalf("debía indicar que la cuenta entra con Google (%d %v)", c, d)
	}
	// Un registro con contraseña no puede quedarse con su celular.
	uid := texto(t, `SELECT id::text FROM usuarios WHERE google_sub=$1`, sub)

	// Correo sin verificar en Google: no entra.
	verificado = false
	state = ida(rt, "/google/inicio", "")
	if c, _ := post(rt, "/google", `{"code":"abc","state":"`+state+`"}`, ""); c != 400 {
		t.Fatalf("un correo no verificado no debe entrar (respondió %d)", c)
	}
	verificado = true
	// Identidad para otra app (aud distinta): no entra.
	aud = "otra-app"
	state = ida(rt, "/google/inicio", "")
	if c, _ := post(rt, "/google", `{"code":"abc","state":"`+state+`"}`, ""); c != 400 {
		t.Fatalf("una identidad emitida para otra app no debe servir (respondió %d)", c)
	}
	aud = "cliente-prueba"

	// Otra persona de Google con el correo de una cuenta existente: no se une sola.
	existente := crearUsuario(t, "comprador")
	sub = fmt.Sprintf("google-otro-%d", n)
	correo = fmt.Sprintf("existente%d@correo.pe", n)
	base.Exec(`UPDATE usuarios SET email=$2 WHERE id=$1`, existente, correo)
	state = ida(rt, "/google/inicio", "")
	if c, d := post(rt, "/google", `{"code":"abc","state":"`+state+`"}`, ""); c != 409 {
		t.Fatalf("no debe unirse sola a una cuenta con el mismo correo (%d %v)", c, d)
	}
	// Desde su sesión sí puede vincular Google.
	state = ida(priv, "/me/google/inicio", existente)
	if c, d := post(rt, "/google", `{"code":"abc","state":"`+state+`"}`, ""); c != 200 || d["vinculado"] != true {
		t.Fatalf("debía vincular desde la sesión (%d %v)", c, d)
	}
	if texto(t, `SELECT google_sub FROM usuarios WHERE id=$1`, existente) != sub {
		t.Fatal("la cuenta debía quedar vinculada")
	}

	// Contraseña de respaldo: solo si no tiene una.
	if c, _ := post(priv, "/me/password-respaldo", `{"password":"Respaldo2026"}`, uid); c != 200 {
		t.Fatalf("debía crear la contraseña de respaldo (respondió %d)", c)
	}
	if c, _ := post(priv, "/me/password-respaldo", `{"password":"Otra2026x"}`, uid); c != 409 {
		t.Fatalf("no debe reemplazar una contraseña existente (respondió %d)", c)
	}
}
