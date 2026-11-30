package pruebas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/solanchveliz-dev/vendigo/api/internal/billetera"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
)

// Almacenamiento falso: firma URLs sin salir a internet.
type almacenFalso struct{}

func (almacenFalso) URLSubida(_ context.Context, _ bool, key, _ string, _ int64) (string, error) {
	return "https://s3.falso/" + key, nil
}
func (almacenFalso) URLLectura(_ context.Context, key string) (string, error) { return "https://s3.falso/leer/" + key, nil }
func (almacenFalso) URLPublica(key string) string                              { return key }
func (almacenFalso) Existe(context.Context, bool, string) bool                  { return true }
func (almacenFalso) Leer(context.Context, bool, string) ([]byte, string, error) { return nil, "", nil }

// "Continuar en mi celular": el QR solo sirve para subir las fotos de la verificación de SU tienda,
// caduca, se cierra al crear otro y no acepta fotos de otra tienda ni formatos que no sean imagen.
func TestVerificacionDesdeElCelular(t *testing.T) {
	necesitaBase(t)
	tid := crearTienda(t)
	duena := texto(t, `SELECT usuario_id::text FROM tiendas WHERE id=$1`, tid)
	copia := *app
	copia.Archivos = almacenFalso{}
	mod := billetera.Nuevo(&copia)

	vendedora := chi.NewRouter()
	mod.RutasVendedor(vendedora)
	publico := chi.NewRouter()
	mod.RutasCelular(publico)

	comoDuena := func(metodo, ruta string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(metodo, ruta, nil)
		req = req.WithContext(httpx.ConUsuario(req.Context(), httpx.Usuario{ID: duena, Rol: "vendedor"}))
		rec := httptest.NewRecorder()
		vendedora.ServeHTTP(rec, req)
		return rec
	}
	celular := func(metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		publico.ServeHTTP(rec, req)
		return rec
	}
	nuevoQR := func() string {
		rec := comoDuena("POST", "/verificacion/celular")
		if rec.Code != 200 {
			t.Fatalf("crear QR respondió %d: %s", rec.Code, rec.Body.String())
		}
		var d struct{ Token string }
		json.Unmarshal(rec.Body.Bytes(), &d)
		if len(d.Token) < 40 {
			t.Fatalf("el código debe ser largo y aleatorio: %q", d.Token)
		}
		return d.Token
	}

	token := nuevoQR()
	if n := numero(t, `SELECT count(*) FROM traspasos_celular WHERE token_hash=$1`, token); n != 0 {
		t.Fatal("el código no debe guardarse tal cual, solo su hash")
	}
	if c := celular("GET", "/verificacion-celular/"+token, "").Code; c != 200 {
		t.Fatalf("el celular debía poder abrir el QR (respondió %d)", c)
	}
	// Solo imágenes.
	if c := celular("POST", "/verificacion-celular/"+token+"/archivo", `{"tipo":"frente","content_type":"image/svg+xml","tamano":1000}`).Code; c != http.StatusBadRequest {
		t.Fatalf("un SVG no se acepta (respondió %d)", c)
	}
	rec := celular("POST", "/verificacion-celular/"+token+"/archivo", `{"tipo":"frente","content_type":"image/jpeg","tamano":1000}`)
	var s struct{ Key string }
	json.Unmarshal(rec.Body.Bytes(), &s)
	if rec.Code != 200 || !strings.HasPrefix(s.Key, "dni/"+tid+"/") {
		t.Fatalf("la foto debe ir a la carpeta privada de su tienda (%d, %q)", rec.Code, s.Key)
	}
	// Una foto de otra tienda no se acepta.
	if c := celular("POST", "/verificacion-celular/"+token+"/foto", `{"tipo":"frente","key":"dni/otra-tienda/x.jpg"}`).Code; c != http.StatusBadRequest {
		t.Fatalf("una foto de otra tienda no se acepta (respondió %d)", c)
	}
	if c := celular("POST", "/verificacion-celular/"+token+"/foto", `{"tipo":"frente","key":"`+s.Key+`"}`).Code; c != 200 {
		t.Fatalf("debía registrar la foto (respondió %d)", c)
	}
	// La computadora la ve.
	if b := comoDuena("GET", "/verificacion/celular").Body.String(); !strings.Contains(b, s.Key) {
		t.Fatalf("la computadora debía ver la foto subida: %s", b)
	}
	// Un QR nuevo cierra el anterior.
	otro := nuevoQR()
	if c := celular("GET", "/verificacion-celular/"+token, "").Code; c != http.StatusGone {
		t.Fatalf("el QR anterior debía dejar de servir (respondió %d)", c)
	}
	// Caducado: no sirve.
	base.Exec(`UPDATE traspasos_celular SET expira_en = now() - interval '1 second' WHERE tienda_id=$1 AND NOT usado`, tid)
	if c := celular("POST", "/verificacion-celular/"+otro+"/archivo", `{"tipo":"selfie","content_type":"image/jpeg","tamano":1000}`).Code; c != http.StatusGone {
		t.Fatalf("un QR vencido no sirve (respondió %d)", c)
	}
	// Un código inventado tampoco.
	if c := celular("GET", "/verificacion-celular/inventado123", "").Code; c != http.StatusGone {
		t.Fatalf("un código inventado no sirve (respondió %d)", c)
	}
}
