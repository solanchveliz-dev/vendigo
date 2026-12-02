package pruebas

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/solanchveliz-dev/vendigo/api/internal/planes"
)

// Lo que las tiendas le pagan a VendiGo con Mercado Pago (cuenta de VendiGo) se activa SOLO cuando Mercado Pago,
// consultado con el token de VendiGo, dice que el pago está aprobado, en soles, por el monto completo y para
// ESE cobro. Repetirlo no suma dos veces, y un aviso sin firma se rechaza.
func TestCobroDeVendiGoConMercadoPago(t *testing.T) {
	necesitaBase(t)
	ctx := context.Background()

	var cobroID string
	falso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token-de-vendigo" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		ref := "vendigo:" + cobroID
		monto := float64(planes.PrecioCreditosIA) / 100
		estado := "approved"
		switch {
		case strings.HasSuffix(r.URL.Path, "/search"):
			json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{{"id": 1, "status": "approved"}}})
			return
		case strings.HasSuffix(r.URL.Path, "/2"): // aprobado, pero por menos
			monto = 1
		case strings.HasSuffix(r.URL.Path, "/3"): // todavía pendiente
			estado = "pending"
		case strings.HasSuffix(r.URL.Path, "/4"): // aprobado, pero de otro cobro
			ref = "vendigo:00000000-0000-0000-0000-000000000000"
		}
		json.NewEncoder(w).Encode(map[string]any{"status": estado, "external_reference": ref, "transaction_amount": monto, "currency_id": "PEN"})
	}))
	defer falso.Close()

	antes := *app
	app.Cfg.MPAPIURL, app.Cfg.MPVendiGoToken, app.Cfg.MPWebhookSecret = falso.URL, "token-de-vendigo", "clave-de-webhooks"
	defer func() { *app = antes }()

	tid := crearTienda(t)
	creditos := func() int {
		return numero(t, `SELECT COALESCE(SUM(cantidad), 0) FROM creditos_extra WHERE tienda_id=$1`, tid)
	}
	cobroID = texto(t, `INSERT INTO pagos_plan (tienda_id, concepto, monto_centimos, metodo, estado, tipo)
		VALUES ($1, '+100 créditos de IA', $2, 'mercadopago', 'pendiente', 'creditos_ia') RETURNING id::text`, tid, planes.PrecioCreditosIA)
	m := planes.Nuevo(app)

	// Pendiente, por menos dinero o de otro cobro: no se activa nada.
	for _, pago := range []string{"3", "2", "4"} {
		if err := m.ProcesarMP(ctx, pago); err != nil {
			t.Fatal(err)
		}
	}
	if n := creditos(); n != 0 {
		t.Fatalf("sin un pago aprobado y completo no debía haber créditos (hay %d)", n)
	}
	if e := texto(t, `SELECT estado FROM pagos_plan WHERE id=$1`, cobroID); e != "pendiente" {
		t.Fatalf("el cobro debía seguir pendiente, quedó %s", e)
	}

	// Un aviso sin firma se rechaza (401) y no activa nada.
	rt := chi.NewRouter()
	m.RutasPublicas(rt)
	req := httptest.NewRequest("POST", "/mercadopago/vendigo/webhook?type=payment&data.id=1", strings.NewReader(`{"type":"payment","data":{"id":"1"}}`))
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("un aviso sin firma debía rechazarse con 401 (respondió %d)", rec.Code)
	}
	if n := creditos(); n != 0 {
		t.Fatalf("un aviso sin firma no debía activar nada (hay %d créditos)", n)
	}

	// Aprobado y completo: se suman los créditos una sola vez, aunque llegue dos veces.
	for range 2 {
		if err := m.ProcesarMP(ctx, "1"); err != nil {
			t.Fatal(err)
		}
	}
	if n := creditos(); n != planes.PaqueteCreditosIA {
		t.Errorf("debían sumarse %d créditos una sola vez (hay %d)", planes.PaqueteCreditosIA, n)
	}
	if e := texto(t, `SELECT estado || '/' || proveedor || '/' || referencia FROM pagos_plan WHERE id=$1`, cobroID); e != "confirmado/mercadopago/mp:1" {
		t.Errorf("el cobro debía quedar confirmado por Mercado Pago, quedó %s", e)
	}

	// El admin solo puede activar a mano un cobro que Mercado Pago ya aprobó (referencia mp:…).
	admin := crearUsuario(t, "admin")
	otro := texto(t, `INSERT INTO pagos_plan (tienda_id, concepto, monto_centimos, metodo, estado, tipo, referencia_tienda)
		VALUES ($1, '+100 créditos de IA', $2, 'mercadopago', 'pendiente', 'creditos_ia', $3) RETURNING id::text`, tid, planes.PrecioCreditosIA, planes.MPIniciado)
	if err := intentar(t, func(tx *sql.Tx) error {
		_, err := planes.ConfirmarPago(ctx, tx, otro, "", admin, "")
		return err
	}); err == nil {
		t.Error("el admin no debía activar un cobro que solo se abrió en Mercado Pago, sin pago aprobado")
	}
	base.Exec(`UPDATE pagos_plan SET referencia_tienda='mp:99' WHERE id=$1`, otro)
	enTransaccion(t, func(tx *sql.Tx) error {
		_, err := planes.ConfirmarPago(ctx, tx, otro, "mp:99", admin, "")
		return err
	})
	if n := creditos(); n != 2*planes.PaqueteCreditosIA {
		t.Errorf("con el pago aprobado por Mercado Pago el admin sí podía activarlo (hay %d créditos)", n)
	}
}

// Los intentos de pago que se amontonan se ordenan solos: el que nunca se pagó se borra y el que SÍ se pagó en
// Mercado Pago se activa en vez de borrarse (así nunca se pierde un pago).
func TestIntentosDePagoNoSeAmontonan(t *testing.T) {
	necesitaBase(t)
	ctx := context.Background()

	var pagado string
	falso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/search"):
			res := []map[string]any{}
			if r.URL.Query().Get("external_reference") == "vendigo:"+pagado {
				res = append(res, map[string]any{"id": 10, "status": "approved"})
			}
			json.NewEncoder(w).Encode(map[string]any{"results": res})
		case strings.HasSuffix(r.URL.Path, "/10"):
			json.NewEncoder(w).Encode(map[string]any{"status": "approved", "external_reference": "vendigo:" + pagado,
				"transaction_amount": float64(planes.PrecioCreditosIA) / 100, "currency_id": "PEN"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer falso.Close()
	antes := *app
	app.Cfg.MPAPIURL, app.Cfg.MPVendiGoToken = falso.URL, "token-de-vendigo"
	defer func() { *app = antes }()

	tid := crearTienda(t)
	nuevo := func() string {
		return texto(t, `INSERT INTO pagos_plan (tienda_id, concepto, monto_centimos, metodo, estado, tipo, referencia_tienda)
			VALUES ($1, '+100 créditos de IA', $2, 'mercadopago', 'pendiente', 'creditos_ia', $3) RETURNING id::text`, tid, planes.PrecioCreditosIA, planes.MPIniciado)
	}
	pagado = nuevo()
	sinPagar := nuevo()

	if err := planes.LimpiarIntentos(ctx, app, tid, "creditos_ia", "", ""); err != nil {
		t.Fatal(err)
	}
	if e := texto(t, `SELECT estado FROM pagos_plan WHERE id=$1`, pagado); e != "confirmado" {
		t.Errorf("el intento que sí se pagó debía activarse, quedó %s", e)
	}
	if n := numero(t, `SELECT count(*) FROM pagos_plan WHERE id=$1`, sinPagar); n != 0 {
		t.Error("el intento que nunca se pagó debía borrarse")
	}
	if n := numero(t, `SELECT COALESCE(SUM(cantidad), 0) FROM creditos_extra WHERE tienda_id=$1`, tid); n != planes.PaqueteCreditosIA {
		t.Errorf("debían sumarse %d créditos por el intento pagado (hay %d)", planes.PaqueteCreditosIA, n)
	}
}
