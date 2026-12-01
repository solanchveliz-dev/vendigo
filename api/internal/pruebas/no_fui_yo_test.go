package pruebas

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/solanchveliz-dev/vendigo/api/internal/auth"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/seguridad"
)

var reEnlaceNoFuiYo = regexp.MustCompile(`/no-fui-yo#([A-Za-z0-9_\-]+)`)

// Robo de sesión: quien tiene el celular desbloqueado intenta cambiar el correo para quedarse con la cuenta.
//   - Sin la contraseña no puede.
//   - Con la contraseña, el código va al correo NUEVO y el aviso al ANTERIOR con "No fui yo".
//   - "No fui yo" devuelve el correo anterior, cierra todas las sesiones y bloquea la cuenta hasta que la
//     dueña cree una contraseña nueva.
func TestCambioDeCorreoYNoFuiYo(t *testing.T) {
	necesitaBase(t)
	n := siguiente()
	celular := numeroLibre()
	original := fmt.Sprintf("duena%d@correo.pe", n)
	ladron := fmt.Sprintf("ladron%d@correo.pe", n)
	hash, _ := seguridad.HashPassword("Clave-segura1")
	var uid string
	if err := base.QueryRow(`INSERT INTO usuarios (nombre, celular, email, password_hash, rol, email_verificado)
		VALUES ('Rosa Quispe',$1,$2,$3,'vendedor',true) RETURNING id`, celular, original, hash).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	base.Exec(`INSERT INTO refresh_tokens (usuario_id, token_hash, expira_en) VALUES ($1,'sesion-abierta',$2)`, uid, time.Now().Add(time.Hour))

	buzon := &buzonFalso{}
	copia := *app
	copia.Cfg.OTPCanal = "correo"
	copia.Cfg.WebURL = "https://vendigo.test"
	copia.Correo = buzon
	m := auth.Nuevo(&copia)
	pub, priv := chi.NewRouter(), chi.NewRouter()
	m.RutasPublicas(pub)
	m.RutasPrivadas(priv)
	llamar := func(rt chi.Router, conSesion bool, ruta, cuerpo string) (int, map[string]any) {
		req := httptest.NewRequest("POST", ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		if conSesion {
			req = req.WithContext(httpx.ConUsuario(req.Context(), httpx.Usuario{ID: uid, Rol: "vendedor"}))
		}
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, req)
		var d map[string]any
		json.Unmarshal(rec.Body.Bytes(), &d)
		return rec.Code, d
	}
	ultimo := func() (para, texto string) {
		for i := 0; i < 100; i++ {
			buzon.mu.Lock()
			if len(buzon.para) > 0 {
				para, texto = buzon.para[len(buzon.para)-1], buzon.texto[len(buzon.texto)-1]
				buzon.para, buzon.texto = nil, nil
				buzon.mu.Unlock()
				return
			}
			buzon.mu.Unlock()
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("no llegó ningún correo")
		return
	}

	// 1. Sin la contraseña no se puede pedir el cambio.
	if c, _ := llamar(priv, true, "/me/correo/codigo", `{"nuevo":"`+ladron+`","password":"no-la-se"}`); c != 400 {
		t.Fatalf("sin contraseña no debía permitirse (%d)", c)
	}
	// 2. Con la contraseña: el código va al correo nuevo.
	if c, d := llamar(priv, true, "/me/correo/codigo", `{"nuevo":"`+ladron+`","password":"Clave-segura1"}`); c != 200 {
		t.Fatalf("pedir código (%d %v)", c, d)
	}
	para, texto := ultimo()
	if para != ladron {
		t.Fatalf("el código debía ir al correo nuevo, fue a %s", para)
	}
	codigo := reSeisDigitos.FindString(texto)
	if c, d := llamar(priv, true, "/me/correo", `{"codigo":"`+codigo+`"}`); c != 200 {
		t.Fatalf("confirmar cambio (%d %v)", c, d)
	}
	// 3. El aviso llega al correo ANTERIOR con el enlace "No fui yo".
	para, texto = ultimo()
	if para != original || !strings.Contains(texto, "https://vendigo.test/no-fui-yo#") {
		t.Fatalf("el aviso debía ir a %s con el enlace (fue a %s)", original, para)
	}
	token := reEnlaceNoFuiYo.FindStringSubmatch(texto)[1]

	// 4. La dueña toca "No fui yo".
	if c, d := llamar(pub, false, "/no-fui-yo", `{"token":"`+token+`"}`); c != 200 {
		t.Fatalf("no fui yo (%d %v)", c, d)
	}
	var email string
	var protegida bool
	var abiertas int
	base.QueryRow(`SELECT email, bloqueada_por_seguridad FROM usuarios WHERE id=$1`, uid).Scan(&email, &protegida)
	base.QueryRow(`SELECT count(*) FROM refresh_tokens WHERE usuario_id=$1 AND NOT revocado`, uid).Scan(&abiertas)
	if email != original || !protegida || abiertas != 0 {
		t.Fatalf("debía volver el correo, bloquear y cerrar sesiones (correo=%s bloqueada=%v sesiones=%d)", email, protegida, abiertas)
	}
	// El enlace no sirve dos veces.
	if c, _ := llamar(pub, false, "/no-fui-yo", `{"token":"`+token+`"}`); c != 400 {
		t.Fatal("el enlace debía ser de un solo uso")
	}
	// 5. Bloqueada: nadie entra, ni con la contraseña correcta.
	if c, d := llamar(pub, false, "/login", `{"usuario":"`+celular+`","password":"Clave-segura1"}`); c != 423 || d["codigo"] != "cuenta_protegida" {
		t.Fatalf("la cuenta debía estar bloqueada (%d %v)", c, d)
	}
	// 6. La dueña recupera con su correo y vuelve a entrar.
	if c, d := llamar(pub, false, "/recuperar", `{"celular":"`+original+`"}`); c != 200 {
		t.Fatalf("recuperar (%d %v)", c, d)
	}
	para, texto = ultimo()
	if para != original {
		t.Fatalf("el código de recuperación debía ir al correo de la dueña, fue a %s", para)
	}
	codigo = reSeisDigitos.FindString(texto)
	if c, d := llamar(pub, false, "/restablecer", `{"celular":"`+original+`","codigo":"`+codigo+`","password":"Nueva-clave2"}`); c != 200 {
		t.Fatalf("restablecer (%d %v)", c, d)
	}
	if c, d := llamar(pub, false, "/login", `{"usuario":"`+celular+`","password":"Nueva-clave2"}`); c != 200 {
		t.Fatalf("con la clave nueva debía entrar (%d %v)", c, d)
	}
}

// El perfil ya no cambia el correo directamente.
func TestPerfilNoCambiaElCorreoSinCodigo(t *testing.T) {
	necesitaBase(t)
	uid := crearUsuario(t, "comprador")
	m := auth.Nuevo(app)
	priv := chi.NewRouter()
	m.RutasPrivadas(priv)
	req := httptest.NewRequest("PUT", "/me", strings.NewReader(`{"nombre":"Rosa Quispe","email":"otro@correo.pe"}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(httpx.ConUsuario(req.Context(), httpx.Usuario{ID: uid, Rol: "comprador"}))
	rec := httptest.NewRecorder()
	priv.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("cambiar el correo desde el perfil debía pedir el flujo con código (%d)", rec.Code)
	}
}
