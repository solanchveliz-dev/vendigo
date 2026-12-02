package planes

// Cobro de VendiGo con SU PROPIA cuenta de Mercado Pago (Checkout Pro): planes, ventas extra, impulsos y créditos
// de IA. Es distinto del módulo mercadopago, que conecta la cuenta de CADA tienda para cobrar sus ventas.
//
// Reglas de seguridad:
//   - Volver de Mercado Pago no aprueba nada: al volver, la página pide "verificar" y la API CONSULTA el pago en
//     Mercado Pago con el token de VendiGo.
//   - El aviso (webhook) solo se acepta con firma x-signature válida; aun así, el pago se consulta en la API.
//   - Solo se activa si el pago está "approved", en soles, por el monto completo y para ESTE pago (external_reference).
//   - Es idempotente: si el aviso y la verificación llegan juntos, lo comprado se aplica una sola vez.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/solanchveliz-dev/vendigo/api/internal/core"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/mercadopago"
	"github.com/solanchveliz-dev/vendigo/api/internal/tiendas"
)

// MPIniciado marca un pago que ya se abrió en Mercado Pago: así no se borra al pedir otro (podría aprobarse después).
const MPIniciado = "mp-iniciado"

var clienteMP = &http.Client{Timeout: 15 * time.Second}

func referenciaMP(pagoID string) string { return "vendigo:" + pagoID }

// POST /vendedor/plan/pagos/{id}/mercadopago: crea la preferencia en la cuenta de VendiGo y devuelve el enlace.
func (m *Modulo) pagarConMP(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if !m.app.Cfg.CobroMPListo() {
		return httpx.Conflicto("sin_mercadopago", "El pago con Mercado Pago todavía no está disponible.")
	}
	tid, err := tiendas.ID(ctx, m.app)
	if err != nil {
		return err
	}
	id := chi.URLParam(r, "id")
	var concepto string
	var monto int
	err = m.app.DB.QueryRowContext(ctx, `SELECT concepto, monto_centimos FROM pagos_plan WHERE id::text=$1 AND tienda_id=$2 AND estado='pendiente'`, id, tid).Scan(&concepto, &monto)
	if core.SinFilas(err) {
		return httpx.Conflicto("no_aplica", "Este pago ya fue revisado.")
	}
	if err != nil {
		return err
	}
	web := m.app.Cfg.WebURL
	volver := web + "/vendedor/plan/pagos?mp=" + url.QueryEscape(id)
	pref := map[string]any{
		"items":                []map[string]any{{"id": id, "title": "VendiGo · " + concepto, "quantity": 1, "unit_price": float64(monto) / 100, "currency_id": "PEN"}},
		"external_reference":   referenciaMP(id),
		"notification_url":     web + "/api/v1/mercadopago/vendigo/webhook",
		"back_urls":            map[string]string{"success": volver, "pending": volver, "failure": volver},
		"statement_descriptor": "VENDIGO",
		// El enlace vence en 24 h: un pago viejo no se puede abrir otra vez.
		"expires":            true,
		"expiration_date_to": time.Now().Add(24 * time.Hour).Format("2006-01-02T15:04:05.000-07:00"),
	}
	// Mercado Pago solo vuelve solo a la app si la dirección es https (Render sí; localhost no).
	if strings.HasPrefix(web, "https://") {
		pref["auto_return"] = "approved"
	}
	var res struct {
		InitPoint        string `json:"init_point"`
		SandboxInitPoint string `json:"sandbox_init_point"`
	}
	if err := m.llamarMP(ctx, "POST", "/checkout/preferences", pref, &res); err != nil {
		slog.Error("mercadopago vendigo preferencia", "pago", id, "err", err)
		return httpx.Conflicto("mp_error", "Mercado Pago no respondió. Inténtalo en unos segundos.")
	}
	// Desde ahora este pago no se borra al pedir otro (el de Mercado Pago podría aprobarse después).
	m.app.DB.ExecContext(ctx, `UPDATE pagos_plan SET metodo='mercadopago', referencia_tienda=$2 WHERE id::text=$1 AND estado='pendiente' AND referencia_tienda=''`, id, MPIniciado)
	enlace := res.InitPoint
	if m.app.Cfg.MPPrueba && res.SandboxInitPoint != "" {
		enlace = res.SandboxInitPoint
	}
	httpx.OK(w, map[string]string{"url": enlace})
	return nil
}

// POST /vendedor/plan/pagos/{id}/mercadopago/verificar: busca en Mercado Pago los pagos de este cobro y, si hay uno
// aprobado, lo activa. Lo llama la página al volver del checkout y el botón "Revisar mi pago".
func (m *Modulo) verificarMP(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if !m.app.Cfg.CobroMPListo() {
		return httpx.Conflicto("sin_mercadopago", "El pago con Mercado Pago todavía no está disponible.")
	}
	tid, err := tiendas.ID(ctx, m.app)
	if err != nil {
		return err
	}
	id := chi.URLParam(r, "id")
	var estado string
	if err := m.app.DB.QueryRowContext(ctx, `SELECT estado FROM pagos_plan WHERE id::text=$1 AND tienda_id=$2`, id, tid).Scan(&estado); err != nil {
		if core.SinFilas(err) {
			return httpx.ErrNoEncontrado
		}
		return err
	}
	if estado == "pendiente" {
		aprobado, err := buscarAprobado(ctx, m.app, id)
		if err != nil {
			slog.Error("mercadopago vendigo buscar", "pago", id, "err", err)
			return httpx.Conflicto("mp_error", "No pudimos consultar Mercado Pago. Inténtalo en unos segundos.")
		}
		if aprobado != "" {
			if err := m.ProcesarMP(ctx, aprobado); err != nil {
				return err
			}
		}
		m.app.DB.QueryRowContext(ctx, `SELECT estado FROM pagos_plan WHERE id::text=$1`, id).Scan(&estado)
	}
	mensaje := map[string]string{
		"confirmado": "¡Pago aprobado! Ya está activo.",
		"rechazado":  "Este pago fue rechazado. Puedes pedirlo de nuevo.",
	}[estado]
	if mensaje == "" {
		mensaje = "Mercado Pago todavía no aprueba este pago. Si ya pagaste, espera unos minutos y vuelve a revisar."
	}
	httpx.OK(w, map[string]string{"estado": estado, "mensaje": mensaje})
	return nil
}

// POST /api/v1/mercadopago/vendigo/webhook: aviso de Mercado Pago. Sin clave de Webhooks o sin firma válida se
// rechaza siempre. Con firma válida, igual se consulta el pago en la API antes de activar nada.
func (m *Modulo) webhookMP(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	q := r.URL.Query()
	cuerpo, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	var aviso struct {
		Type string `json:"type"`
		Data struct {
			ID json.RawMessage `json:"id"`
		} `json:"data"`
	}
	json.Unmarshal(cuerpo, &aviso)
	secreto := m.app.Cfg.MPWebhookSecret
	if secreto == "" || !mercadopago.FirmaValida(secreto, r.Header.Get("x-signature"), r.Header.Get("x-request-id"), q.Get("data.id")) {
		slog.Warn("mercadopago vendigo webhook rechazado: sin clave, sin firma o firma inválida", "ip", httpx.IP(r))
		return httpx.NuevoError(http.StatusUnauthorized, "firma_invalida", "Firma inválida.")
	}
	dataID := q.Get("data.id")
	if dataID == "" {
		dataID = strings.Trim(string(aviso.Data.ID), `"`)
	}
	tipo := q.Get("type")
	if tipo == "" {
		tipo = aviso.Type
	}
	if tipo != "payment" || dataID == "" || len(dataID) > 40 || !m.app.Cfg.CobroMPListo() {
		w.WriteHeader(http.StatusOK) // otros avisos no nos interesan; 200 para que no se reintenten
		return nil
	}
	if err := m.ProcesarMP(ctx, dataID); err != nil {
		slog.Error("mercadopago vendigo webhook", "pago_mp", dataID, "err", err)
		return err // Mercado Pago reintenta si no respondemos 2xx
	}
	w.WriteHeader(http.StatusOK)
	return nil
}

// ProcesarMP consulta el pago en Mercado Pago y, si corresponde, activa el cobro (ver procesarMP).
func (m *Modulo) ProcesarMP(ctx context.Context, pagoMP string) error {
	return procesarMP(ctx, m.app, pagoMP)
}

func (m *Modulo) llamarMP(ctx context.Context, metodo, ruta string, cuerpo, destino any) error {
	return llamarMP(ctx, m.app, metodo, ruta, cuerpo, destino)
}

// buscarAprobado busca en Mercado Pago un pago APROBADO para este cobro de VendiGo y devuelve su id ("" si no hay).
func buscarAprobado(ctx context.Context, app *core.App, pagoID string) (string, error) {
	var busqueda struct {
		Results []struct {
			ID     json.Number `json:"id"`
			Status string      `json:"status"`
		} `json:"results"`
	}
	q := url.Values{"external_reference": {referenciaMP(pagoID)}, "sort": {"date_created"}, "criteria": {"desc"}}
	if err := llamarMP(ctx, app, "GET", "/v1/payments/search?"+q.Encode(), nil, &busqueda); err != nil {
		return "", err
	}
	for _, p := range busqueda.Results {
		if p.Status == "approved" {
			return p.ID.String(), nil
		}
	}
	return "", nil
}

// LimpiarIntentos ordena los cobros pendientes de un tipo (plan, ventas_extra, creditos_ia o destacado de un producto)
// para que no se amontonen: los que nunca se pagaron se borran; si Mercado Pago dice que uno SÍ se pagó, se activa
// en vez de borrarse (así nunca se pierde un pago). conservar es un id que no se toca (vacío = ninguno).
func LimpiarIntentos(ctx context.Context, app *core.App, tid, tipo, productoID, conservar string) error {
	filas, err := app.DB.QueryContext(ctx, `SELECT id::text, referencia_tienda FROM pagos_plan
		WHERE tienda_id=$1 AND tipo=$2 AND estado='pendiente' AND referencia_tienda IN ('', $3)
		  AND ($4 = '' OR producto_id::text = $4) AND id::text <> $5`, tid, tipo, MPIniciado, productoID, conservar)
	if err != nil {
		return err
	}
	type intento struct{ id, ref string }
	var lista []intento
	for filas.Next() {
		var x intento
		filas.Scan(&x.id, &x.ref)
		lista = append(lista, x)
	}
	filas.Close()
	for _, x := range lista {
		if x.ref == MPIniciado {
			if !app.Cfg.CobroMPListo() {
				continue // sin poder consultar Mercado Pago, no se borra nada que pudo pagarse
			}
			aprobado, err := buscarAprobado(ctx, app, x.id)
			if err != nil {
				slog.Warn("mercadopago vendigo: no se pudo revisar un intento", "pago", x.id, "err", err)
				continue
			}
			if aprobado != "" {
				if err := procesarMP(ctx, app, aprobado); err != nil {
					slog.Error("mercadopago vendigo: activar intento pagado", "pago", x.id, "err", err)
				}
				continue
			}
		}
		app.DB.ExecContext(ctx, `DELETE FROM pagos_plan WHERE id::text=$1 AND estado='pendiente' AND referencia_tienda IN ('', $2)`, x.id, MPIniciado)
	}
	return nil
}

// procesarMP consulta el pago en Mercado Pago (cuenta de VendiGo) y, si está aprobado por el monto completo y en
// soles, activa el cobro de VendiGo al que pertenece. Lo demás (pendiente, rechazado, de otra cuenta) se ignora.
func procesarMP(ctx context.Context, app *core.App, pagoMP string) error {
	var p struct {
		Status            string  `json:"status"`
		ExternalReference string  `json:"external_reference"`
		TransactionAmount float64 `json:"transaction_amount"`
		CurrencyID        string  `json:"currency_id"`
	}
	if err := llamarMP(ctx, app, "GET", "/v1/payments/"+url.PathEscape(pagoMP), nil, &p); err != nil {
		return err
	}
	id, ok := strings.CutPrefix(p.ExternalReference, "vendigo:")
	if !ok || p.Status != "approved" || p.CurrencyID != "PEN" {
		return nil
	}
	var monto int
	var estado string
	if err := app.DB.QueryRowContext(ctx, `SELECT monto_centimos, estado FROM pagos_plan WHERE id::text=$1`, id).Scan(&monto, &estado); err != nil {
		if core.SinFilas(err) {
			slog.Warn("mercadopago vendigo: pago aprobado sin cobro en VendiGo", "pago_mp", pagoMP)
			return nil
		}
		return err
	}
	if estado != "pendiente" {
		if estado != "confirmado" {
			slog.Warn("mercadopago vendigo: aprobado pero el cobro ya estaba "+estado, "pago", id, "pago_mp", pagoMP)
		}
		return nil
	}
	if int(p.TransactionAmount*100+0.5) < monto {
		slog.Warn("mercadopago vendigo: monto menor al del cobro", "pago", id, "pago_mp", pagoMP)
		return nil
	}
	cargo := "mp:" + pagoMP
	err := app.EnTransaccion(ctx, func(tx *sql.Tx) error {
		_, err := ConfirmarPago(ctx, tx, id, cargo, "", cargo)
		return err
	})
	var e *httpx.Error
	if errors.As(err, &e) && e.Codigo == "no_aplica" {
		return nil // el aviso y la verificación llegaron a la vez: ya se aplicó
	}
	if err != nil {
		// El dinero ya se cobró: se deja la referencia para que el admin lo active desde su panel.
		app.DB.ExecContext(ctx, `UPDATE pagos_plan SET referencia_tienda=$2 WHERE id::text=$1 AND estado='pendiente'`, id, cargo)
		return err
	}
	return nil
}

func llamarMP(ctx context.Context, app *core.App, metodo, ruta string, cuerpo, destino any) error {
	var lector io.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			return err
		}
		lector = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, app.Cfg.MPAPIURL+ruta, lector)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+app.Cfg.MPVendiGoToken)
	res, err := clienteMP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		return fmt.Errorf("mercado pago %s %s: %d", metodo, strings.SplitN(ruta, "?", 2)[0], res.StatusCode)
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	return d.Decode(destino)
}
