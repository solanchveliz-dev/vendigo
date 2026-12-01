package planes

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/solanchveliz-dev/vendigo/api/internal/billetera"
	"github.com/solanchveliz-dev/vendigo/api/internal/core"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/tiendas"
)

// CobroVendiGo: cómo le pagan las tiendas a VendiGo (planes, ventas extra, impulsos y créditos de IA).
// Regla de negocio: se paga en línea a la cuenta de VendiGo (Mercado Pago) y se activa solo en cuanto
// el proveedor aprueba el cobro, como al comprar un plan en cualquier app. El admin no confirma pagos: solo
// revisa el caso raro de un cobro que el proveedor aprobó y que no se llegó a activar.
// Los datos de Yape/Plin/banco de VendiGo se guardan en Configuración, pero ya no se ofrecen a las tiendas.
type CobroVendiGo struct {
	Yape          string   `json:"yape"`
	Plin          string   `json:"plin"`
	Titular       string   `json:"titular"`
	TarjetaLink   string   `json:"tarjeta_link"`
	TarjetaMarcas []string `json:"tarjeta_marcas"`
	Banco         string   `json:"banco"`
	Cuenta        string   `json:"cuenta"`
	CCI           string   `json:"cci"`
	BancoTitular  string   `json:"banco_titular"`
	Metodos       []string `json:"metodos"` // mercadopago (en línea); yape, plin, tarjeta, transferencia (antiguos, ya no se ofrecen)
}

// ClavesCobro son las claves de ajustes_plataforma de cada dato.
var ClavesCobro = []string{"planes_yape", "planes_plin", "planes_titular", "planes_tarjeta_link", "planes_tarjeta_marcas", "planes_banco", "planes_cuenta", "planes_cci", "planes_banco_titular"}

func LeerCobro(ctx context.Context, q core.Ejecutor) CobroVendiGo {
	v := map[string]string{}
	if rows, err := q.QueryContext(ctx, `SELECT clave, valor FROM ajustes_plataforma WHERE clave LIKE 'planes_%'`); err == nil {
		for rows.Next() {
			var k, x string
			rows.Scan(&k, &x)
			v[k] = x
		}
		rows.Close()
	}
	c := CobroVendiGo{Yape: v["planes_yape"], Plin: v["planes_plin"], Titular: v["planes_titular"], TarjetaLink: v["planes_tarjeta_link"],
		Banco: v["planes_banco"], Cuenta: v["planes_cuenta"], CCI: v["planes_cci"], BancoTitular: v["planes_banco_titular"], TarjetaMarcas: []string{}, Metodos: []string{}}
	for _, m := range strings.Split(v["planes_tarjeta_marcas"], ",") {
		if m = strings.TrimSpace(m); m != "" {
			c.TarjetaMarcas = append(c.TarjetaMarcas, m)
		}
	}
	for m, ok := range map[string]bool{"yape": c.Yape != "", "plin": c.Plin != "", "tarjeta": c.TarjetaLink != "", "transferencia": c.Cuenta != "" || c.CCI != ""} {
		if ok {
			c.Metodos = append(c.Metodos, m)
		}
	}
	slices.SortFunc(c.Metodos, func(a, b string) int { return slices.Index(ordenMetodos, a) - slices.Index(ordenMetodos, b) })
	return c
}

var ordenMetodos = []string{"mercadopago", "yape", "plin", "tarjeta", "transferencia"}

// metodoValido: el método debe estar entre los que VendiGo tiene configurados.
func metodoValido(ctx context.Context, q core.Ejecutor, metodo string) error {
	if !slices.Contains(LeerCobro(ctx, q).Metodos, metodo) {
		return httpx.Invalido("Elige cómo le pagaste a VendiGo.")
	}
	return nil
}

// POST /vendedor/plan/pagos/{id}/informar: el aviso manual de "ya pagué" ya no se usa (solo pago en línea).
func (m *Modulo) informarPago(w http.ResponseWriter, r *http.Request) error {
	return httpx.Conflicto("solo_en_linea", "Los pagos a VendiGo se hacen en línea (Mercado Pago) y se activan en cuanto se aprueban.")
}

// informarPagoManual era el aviso con n.° de operación de un Yape o transferencia a VendiGo. Se conserva
// sin ruta por si VendiGo vuelve a aceptar pagos manuales.
func (m *Modulo) informarPagoManual(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	tid, err := tiendas.ID(ctx, m.app)
	if err != nil {
		return err
	}
	var in struct {
		Metodo     string `json:"metodo"`
		Referencia string `json:"referencia"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	in.Referencia = strings.TrimSpace(in.Referencia)
	if err := metodoValido(ctx, m.app.DB, in.Metodo); err != nil {
		return err
	}
	if len(in.Referencia) < 4 || len(in.Referencia) > 40 {
		return httpx.Invalido("Escribe el número de operación de tu pago.")
	}
	var tipo string
	m.app.DB.QueryRowContext(ctx, `SELECT tipo FROM pagos_plan WHERE id::text=$1 AND tienda_id=$2`, chi.URLParam(r, "id"), tid).Scan(&tipo)
	if tipo == "creditos_ia" {
		return httpx.Conflicto("solo_en_linea", "Los créditos de IA se pagan con Mercado Pago y se activan en cuanto se aprueba el pago.")
	}
	res, err := m.app.DB.ExecContext(ctx, `UPDATE pagos_plan SET metodo=$3, referencia_tienda=$4 WHERE id::text=$1 AND tienda_id=$2 AND estado='pendiente'`,
		chi.URLParam(r, "id"), tid, in.Metodo, in.Referencia)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return httpx.Conflicto("no_aplica", "Este pago ya fue revisado.")
	}
	httpx.OK(w, map[string]string{"mensaje": "¡Gracias! VendiGo revisará tu pago y te avisará cuando esté activo."})
	return nil
}

// ConfirmarPago marca un pago a VendiGo como confirmado y aplica lo comprado (plan, ventas extra o impulso).
// porAdmin es el admin que lo revisó (vacío si lo confirmó el proveedor); cargo es el id del cobro aprobado:
// "mp:…" (id del pago en Mercado Pago).
func ConfirmarPago(ctx context.Context, tx *sql.Tx, id, referencia, porAdmin, cargo string) (int, error) {
	proveedor := proveedorDe(cargo)
	var tid, tipo, concepto, refTienda string
	var planID, productoID sql.NullString
	var monto, dias int
	var admin any
	if porAdmin != "" {
		admin = porAdmin
	}
	err := tx.QueryRowContext(ctx, `UPDATE pagos_plan SET estado='confirmado', referencia=$2, confirmado_por=$3, confirmado_en=now(),
		metodo = CASE WHEN $4 <> '' THEN $4 ELSE metodo END, proveedor = CASE WHEN $4 <> '' THEN $4 ELSE proveedor END
		WHERE id::text=$1 AND estado='pendiente' RETURNING tienda_id, tipo, plan_id, monto_centimos, concepto, producto_id, dias, referencia_tienda`, id, referencia, admin, proveedor).
		Scan(&tid, &tipo, &planID, &monto, &concepto, &productoID, &dias, &refTienda)
	if core.SinFilas(err) {
		return 0, httpx.Conflicto("no_aplica", "Este pago ya fue revisado.")
	}
	if err != nil {
		return 0, err
	}
	switch {
	case cargo == "" && proveedorDe(refTienda) == "":
		// El admin únicamente puede activar un pago que el proveedor ya cobró y no se llegó a aplicar.
		err = httpx.Conflicto("solo_en_linea", "Los pagos a VendiGo solo se activan con un pago aprobado por Mercado Pago y este no tiene ninguno. Recházalo.")
	case tipo == "creditos_ia":
		err = AplicarCreditosIA(ctx, tx, tid, monto)
	case tipo == "ventas_extra":
		err = AplicarVentasExtra(ctx, tx, tid, monto)
	case tipo == "destacado" && productoID.Valid:
		err = AplicarDestacado(ctx, tx, productoID.String, tid, id, dias)
	case tipo == "destacado":
		err = httpx.Conflicto("sin_producto", "El producto ya no existe. Rechaza el pago y coordina la devolución con la tienda.")
	default:
		err = AplicarPlan(ctx, tx, tid, planID.String, false, monto)
	}
	if err != nil {
		return 0, err
	}
	billetera.Notificar(ctx, tx, tid, "Recibimos tu pago", concepto+": ya está activo. ¡Gracias!", "/vendedor/plan")
	return monto, nil
}

// cobro: cómo pagarle a VendiGo. Solo Mercado Pago; si no está configurado, la lista queda vacía.
func (m *Modulo) cobro(_ context.Context) CobroVendiGo {
	c := CobroVendiGo{TarjetaMarcas: []string{}, Metodos: []string{}}
	if m.app.Cfg.CobroMPListo() {
		c.Metodos = append(c.Metodos, "mercadopago")
	}
	return c
}

// cobroListo: hay al menos un medio en línea para pagarle a VendiGo.
func (m *Modulo) cobroListo() bool { return m.app.Cfg.CobroMPListo() }

// metodoEnLinea: con qué se cobra un pago nuevo a VendiGo.
const metodoEnLinea = "mercadopago"

// proveedorDe reconoce un pago aprobado por su referencia: "mp:…" (Mercado Pago).
func proveedorDe(ref string) string {
	if strings.HasPrefix(ref, "mp:") {
		return "mercadopago"
	}
	return ""
}

var errSinPagoEnLinea = httpx.Conflicto("sin_pago_en_linea", "El pago en línea todavía no está disponible. Escríbenos desde Ayuda.")

// responderUso devuelve el plan y el uso de la tienda, más el id del pago a cobrar (si se creó uno).
func (m *Modulo) responderUso(w http.ResponseWriter, r *http.Request, pagoID string) error {
	ctx := r.Context()
	tid, err := tiendas.ID(ctx, m.app)
	if err != nil {
		return err
	}
	u, err := LeerUso(ctx, m.app.DB, tid)
	if err != nil {
		return err
	}
	httpx.OK(w, struct {
		Uso
		PagoID string `json:"pago_id,omitempty"`
	}{u, pagoID})
	return nil
}
