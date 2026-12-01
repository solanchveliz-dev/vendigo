package pruebas

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/solanchveliz-dev/vendigo/api/internal/planes"
)

// Los créditos de IA extra se pagan a VendiGo con Mercado Pago y se entregan recién cuando el cobro se aprueba.
func TestCreditosIASoloSeEntreganConCobroAprobado(t *testing.T) {
	necesitaBase(t)
	ctx := context.Background()
	tid := crearTienda(t)
	admin := crearUsuario(t, "admin")
	creditos := func() int {
		return numero(t, `SELECT COALESCE(SUM(cantidad), 0) FROM creditos_extra WHERE tienda_id=$1`, tid)
	}
	pedir := func() string {
		return texto(t, `INSERT INTO pagos_plan (tienda_id, concepto, monto_centimos, metodo, estado, tipo)
			VALUES ($1, '+100 créditos de IA', $2, 'mercadopago', 'pendiente', 'creditos_ia') RETURNING id::text`, tid, planes.PrecioCreditosIA)
	}

	// 1. Pedirlos no entrega nada.
	id := pedir()
	if n := creditos(); n != 0 {
		t.Fatalf("pedir créditos no debe entregarlos antes del pago (hay %d)", n)
	}

	// 2. El admin no puede confirmarlos a mano si Mercado Pago no aprobó un pago.
	err := intentar(t, func(tx *sql.Tx) error {
		_, err := planes.ConfirmarPago(ctx, tx, id, "12345678", admin, "")
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "Mercado Pago") {
		t.Errorf("confirmar sin pago aprobado debía rechazarse (error: %v)", err)
	}
	if n := creditos(); n != 0 {
		t.Errorf("sin pago aprobado no debe haber créditos (hay %d)", n)
	}

	// 3. Con el pago aprobado por Mercado Pago se suman los 100 créditos y el cobro queda confirmado.
	enTransaccion(t, func(tx *sql.Tx) error {
		_, err := planes.ConfirmarPago(ctx, tx, id, "mp:111", "", "mp:111")
		return err
	})
	if n := creditos(); n != planes.PaqueteCreditosIA {
		t.Errorf("con el pago aprobado debían sumarse %d créditos (hay %d)", planes.PaqueteCreditosIA, n)
	}
	if e := texto(t, `SELECT estado || '/' || metodo FROM pagos_plan WHERE id=$1`, id); e != "confirmado/mercadopago" {
		t.Errorf("el cobro debía quedar confirmado por Mercado Pago, quedó %s", e)
	}

	// 4. Si Mercado Pago aprobó pero no se llegó a aplicar, el admin sí puede activarlo con ese pago.
	id2 := pedir()
	if _, err := base.Exec(`UPDATE pagos_plan SET referencia_tienda='mp:222' WHERE id=$1`, id2); err != nil {
		t.Fatal(err)
	}
	enTransaccion(t, func(tx *sql.Tx) error {
		_, err := planes.ConfirmarPago(ctx, tx, id2, "mp:222", admin, "")
		return err
	})
	if n := creditos(); n != 2*planes.PaqueteCreditosIA {
		t.Errorf("tras activar el pago aprobado debían ser %d créditos (hay %d)", 2*planes.PaqueteCreditosIA, n)
	}
}

// Regla general: ningún cobro de VendiGo (plan, ventas extra, impulso o créditos) se activa sin un pago aprobado
// por Mercado Pago. Con el pago aprobado se activa solo, sin que el admin confirme nada.
func TestCobrosDeVendiGoSoloSeActivanConPagoAprobado(t *testing.T) {
	necesitaBase(t)
	ctx := context.Background()
	tid := crearTienda(t)
	admin := crearUsuario(t, "admin")
	ventas := func() int {
		return numero(t, `SELECT COALESCE(SUM(cantidad), 0) FROM ventas_extra WHERE tienda_id=$1`, tid)
	}
	id := texto(t, `INSERT INTO pagos_plan (tienda_id, concepto, monto_centimos, metodo, estado, tipo)
		VALUES ($1, '+20 ventas', 500, 'mercadopago', 'pendiente', 'ventas_extra') RETURNING id::text`, tid)

	// Un admin no puede activar a mano un pago sin cobro aprobado (por ejemplo, un Yape informado).
	err := intentar(t, func(tx *sql.Tx) error {
		_, err := planes.ConfirmarPago(ctx, tx, id, "12345678", admin, "")
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "Mercado Pago") {
		t.Errorf("activar ventas extra sin pago aprobado debía rechazarse (error: %v)", err)
	}
	if n := ventas(); n != 0 {
		t.Errorf("sin pago aprobado no debe sumarse ninguna venta (hay %d)", n)
	}

	// Con el pago aprobado por Mercado Pago se suman solas.
	enTransaccion(t, func(tx *sql.Tx) error {
		_, err := planes.ConfirmarPago(ctx, tx, id, "mp:333", "", "mp:333")
		return err
	})
	if n := ventas(); n != 20 {
		t.Errorf("con el pago aprobado debían sumarse 20 ventas (hay %d)", n)
	}
}
