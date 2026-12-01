package auth

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/solanchveliz-dev/vendigo/api/internal/core"
	"github.com/solanchveliz-dev/vendigo/api/internal/cuentas"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/seguridad"
)

// ---------- cambiar el correo de la cuenta ----------
//
// El correo es a donde llegan los códigos para recuperar la cuenta, así que cambiarlo es delicado:
//  1. Se pide la contraseña actual (quien solo tiene la sesión abierta en un celular robado no la sabe).
//  2. Se envía un código al correo NUEVO (prueba que ese correo es suyo).
//  3. Al cambiarlo se avisa al correo ANTERIOR con "No fui yo", que lo devuelve y bloquea la cuenta.

const duracionCambioCorreo = 15 * time.Minute

// codigoCambiarCorreo: POST /me/correo/codigo {nuevo, password}.
func (m *Modulo) codigoCambiarCorreo(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Nuevo    string `json:"nuevo"`
		Password string `json:"password"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	nuevo := strings.ToLower(strings.TrimSpace(in.Nuevo))
	if !reEmail.MatchString(nuevo) {
		return httpx.Invalido("Escribe un correo válido.")
	}
	ctx := r.Context()
	u, _ := httpx.UsuarioDe(ctx)
	var hash, celular, actual string
	if err := m.app.DB.QueryRowContext(ctx, `SELECT password_hash, celular, COALESCE(email,'') FROM usuarios WHERE id=$1`, u.ID).
		Scan(&hash, &celular, &actual); err != nil {
		return err
	}
	if nuevo == strings.ToLower(actual) {
		return httpx.Invalido("Ese ya es el correo de tu cuenta.")
	}
	if hash == "" {
		return httpx.Invalido("Primero crea una contraseña en «Formas de entrar»: la usamos para confirmar que eres tú antes de cambiar el correo.")
	}
	if !seguridad.VerificarPassword(in.Password, hash) {
		return httpx.Invalido("Tu contraseña no es correcta.")
	}
	var usado bool
	m.app.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM usuarios WHERE lower(email)=$1 AND id<>$2)`, nuevo, u.ID).Scan(&usado)
	if usado {
		return httpx.Conflicto("email_registrado", "Ese correo ya está en uso en otra cuenta.")
	}
	if _, err := m.app.DB.ExecContext(ctx, `INSERT INTO cambios_correo (usuario_id, correo_nuevo, expira_en) VALUES ($1,$2,$3)
		ON CONFLICT (usuario_id) DO UPDATE SET correo_nuevo=EXCLUDED.correo_nuevo, expira_en=EXCLUDED.expira_en`,
		u.ID, nuevo, time.Now().Add(duracionCambioCorreo)); err != nil {
		return err
	}
	// Siempre al correo nuevo, aunque los demás códigos salgan por SMS.
	codigo, destino, err := m.generarOTPPor(ctx, celular, "cambiar_correo", "correo", nuevo)
	if err != nil {
		return err
	}
	resp := map[string]any{"mensaje": "Te enviamos un código al correo nuevo.", "destino": destino}
	if m.app.Cfg.MostrarCodigoDev() {
		resp["codigo_dev"] = codigo
	}
	httpx.OK(w, resp)
	return nil
}

// cambiarCorreo: POST /me/correo {codigo}. Confirma el código que llegó al correo nuevo.
func (m *Modulo) cambiarCorreo(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Codigo string `json:"codigo"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	u, _ := httpx.UsuarioDe(ctx)
	var celular, anterior, nuevo string
	if err := m.app.DB.QueryRowContext(ctx, `SELECT celular, COALESCE(email,'') FROM usuarios WHERE id=$1`, u.ID).Scan(&celular, &anterior); err != nil {
		return err
	}
	err := m.app.EnTransaccion(ctx, func(tx *sql.Tx) error {
		if err := m.validarOTP(ctx, tx, celular, "cambiar_correo", in.Codigo); err != nil {
			if e, ok := err.(*httpx.Error); ok && e.Mensaje == "El código no es correcto." {
				tx.Commit()
			}
			return err
		}
		err := tx.QueryRowContext(ctx, `DELETE FROM cambios_correo WHERE usuario_id=$1 AND expira_en > now() RETURNING correo_nuevo`, u.ID).Scan(&nuevo)
		if core.SinFilas(err) {
			return httpx.Invalido("Pasó demasiado tiempo. Vuelve a escribir el correo nuevo para recibir otro código.")
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE usuarios SET email=$2, email_verificado=true WHERE id=$1`, u.ID, nuevo); err != nil {
			if strings.Contains(err.Error(), "usuarios_email_key") {
				return httpx.Conflicto("email_registrado", "Ese correo ya está en uso en otra cuenta.")
			}
			return err
		}
		m.app.Auditar(ctx, tx, u.ID, "cambiar_correo", "usuario", u.ID, nil)
		return nil
	})
	if err != nil {
		return err
	}
	cuerpo := "El correo de tu cuenta de VendiGo cambió a " + cuentas.OcultarCorreo(nuevo) + "."
	if anterior != "" {
		// Al correo anterior, con "No fui yo" que lo devuelve: así quien cambió el correo no se queda con la cuenta.
		m.alertar(ctx, m.app.DB, u.ID, "Cambiaron el correo de tu cuenta", cuerpo, opcAlerta{para: anterior, restaurarCorreo: anterior})
	} else {
		avisoSeguridad(ctx, m.app.DB, u.ID, "Agregaste un correo a tu cuenta", cuerpo)
	}
	return m.yo(w, r)
}
