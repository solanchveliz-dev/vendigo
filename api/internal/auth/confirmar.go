package auth

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/lib/pq"

	"github.com/solanchveliz-dev/vendigo/api/internal/cuentas"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/seguridad"
)

// ---------- verificación en dos pasos desde Configuración (vendedoras) ----------

func (m *Modulo) estadoMFA(w http.ResponseWriter, r *http.Request) error {
	u, _ := httpx.UsuarioDe(r.Context())
	var activo bool
	var respaldo []string
	var metodo, celular, correo string
	if err := m.app.DB.QueryRowContext(r.Context(), `SELECT totp_activo, totp_respaldo, mfa_metodo, celular, COALESCE(email,'') FROM usuarios WHERE id=$1`, u.ID).
		Scan(&activo, pq.Array(&respaldo), &metodo, &celular, &correo); err != nil {
		return err
	}
	ocultoCorreo := ""
	if correo != "" {
		ocultoCorreo = cuentas.OcultarCorreo(correo)
	}
	httpx.OK(w, map[string]any{"activo": activo, "metodo": metodo, "respaldo_restantes": len(respaldo), "obligatoria": u.Rol == "admin",
		"celular": cuentas.Ocultar(celular), "correo": ocultoCorreo,
		// El SMS solo se ofrece si está activo (es de pago); el correo, si la cuenta tiene uno.
		"sms_disponible": m.app.Cfg.OTPCanal == "sms"})
	return nil
}

func (m *Modulo) iniciarMFA(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	u, _ := httpx.UsuarioDe(ctx)
	var activo bool
	var cuenta string
	m.app.DB.QueryRowContext(ctx, `SELECT totp_activo, COALESCE(NULLIF(email,''), celular) FROM usuarios WHERE id=$1`, u.ID).Scan(&activo, &cuenta)
	if activo {
		return httpx.Conflicto("mfa_activa", "Ya tienes activa la verificación en dos pasos.")
	}
	sec := seguridad.NuevoSecretoTOTP()
	c, err := m.app.Cifrador.Cifrar(sec)
	if err != nil {
		return err
	}
	if _, err := m.app.DB.ExecContext(ctx, `UPDATE usuarios SET totp_pendiente_cifrado=$2 WHERE id=$1`, u.ID, c); err != nil {
		return err
	}
	httpx.OK(w, map[string]string{"secreto": sec, "otpauth_url": seguridad.URLTOTP(emisorTOTP, cuenta, sec)})
	return nil
}

func (m *Modulo) activarMFA(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	u, _ := httpx.UsuarioDe(ctx)
	var in struct {
		Codigo string `json:"codigo"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	var pendiente *string
	m.app.DB.QueryRowContext(ctx, `SELECT totp_pendiente_cifrado FROM usuarios WHERE id=$1`, u.ID).Scan(&pendiente)
	if pendiente == nil {
		return httpx.Invalido("Vuelve a empezar: escanea el código QR otra vez.")
	}
	sec, err := m.app.Cifrador.Descifrar(*pendiente)
	if err != nil {
		return err
	}
	paso, ok := seguridad.VerificarTOTP(sec, strings.TrimSpace(in.Codigo), time.Now())
	if !ok {
		return httpx.Invalido("El código no es correcto. Revisa que la hora de tu celular esté bien y usa el código actual.")
	}
	codigos, huellas := seguridad.NuevosRespaldos()
	if _, err := m.app.DB.ExecContext(ctx, `UPDATE usuarios SET totp_secreto_cifrado=totp_pendiente_cifrado, totp_pendiente_cifrado=NULL,
		totp_activo=true, mfa_metodo='app', totp_ultimo_paso=$2, totp_respaldo=$3 WHERE id=$1`, u.ID, paso, pq.Array(huellas)); err != nil {
		return err
	}
	m.app.Auditar(ctx, m.app.DB, u.ID, "activar_mfa", "usuario", u.ID, nil)
	m.alertar(ctx, m.app.DB, u.ID, "Activaste la verificación en dos pasos", "Desde ahora, al ingresar te pediremos el código de tu app de autenticación.")
	httpx.OK(w, map[string]any{"codigos_respaldo": codigos})
	return nil
}

func (m *Modulo) desactivarMFA(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	u, _ := httpx.UsuarioDe(ctx)
	if u.Rol == "admin" {
		return httpx.NuevoError(http.StatusForbidden, "mfa_obligatoria", "Para administradores la verificación en dos pasos es obligatoria.")
	}
	var in struct {
		Password string `json:"password"`
		Codigo   string `json:"codigo"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	var hash string
	m.app.DB.QueryRowContext(ctx, `SELECT password_hash FROM usuarios WHERE id=$1`, u.ID).Scan(&hash)
	if !seguridad.VerificarPassword(in.Password, hash) {
		return httpx.Invalido("Tu contraseña no es correcta.")
	}
	if err := m.ConfirmarPaso(ctx, u.ID, in.Codigo); err != nil {
		return err
	}
	if _, err := m.app.DB.ExecContext(ctx, `UPDATE usuarios SET totp_activo=false, mfa_metodo='app', totp_secreto_cifrado=NULL, totp_respaldo='{}', totp_ultimo_paso=0 WHERE id=$1`, u.ID); err != nil {
		return err
	}
	m.app.Auditar(ctx, m.app.DB, u.ID, "desactivar_mfa", "usuario", u.ID, nil)
	m.alertar(ctx, m.app.DB, u.ID, "Desactivaste la verificación en dos pasos", "Ya no se pide un código al ingresar a tu cuenta.")
	httpx.OK(w, map[string]string{"mensaje": "Desactivaste la verificación en dos pasos."})
	return nil
}

// ---------- confirmar que es la persona antes de algo delicado ----------

// ConfirmarPaso valida el código antes de una acción delicada: el de la app de autenticación
// (o un código de respaldo) si la tiene activa; si no, el que se le envió por SMS.
func (m *Modulo) ConfirmarPaso(ctx context.Context, usuarioID, codigo string) error {
	codigo = seguridad.NormalizarCodigo(codigo)
	if codigo == "" {
		return httpx.NuevoError(http.StatusForbidden, "confirmacion_requerida", "Por seguridad, confirma que eres tú con un código.")
	}
	var activo bool
	var cifrado *string
	var ultimo int64
	var respaldo []string
	var celular, metodo string
	if err := m.app.DB.QueryRowContext(ctx, `SELECT totp_activo, totp_secreto_cifrado, totp_ultimo_paso, totp_respaldo, celular, mfa_metodo FROM usuarios WHERE id=$1`, usuarioID).
		Scan(&activo, &cifrado, &ultimo, pq.Array(&respaldo), &celular, &metodo); err != nil {
		return err
	}
	// Código de respaldo: sirve con cualquiera de los dos métodos.
	if activo && seguridad.EsRespaldo(codigo) {
		i := slices.Index(respaldo, seguridad.HashSHA256(codigo))
		if i < 0 {
			return httpx.Invalido("Ese código de respaldo no es válido o ya se usó.")
		}
		respaldo = slices.Delete(respaldo, i, i+1)
		if _, err := m.app.DB.ExecContext(ctx, `UPDATE usuarios SET totp_respaldo=$2 WHERE id=$1`, usuarioID, pq.Array(respaldo)); err != nil {
			return err
		}
		m.app.Auditar(ctx, m.app.DB, usuarioID, "usar_codigo_respaldo", "usuario", usuarioID, map[string]int{"quedan": len(respaldo)})
		return nil
	}
	if activo && metodo == "app" && cifrado != nil {
		sec, err := m.app.Cifrador.Descifrar(*cifrado)
		if err != nil {
			return err
		}
		if paso, ok := seguridad.VerificarTOTP(sec, codigo, time.Now()); ok && paso > ultimo {
			_, err := m.app.DB.ExecContext(ctx, `UPDATE usuarios SET totp_ultimo_paso=$2 WHERE id=$1`, usuarioID, paso)
			return err
		}
		return httpx.Invalido("El código no es correcto. Usa el código actual de tu app.")
	}
	// Por SMS (lo pide POST /me/codigo). El intento fallido se guarda aunque la acción no siga.
	return m.app.EnTransaccion(ctx, func(tx *sql.Tx) error {
		err := m.validarOTP(ctx, tx, celular, "confirmar", codigo)
		if e, ok := err.(*httpx.Error); ok && e.Mensaje == "El código no es correcto." {
			tx.Commit()
		}
		return err
	})
}

// codigoConfirmar envía un código para activar el segundo paso por SMS o correo, o para confirmar una acción
// delicada con ese método. POST /me/codigo {metodo?}: sin método, usa el de la cuenta.
func (m *Modulo) codigoConfirmar(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Metodo string `json:"metodo"`
	}
	_ = httpx.Leer(r, &in) // el cuerpo es opcional
	ctx := r.Context()
	u, _ := httpx.UsuarioDe(ctx)
	var celular, correo, metodo string
	var activo bool
	if err := m.app.DB.QueryRowContext(ctx, `SELECT celular, COALESCE(email,''), mfa_metodo, totp_activo FROM usuarios WHERE id=$1`, u.ID).
		Scan(&celular, &correo, &metodo, &activo); err != nil {
		return err
	}
	if in.Metodo == "correo" || in.Metodo == "sms" {
		metodo = in.Metodo
	} else if !activo {
		metodo = "sms"
	}
	canal := m.canalDeMetodo(metodo)
	codigo, destino, err := m.generarOTPPor(ctx, celular, "confirmar", canal, correo)
	if err != nil {
		return err
	}
	visible := "sms"
	if canal == "correo" {
		visible = "correo"
	}
	resp := map[string]any{"mensaje": "Te enviamos un código de 6 dígitos.", "celular": destino, "destino": destino, "canal": visible}
	if m.app.Cfg.MostrarCodigoDev() {
		resp["codigo_dev"] = codigo
	}
	httpx.OK(w, resp)
	return nil
}

// activarSMS activa el segundo paso por SMS con el código que llegó al celular (POST /me/codigo).
func (m *Modulo) activarSMS(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	u, _ := httpx.UsuarioDe(ctx)
	if u.Rol == "admin" {
		return httpx.NuevoError(http.StatusForbidden, "mfa_app", "Los administradores usan siempre la app de autenticación.")
	}
	var in struct {
		Codigo string `json:"codigo"`
		Metodo string `json:"metodo"` // "sms" (por defecto) o "correo"
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	metodo := "sms"
	if in.Metodo == "correo" {
		metodo = "correo"
	}
	var activo bool
	var celular, correo string
	if err := m.app.DB.QueryRowContext(ctx, `SELECT totp_activo, celular, COALESCE(email,'') FROM usuarios WHERE id=$1`, u.ID).Scan(&activo, &celular, &correo); err != nil {
		return err
	}
	if activo {
		return httpx.Conflicto("mfa_activa", "Ya tienes activa la verificación en dos pasos.")
	}
	if metodo == "correo" && correo == "" {
		return httpx.Invalido("Primero agrega un correo a tu cuenta.")
	}
	codigos, huellas := seguridad.NuevosRespaldos()
	err := m.app.EnTransaccion(ctx, func(tx *sql.Tx) error {
		if err := m.validarOTP(ctx, tx, celular, "confirmar", in.Codigo); err != nil {
			if e, ok := err.(*httpx.Error); ok && e.Mensaje == "El código no es correcto." {
				tx.Commit()
			}
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE usuarios SET totp_activo=true, mfa_metodo=$3, totp_secreto_cifrado=NULL, totp_pendiente_cifrado=NULL,
			totp_ultimo_paso=0, totp_respaldo=$2 WHERE id=$1`, u.ID, pq.Array(huellas), metodo); err != nil {
			return err
		}
		m.app.Auditar(ctx, tx, u.ID, "activar_mfa", "usuario", u.ID, map[string]string{"metodo": metodo})
		return nil
	})
	if err != nil {
		return err
	}
	por := map[string]string{"sms": "por SMS", "correo": "a tu correo"}[metodo]
	m.alertar(ctx, m.app.DB, u.ID, "Activaste la verificación en dos pasos", "Desde ahora, al ingresar te enviaremos un código "+por+".")
	httpx.OK(w, map[string]any{"codigos_respaldo": codigos})
	return nil
}

// canalDeMetodo dice por dónde sale el código del segundo paso: "correo" siempre al correo; "sms" por SMS si
// está activo y, si no (SMS apagado por costo), por el canal que sí funciona (correo, o consola en pruebas).
func (m *Modulo) canalDeMetodo(metodo string) string {
	if metodo == "correo" {
		return "correo"
	}
	return m.app.Cfg.OTPCanal
}

// nuevosRespaldos reemplaza los códigos de respaldo (los anteriores dejan de servir).
func (m *Modulo) nuevosRespaldos(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	u, _ := httpx.UsuarioDe(ctx)
	var in struct {
		Password string `json:"password"`
		Codigo   string `json:"codigo"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	var hash string
	var activo bool
	if err := m.app.DB.QueryRowContext(ctx, `SELECT password_hash, totp_activo FROM usuarios WHERE id=$1`, u.ID).Scan(&hash, &activo); err != nil {
		return err
	}
	if !activo {
		return httpx.Invalido("Primero activa la verificación en dos pasos.")
	}
	if !seguridad.VerificarPassword(in.Password, hash) {
		return httpx.Invalido("Tu contraseña no es correcta.")
	}
	if err := m.ConfirmarPaso(ctx, u.ID, in.Codigo); err != nil {
		return err
	}
	codigos, huellas := seguridad.NuevosRespaldos()
	if _, err := m.app.DB.ExecContext(ctx, `UPDATE usuarios SET totp_respaldo=$2 WHERE id=$1`, u.ID, pq.Array(huellas)); err != nil {
		return err
	}
	m.app.Auditar(ctx, m.app.DB, u.ID, "nuevos_codigos_respaldo", "usuario", u.ID, nil)
	m.alertar(ctx, m.app.DB, u.ID, "Generaste nuevos códigos de respaldo", "Los códigos de respaldo anteriores ya no sirven.")
	httpx.OK(w, map[string]any{"codigos_respaldo": codigos})
	return nil
}
