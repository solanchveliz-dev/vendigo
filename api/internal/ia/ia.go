package ia

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/solanchveliz-dev/vendigo/api/internal/core"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/planes"
	"github.com/solanchveliz-dev/vendigo/api/internal/tiendas"
)

// La IA no responde mensajes: automatiza tareas del vendedor. Cada herramienta gasta créditos del plan.
var Costos = map[string]int{"publicar_con_foto": 3, "analista_ventas": 2, "resumen_opiniones": 0}

// El paquete extra (100 créditos por S/ 5) se define en planes: es un pago a VendiGo con Mercado Pago.
const paqueteCreditos = planes.PaqueteCreditosIA

type Modulo struct {
	app       *core.App
	proveedor Proveedor
}

func Nuevo(app *core.App, p Proveedor) *Modulo { return &Modulo{app: app, proveedor: p} }

func (m *Modulo) RutasVendedor(r chi.Router) {
	r.Method("GET", "/ia", httpx.Handler(m.estado))
	r.Method("POST", "/ia/creditos-extra", httpx.Handler(m.comprarCreditos))
	r.Group(func(r chi.Router) {
		r.Use(httpx.Limite(30, time.Minute))
		r.Method("POST", "/ia/publicar-con-foto", httpx.Handler(m.publicarConFoto))
		r.Method("POST", "/ia/analista", httpx.Handler(m.analista))
	})
}

var lima = time.FixedZone("Lima", -5*3600)

func inicioMes() time.Time {
	n := time.Now().In(lima)
	return time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, lima)
}

type Creditos struct {
	Plan   int            `json:"del_plan"`
	Extra  int            `json:"extra"`
	Usados int            `json:"usados"`
	Quedan int            `json:"quedan"`
	Costos map[string]int `json:"costos"`
	// MercadoPago: los créditos extra se pueden pagar con la cuenta de Mercado Pago de VendiGo.
	MercadoPago bool `json:"mercadopago"`
}

func (m *Modulo) leer(ctx context.Context, q core.Ejecutor, tid string) (Creditos, error) {
	c := Creditos{Costos: Costos}
	mes := inicioMes()
	if err := q.QueryRowContext(ctx, `SELECT p.creditos_ia FROM suscripciones s JOIN planes p ON p.id=s.plan_id WHERE s.tienda_id=$1 AND s.activa`, tid).Scan(&c.Plan); err != nil {
		return c, err
	}
	q.QueryRowContext(ctx, `SELECT COALESCE(SUM(cantidad),0) FROM creditos_extra WHERE tienda_id=$1 AND periodo=$2`, tid, mes.Format("2006-01-02")).Scan(&c.Extra)
	q.QueryRowContext(ctx, `SELECT COALESCE(SUM(creditos),0) FROM uso_ia WHERE tienda_id=$1 AND creado_en >= $2`, tid, mes).Scan(&c.Usados)
	c.Quedan = max(c.Plan+c.Extra-c.Usados, 0)
	return c, nil
}

func (m *Modulo) estado(w http.ResponseWriter, r *http.Request) error {
	tid, err := tiendas.ID(r.Context(), m.app)
	if err != nil {
		return err
	}
	c, err := m.leer(r.Context(), m.app.DB, tid)
	if err != nil {
		return err
	}
	c.MercadoPago = m.app.Cfg.CobroMPListo()
	httpx.OK(w, c)
	return nil
}

// usar valida los créditos, ejecuta la herramienta y solo descuenta si salió bien.
func (m *Modulo) usar(ctx context.Context, tid, herramienta string, fn func() (any, error)) (any, Creditos, error) {
	c, err := m.leer(ctx, m.app.DB, tid)
	if err != nil {
		return nil, c, err
	}
	costo := Costos[herramienta]
	if c.Quedan < costo {
		return nil, c, httpx.Conflicto("sin_creditos", fmt.Sprintf("No te quedan créditos de IA este mes. Compra +%d créditos por S/ 5 o cambia de plan.", paqueteCreditos))
	}
	res, err := fn()
	if err != nil {
		slog.Error("ia", "herramienta", herramienta, "err", err)
		if _, ok := err.(*httpx.Error); ok {
			return nil, c, err
		}
		return nil, c, httpx.NuevoError(http.StatusBadGateway, "ia_no_disponible", "La IA no pudo leer la imagen. Inténtalo de nuevo o completa los datos a mano. No se descontaron créditos.")
	}
	if costo > 0 {
		m.app.DB.ExecContext(ctx, `INSERT INTO uso_ia (tienda_id, herramienta, creditos) VALUES ($1,$2,$3)`, tid, herramienta, costo)
	}
	c, _ = m.leer(ctx, m.app.DB, tid)
	return res, c, nil
}

func (m *Modulo) imagen(ctx context.Context, tid, key, tipo string, publico bool) ([]byte, string, error) {
	if !strings.HasPrefix(key, tipo+"/"+tid+"/") {
		return nil, "", httpx.Invalido("La imagen no pertenece a tu tienda.")
	}
	data, ct, err := m.app.Archivos.Leer(ctx, publico, key)
	if err != nil {
		return nil, "", httpx.Invalido("No encontramos la imagen. Súbela de nuevo.")
	}
	return data, ct, nil
}

// ---------- publicar con foto ----------

type Sugerencia struct {
	Nombre          string   `json:"nombre"`
	Descripcion     string   `json:"descripcion"`
	Categoria       string   `json:"categoria"`
	Caracteristicas []string `json:"caracteristicas"`
	Colores         []string `json:"colores"`  // solo de ColoresPermitidos (los mismos que elige la vendedora)
	Material        string   `json:"material"` // vacío si no se nota en la foto
}

// ColoresPermitidos son los colores que ofrece el formulario de publicar (web: COLORES en catalogo-productos.ts).
// La IA solo puede usar estos nombres, así cada color cae en un botón que la vendedora puede quitar.
var ColoresPermitidos = []string{"Negro", "Blanco", "Gris", "Azul marino", "Celeste", "Rojo", "Rosado", "Verde", "Beige", "Marrón", "Mostaza", "Morado", "Dorado", "Plateado"}

const instruccionProducto = `Eres un asistente que ayuda a emprendedores peruanos a publicar PRODUCTOS en su tienda online.
Mira la foto y responde SOLO con un JSON con este formato:
{"nombre":"...","descripcion":"...","categoria":"...","caracteristicas":["...","..."],"colores":["..."],"material":"..."}
Reglas: nombre de máximo 60 caracteres; descripción de 2 o 3 oraciones, clara y sin exagerar; categoría de 1 o 2 palabras
(el tipo de producto, ej. "Audífonos", "Polo", "Taza"); hasta 4 características visibles en la foto.
colores: los colores principales del producto que se ven en la foto (máximo 3), usando SOLO estos nombres:
Negro, Blanco, Gris, Azul marino, Celeste, Rojo, Rosado, Verde, Beige, Marrón, Mostaza, Morado, Dorado, Plateado.
material: el material principal solo si se nota claramente en la foto (ej. "Cuero", "Madera", "Algodón", "Cerámica"); si no, "".
No inventes marcas, medidas ni materiales que no se vean. Español de Perú.`

// limpiarSugerencia deja solo colores válidos (sin repetir) y recorta lo que venga de más.
func limpiarSugerencia(s *Sugerencia) {
	validos := map[string]string{}
	for _, c := range ColoresPermitidos {
		validos[strings.ToLower(c)] = c
	}
	vistos := map[string]bool{}
	colores := []string{}
	for _, c := range s.Colores {
		if v, ok := validos[strings.ToLower(strings.TrimSpace(c))]; ok && !vistos[v] && len(colores) < 3 {
			vistos[v] = true
			colores = append(colores, v)
		}
	}
	s.Colores = colores
	if len(s.Caracteristicas) > 4 {
		s.Caracteristicas = s.Caracteristicas[:4]
	}
	s.Material = strings.TrimSpace(s.Material)
	if len([]rune(s.Material)) > 40 {
		s.Material = ""
	}
}

func (m *Modulo) publicarConFoto(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	tid, err := tiendas.ID(ctx, m.app)
	if err != nil {
		return err
	}
	var in struct {
		ImagenKey string `json:"imagen_key"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	res, c, err := m.usar(ctx, tid, "publicar_con_foto", func() (any, error) {
		img, ct, err := m.imagen(ctx, tid, in.ImagenKey, "producto", true)
		if err != nil {
			return nil, err
		}
		txt, err := m.proveedor.Preguntar(ctx, instruccionProducto, img, ct)
		if err != nil {
			return nil, err
		}
		var s Sugerencia
		if err := extraerJSON(txt, &s); err != nil {
			return nil, err
		}
		limpiarSugerencia(&s)
		return s, nil
	})
	if err != nil {
		return err
	}
	httpx.OK(w, map[string]any{"sugerencia": res, "creditos": c, "aviso": "Revisa los datos antes de publicar."})
	return nil
}

// comprarCreditos crea el pago de +100 créditos para cobrarlo en línea. NO entrega los créditos: se suman recién
// cuando Mercado Pago aprueba el pago (/vendedor/plan/pagos/{id}/mercadopago → planes.ConfirmarPago).
func (m *Modulo) comprarCreditos(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if !m.app.Cfg.CobroMPListo() {
		return httpx.Conflicto("sin_pago_en_linea", "La compra de créditos en línea todavía no está disponible.")
	}
	tid, err := tiendas.ID(ctx, m.app)
	if err != nil {
		return err
	}
	// Los intentos anteriores que nunca se pagaron se borran; si alguno sí se pagó, se activa en vez de borrarse.
	if err := planes.LimpiarIntentos(ctx, m.app, tid, "creditos_ia", "", ""); err != nil {
		return err
	}
	var id string
	err = m.app.EnTransaccion(ctx, func(tx *sql.Tx) error {
		// Un intento anterior que no llegó a cobrarse se reemplaza por este.
		if _, err := tx.ExecContext(ctx, `DELETE FROM pagos_plan WHERE tienda_id=$1 AND tipo='creditos_ia' AND estado='pendiente' AND referencia_tienda=''`, tid); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, `INSERT INTO pagos_plan (tienda_id, concepto, monto_centimos, metodo, estado, tipo)
			VALUES ($1,$2,$3,$4,'pendiente','creditos_ia') RETURNING id::text`,
			tid, fmt.Sprintf("+%d créditos de IA", paqueteCreditos), planes.PrecioCreditosIA, "mercadopago").Scan(&id)
	})
	if err != nil {
		return err
	}
	httpx.OK(w, map[string]any{"id": id, "monto_centimos": planes.PrecioCreditosIA, "creditos": paqueteCreditos})
	return nil
}
