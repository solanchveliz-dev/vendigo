package billetera

// "Continuar en mi celular" para la verificación de identidad.
// La vendedora genera un QR en la computadora; al escanearlo, el celular abre una página SIN sesión que
// solo puede subir las 3 fotos (frente, reverso, selfie) de SU tienda. Reglas:
//   · el código es aleatorio (256 bits) y en la base se guarda solo su hash;
//   · caduca a los 10 minutos, queda cerrado al enviar la verificación y al crear otro QR (uno activo por tienda);
//   · no sirve para nada más: no abre la cuenta, ni el panel, ni los pedidos;
//   · las fotos van al bucket privado, solo JPG, PNG o WEBP de hasta 5 MB, con la misma ruta que exige el envío.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/solanchveliz-dev/vendigo/api/internal/core"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/seguridad"
	"github.com/solanchveliz-dev/vendigo/api/internal/tiendas"
)

const duracionTraspaso = 10 * time.Minute

var ladosFoto = map[string]bool{"frente": true, "reverso": true, "selfie": true}
var formatosFoto = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}

// RutasCelular: públicas (sin sesión), protegidas por el código del QR y con límite de intentos.
func (m *Modulo) RutasCelular(r chi.Router) {
	r.Method("GET", "/verificacion-celular/{token}", httpx.Handler(m.celularEstado))
	r.Method("POST", "/verificacion-celular/{token}/archivo", httpx.Handler(m.celularSubida))
	r.Method("POST", "/verificacion-celular/{token}/foto", httpx.Handler(m.celularFoto))
}

// crearTraspaso: POST /vendedor/verificacion/celular. Cierra los QR anteriores y crea uno nuevo.
func (m *Modulo) crearTraspaso(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	tid, err := tiendas.ID(ctx, m.app)
	if err != nil {
		return err
	}
	if e := m.estadoVerificacion(r, tid, "identidad"); e == "pendiente" || e == "aprobada" {
		return httpx.Conflicto("verificacion_existe", "Tu verificación ya fue enviada.")
	}
	token := seguridad.TokenAleatorio()
	expira := time.Now().Add(duracionTraspaso)
	err = m.app.EnTransaccion(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE traspasos_celular SET usado=true WHERE tienda_id=$1 AND NOT usado`, tid); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO traspasos_celular (tienda_id, token_hash, expira_en) VALUES ($1,$2,$3)`, tid, seguridad.HashSHA256(token), expira)
		return err
	})
	if err != nil {
		return err
	}
	u, _ := httpx.UsuarioDe(ctx)
	m.app.Auditar(ctx, m.app.DB, u.ID, "qr_verificacion_celular", "tienda", tid, nil)
	httpx.OK(w, map[string]any{"token": token, "expira_en": expira})
	return nil
}

// fotosTraspaso: GET /vendedor/verificacion/celular. Las fotos que ya llegaron desde el celular (para mostrarlas en la computadora).
func (m *Modulo) fotosTraspaso(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	tid, err := tiendas.ID(ctx, m.app)
	if err != nil {
		return err
	}
	var raw []byte
	var expira time.Time
	err = m.app.DB.QueryRowContext(ctx, `SELECT fotos, expira_en FROM traspasos_celular WHERE tienda_id=$1 AND NOT usado ORDER BY creado_en DESC LIMIT 1`, tid).Scan(&raw, &expira)
	if core.SinFilas(err) {
		httpx.OK(w, map[string]any{"activo": false, "fotos": map[string]any{}})
		return nil
	}
	if err != nil {
		return err
	}
	keys := map[string]string{}
	json.Unmarshal(raw, &keys)
	fotos := map[string]map[string]string{}
	for lado, k := range keys {
		if url, err := m.app.Archivos.URLLectura(ctx, k); err == nil {
			fotos[lado] = map[string]string{"key": k, "url": url}
		}
	}
	httpx.OK(w, map[string]any{"activo": time.Now().Before(expira), "expira_en": expira, "fotos": fotos})
	return nil
}

// traspasoValido: la tienda dueña del código, si el código existe, no se usó y no caducó.
func (m *Modulo) traspasoValido(ctx context.Context, token string) (id, tid, tienda string, err error) {
	err = m.app.DB.QueryRowContext(ctx, `SELECT x.id, x.tienda_id, t.nombre FROM traspasos_celular x JOIN tiendas t ON t.id=x.tienda_id
		WHERE x.token_hash=$1 AND NOT x.usado AND x.expira_en > now()`, seguridad.HashSHA256(token)).Scan(&id, &tid, &tienda)
	if core.SinFilas(err) {
		return "", "", "", httpx.NuevoError(http.StatusGone, "qr_vencido", "Este código ya no sirve: caducó o ya se usó. Genera uno nuevo en tu computadora.")
	}
	return id, tid, tienda, err
}

func (m *Modulo) celularEstado(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id, _, tienda, err := m.traspasoValido(ctx, chi.URLParam(r, "token"))
	if err != nil {
		return err
	}
	var raw []byte
	m.app.DB.QueryRowContext(ctx, `SELECT fotos FROM traspasos_celular WHERE id=$1`, id).Scan(&raw)
	keys := map[string]string{}
	json.Unmarshal(raw, &keys)
	listas := []string{}
	for lado := range keys {
		listas = append(listas, lado)
	}
	// Solo el nombre de la tienda y qué fotos ya se subieron: nada de datos personales.
	httpx.OK(w, map[string]any{"tienda": tienda, "listas": listas})
	return nil
}

// celularSubida: URL firmada para subir una foto al bucket privado, en la ruta de la tienda dueña del código.
func (m *Modulo) celularSubida(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	_, tid, _, err := m.traspasoValido(ctx, chi.URLParam(r, "token"))
	if err != nil {
		return err
	}
	var in struct {
		Tipo        string `json:"tipo"`
		ContentType string `json:"content_type"`
		Tamano      int64  `json:"tamano"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	if !ladosFoto[in.Tipo] {
		return httpx.Invalido("Foto no válida.")
	}
	ext, ok := formatosFoto[in.ContentType]
	if !ok {
		return httpx.Invalido("Sube una imagen JPG, PNG o WEBP.")
	}
	if in.Tamano <= 0 || in.Tamano > 5<<20 {
		return httpx.Invalido("La foto debe pesar menos de 5 MB.")
	}
	key := fmt.Sprintf("dni/%s/%s.%s", tid, uuid.NewString(), ext)
	url, err := m.app.Archivos.URLSubida(ctx, false, key, in.ContentType, in.Tamano)
	if err != nil {
		return err
	}
	httpx.OK(w, map[string]string{"key": key, "url_subida": url})
	return nil
}

// celularFoto: el celular avisa que ya subió la foto; queda lista para que la computadora la muestre.
func (m *Modulo) celularFoto(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id, tid, _, err := m.traspasoValido(ctx, chi.URLParam(r, "token"))
	if err != nil {
		return err
	}
	var in struct {
		Tipo string `json:"tipo"`
		Key  string `json:"key"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	pref := "dni/" + tid + "/"
	if !ladosFoto[in.Tipo] || len(in.Key) <= len(pref) || in.Key[:len(pref)] != pref {
		return httpx.Invalido("Foto no válida.")
	}
	if _, err := m.app.DB.ExecContext(ctx, `UPDATE traspasos_celular SET fotos = fotos || jsonb_build_object($2::text, $3::text) WHERE id=$1`, id, in.Tipo, in.Key); err != nil {
		return err
	}
	m.app.Auditar(ctx, m.app.DB, "", "foto_verificacion_celular", "tienda", tid, map[string]string{"foto": in.Tipo})
	return m.celularEstado(w, r)
}
