package auth

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/solanchveliz-dev/vendigo/api/internal/core"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/seguridad"
)

// ---------- avisos de seguridad por correo + "No fui yo" ----------
//
// Si alguien entra a una cuenta ajena, ve los avisos que quedan dentro de la app; la dueña no.
// Por eso cada acción delicada también se avisa al CORREO, un canal que quien robó la sesión no controla,
// con un enlace "No fui yo" de un solo uso que cierra todas las sesiones y bloquea la cuenta.

const duracionEnlaceNoFuiYo = 7 * 24 * time.Hour

// opcAlerta cambia a quién llega el aviso: al cambiar el correo se avisa al correo ANTERIOR y, si toca
// "No fui yo", se le devuelve ese correo.
type opcAlerta struct {
	para            string
	restaurarCorreo string
}

// alertar deja el aviso en la app y además lo envía al correo de la cuenta con el enlace "No fui yo".
// El envío del correo no frena la acción: si falla, queda en el registro de la API.
func (m *Modulo) alertar(ctx context.Context, q core.Ejecutor, usuarioID, titulo, cuerpo string, opc ...opcAlerta) {
	avisoSeguridad(ctx, q, usuarioID, titulo, cuerpo)
	var o opcAlerta
	if len(opc) > 0 {
		o = opc[0]
	}
	para := o.para
	if para == "" {
		m.app.DB.QueryRowContext(ctx, `SELECT COALESCE(email,'') FROM usuarios WHERE id=$1`, usuarioID).Scan(&para)
	}
	if para == "" {
		return // cuenta sin correo: solo queda el aviso en la app
	}
	token := seguridad.TokenAleatorio()
	var restaurar any
	if o.restaurarCorreo != "" {
		restaurar = o.restaurarCorreo
	}
	if _, err := m.app.DB.ExecContext(ctx, `INSERT INTO enlaces_no_fui_yo (token_hash, usuario_id, restaurar_email, expira_en) VALUES ($1,$2,$3,$4)`,
		seguridad.HashSHA256(token), usuarioID, restaurar, time.Now().Add(duracionEnlaceNoFuiYo)); err != nil {
		slog.Error("aviso de seguridad", "err", err)
		return
	}
	// El token va después de "#": el navegador no lo envía al servidor ni queda en registros.
	enlace := strings.TrimRight(m.app.Cfg.WebURL, "/") + "/no-fui-yo#" + token
	lima, _ := time.LoadLocation("America/Lima")
	cuando := time.Now()
	if lima != nil {
		cuando = cuando.In(lima)
	}
	texto := "Hola:\n\n" + cuerpo + "\n\nFecha: " + cuando.Format("02/01/2006 15:04") + " (hora de Perú)\n\n" +
		"¿No fuiste tú? Toca este enlace y cerraremos todas las sesiones y bloquearemos tu cuenta hasta que crees una contraseña nueva:\n" +
		enlace + "\n\nSi fuiste tú, no tienes que hacer nada.\n\nVendiGo"
	var envia core.Correo = core.CorreoConsola{}
	if m.app.Correo != nil {
		envia = m.app.Correo
	}
	go func() {
		c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := envia.Enviar(c, para, "VendiGo: "+titulo, texto); err != nil {
			slog.Error("correo de seguridad", "err", err)
		}
	}()
}

// noFuiYo: POST /auth/no-fui-yo {token}. Lo abre el enlace del correo. Cierra todas las sesiones, bloquea la
// cuenta hasta que cree una contraseña nueva y, si el aviso era por un cambio de correo, devuelve el anterior.
func (m *Modulo) noFuiYo(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Token string `json:"token"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var uid string
	err := m.app.EnTransaccion(ctx, func(tx *sql.Tx) error {
		var restaurar sql.NullString
		err := tx.QueryRowContext(ctx, `UPDATE enlaces_no_fui_yo SET usado=true
			WHERE token_hash=$1 AND NOT usado AND expira_en > now() RETURNING usuario_id, restaurar_email`,
			seguridad.HashSHA256(strings.TrimSpace(in.Token))).Scan(&uid, &restaurar)
		if core.SinFilas(err) {
			return httpx.Invalido("Este enlace ya se usó o venció. Si crees que alguien entró a tu cuenta, usa «¿Olvidaste tu contraseña?».")
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE usuarios SET bloqueada_por_seguridad=true WHERE id=$1`, uid); err != nil {
			return err
		}
		if restaurar.Valid && restaurar.String != "" {
			// Si el correo anterior ya lo tomó otra cuenta, no se puede devolver; el bloqueo igual protege.
			if _, err := tx.ExecContext(ctx, `UPDATE usuarios SET email=$2, email_verificado=true WHERE id=$1
				AND NOT EXISTS (SELECT 1 FROM usuarios WHERE lower(email)=lower($2) AND id<>$1)`, uid, restaurar.String); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE refresh_tokens SET revocado=true WHERE usuario_id=$1 AND NOT revocado`, uid); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM cambios_correo WHERE usuario_id=$1`, uid); err != nil {
			return err
		}
		avisoSeguridad(ctx, tx, uid, "Bloqueaste tu cuenta por seguridad", "Cerramos todas las sesiones. Para volver a entrar, usa «¿Olvidaste tu contraseña?» y crea una contraseña nueva.")
		m.app.Auditar(ctx, tx, uid, "no_fui_yo", "usuario", uid, nil)
		return nil
	})
	if err != nil {
		return err
	}
	httpx.OK(w, map[string]string{"mensaje": "Listo. Cerramos todas las sesiones y bloqueamos tu cuenta. Para volver a entrar, usa «¿Olvidaste tu contraseña?» y crea una contraseña nueva."})
	return nil
}

// errCuentaProtegida es lo que ve quien intenta entrar a una cuenta bloqueada con "No fui yo".
func errCuentaProtegida() error {
	return httpx.NuevoError(http.StatusLocked, "cuenta_protegida",
		"Bloqueaste tu cuenta por seguridad. Para volver a entrar, usa «¿Olvidaste tu contraseña?» y crea una contraseña nueva.")
}
