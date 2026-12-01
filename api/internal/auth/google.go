package auth

// Ingreso con Google (OpenID Connect, flujo "authorization code" con PKCE).
//
//   1. La web pide /auth/google/inicio: la API arma el enlace a Google con un state (un solo uso, 10 min),
//      un nonce y el reto PKCE. Del state se guarda solo el hash; la web lo guarda en una cookie httpOnly
//      para comprobar a la vuelta que es el mismo navegador.
//   2. Google vuelve a la web con un code; la web lo envía a /auth/google junto con el state.
//   3. La API cambia el code por la identidad en Google (servidor a servidor, con el client secret y el
//      verificador PKCE) y valida: emisor Google, audiencia = nuestra app, sin vencer, nonce correcto y
//      correo verificado. Como la identidad llega directo de Google por TLS, OpenID Connect permite no
//      revisar su firma (OIDC Core 3.1.3.7).
//
// Reglas de seguridad:
//   · una cuenta de Google se une a una cuenta existente SOLO desde la sesión de esa cuenta ("Vincular Google").
//     Nunca por coincidir el correo: VendiGo no verifica correos y alguien podría quedarse con una cuenta ajena;
//   · los administradores no entran con Google (siguen con su correo de la empresa y su app de códigos);
//   · si la vendedora activó el segundo paso, se le pide también con Google.

import (
	"context"
	"database/sql"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/solanchveliz-dev/vendigo/api/internal/core"
	"github.com/solanchveliz-dev/vendigo/api/internal/cuentas"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/seguridad"
)

// Direcciones de Google (se cambian en las pruebas por un servidor falso).
var (
	URLGoogleAutorizar = "https://accounts.google.com/o/oauth2/v2/auth"
	URLGoogleToken     = "https://oauth2.googleapis.com/token"
)

var clienteGoogle = &http.Client{Timeout: 10 * time.Second}

// RedireccionGoogle: a dónde vuelve Google (debe estar registrada igual en Google Cloud Console).
func (m *Modulo) redireccionGoogle() string {
	return strings.TrimRight(m.app.Cfg.WebURL, "/") + "/api/sesion/google/vuelta"
}

type identidadGoogle struct {
	Sub      string `json:"sub"`
	Email    string `json:"email"`
	Nombre   string `json:"name"`
	Nonce    string `json:"nonce"`
	Aud      string `json:"aud"`
	Iss      string `json:"iss"`
	Exp      int64  `json:"exp"`
	Validado any    `json:"email_verified"` // Google lo envía como booleano (a veces como texto)
}

// googleEstado: GET /auth/google/estado. Si el botón "Continuar con Google" debe mostrarse.
func (m *Modulo) googleEstado(w http.ResponseWriter, r *http.Request) error {
	httpx.OK(w, map[string]bool{"activo": m.app.Cfg.GoogleListo()})
	return nil
}

// googleInicio: POST /auth/google/inicio (entrar o registrarse).
func (m *Modulo) googleInicio(w http.ResponseWriter, r *http.Request) error {
	return m.armarIdaGoogle(w, r, nil)
}

// googleVincularInicio: POST /me/google/inicio (con sesión): unir Google a la cuenta actual.
func (m *Modulo) googleVincularInicio(w http.ResponseWriter, r *http.Request) error {
	u, _ := httpx.UsuarioDe(r.Context())
	if u.Rol == "admin" {
		return httpx.NuevoError(http.StatusForbidden, "admin_sin_google", "Las cuentas de administrador no usan Google.")
	}
	return m.armarIdaGoogle(w, r, &u.ID)
}

func (m *Modulo) armarIdaGoogle(w http.ResponseWriter, r *http.Request, usuarioID *string) error {
	if !m.app.Cfg.GoogleListo() {
		return httpx.NuevoError(http.StatusNotFound, "google_apagado", "El ingreso con Google no está disponible.")
	}
	state, nonce, verificador := seguridad.TokenAleatorio(), seguridad.TokenAleatorio(), seguridad.TokenAleatorio()
	if _, err := m.app.DB.ExecContext(r.Context(), `INSERT INTO oauth_estados (state_hash, nonce, verificador, usuario_id, expira_en)
		VALUES ($1,$2,$3,$4, now() + interval '10 minutes')`, seguridad.HashSHA256(state), nonce, verificador, usuarioID); err != nil {
		return err
	}
	reto := sha256.Sum256([]byte(verificador))
	q := url.Values{
		"client_id":             {m.app.Cfg.GoogleClientID},
		"redirect_uri":          {m.redireccionGoogle()},
		"response_type":         {"code"},
		"scope":                 {"openid email profile"},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(reto[:])},
		"code_challenge_method": {"S256"},
		"prompt":                {"select_account"},
	}
	httpx.OK(w, map[string]string{"url": URLGoogleAutorizar + "?" + q.Encode(), "state": state})
	return nil
}

// googleVuelta: POST /auth/google {code, state}. Responde una sesión, el segundo paso,
// {pendiente:true} si es una persona nueva que debe elegir comprar o vender, o {vinculado:true}.
func (m *Modulo) googleVuelta(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Code  string `json:"code"`
		State string `json:"state"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var nonce, verificador string
	var vincular *string
	// El state se gasta al usarlo (también si algo falla después).
	err := m.app.DB.QueryRowContext(ctx, `UPDATE oauth_estados SET usado=true
		WHERE state_hash=$1 AND NOT usado AND expira_en > now() RETURNING nonce, verificador, usuario_id`,
		seguridad.HashSHA256(in.State)).Scan(&nonce, &verificador, &vincular)
	if core.SinFilas(err) || in.Code == "" {
		return httpx.Invalido("El ingreso con Google venció o no es válido. Vuelve a intentarlo.")
	}
	if err != nil {
		return err
	}
	id, err := m.identidadGoogle(ctx, in.Code, verificador, nonce)
	if err != nil {
		return err
	}

	// Vincular Google a la cuenta con sesión.
	if vincular != nil {
		var otro string
		if m.app.DB.QueryRowContext(ctx, `SELECT id FROM usuarios WHERE google_sub=$1`, id.Sub).Scan(&otro) == nil && otro != *vincular {
			return httpx.Conflicto("google_en_uso", "Esa cuenta de Google ya está unida a otra cuenta de VendiGo.")
		}
		if _, err := m.app.DB.ExecContext(ctx, `UPDATE usuarios SET google_sub=$2 WHERE id=$1`, *vincular, id.Sub); err != nil {
			return err
		}
		m.app.Auditar(ctx, m.app.DB, *vincular, "vincular_google", "usuario", *vincular, nil)
		m.alertar(ctx, m.app.DB, *vincular, "Vinculaste Google a tu cuenta", "Desde ahora también puedes entrar a VendiGo con la cuenta de Google "+cuentas.OcultarCorreo(id.Email)+".")
		httpx.OK(w, map[string]bool{"vinculado": true})
		return nil
	}

	var uid, rol string
	var activo, totp, protegida bool
	err = m.app.DB.QueryRowContext(ctx, `SELECT id, rol, activo, totp_activo, bloqueada_por_seguridad FROM usuarios WHERE google_sub=$1`, id.Sub).Scan(&uid, &rol, &activo, &totp, &protegida)
	if core.SinFilas(err) {
		// Persona nueva. Si el correo ya es de una cuenta, no se une sola (ver reglas arriba).
		var existe bool
		m.app.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM usuarios WHERE lower(email)=lower($1))`, id.Email).Scan(&existe)
		if existe {
			return httpx.Conflicto("correo_con_cuenta", "Ya tienes una cuenta con ese correo. Ingresa con tu celular y contraseña, y en tu perfil toca “Vincular Google”.")
		}
		token := seguridad.TokenAleatorio()
		if _, err := m.app.DB.ExecContext(ctx, `INSERT INTO registros_google (token_hash, google_sub, email, nombre, expira_en)
			VALUES ($1,$2,$3,$4, now() + interval '30 minutes')`, seguridad.HashSHA256(token), id.Sub, strings.ToLower(id.Email), recortarNombre(id.Nombre)); err != nil {
			return err
		}
		httpx.OK(w, map[string]any{"pendiente": true, "registro": token, "nombre": recortarNombre(id.Nombre), "email": id.Email})
		return nil
	}
	if err != nil {
		return err
	}
	if protegida {
		m.registrarAcceso(r, uid, false, "cuenta bloqueada con «No fui yo» (google)")
		return errCuentaProtegida()
	}
	if !activo {
		m.registrarAcceso(r, uid, false, "cuenta suspendida (google)")
		return httpx.NuevoError(http.StatusForbidden, "cuenta_suspendida", "Tu cuenta está suspendida. Escríbenos a ayuda@vendigo.pe.")
	}
	if rol == "admin" {
		return httpx.NuevoError(http.StatusForbidden, "admin_con_correo", "Las cuentas de administrador ingresan con su correo de la empresa.")
	}
	if totp {
		return m.desafioMFA(w, r, uid)
	}
	m.avisarEquipoNuevo(r, uid)
	m.registrarAcceso(r, uid, true, "google")
	return m.responderSesion(w, r, uid)
}

// googleCompletar: POST /auth/google/completar {registro, rol, celular}. Crea la cuenta de quien entró
// con Google por primera vez. Solo pide elegir comprar o vender y el celular (sin código SMS: se
// confirma recién cuando haga falta, por ejemplo en su primera compra).
func (m *Modulo) googleCompletar(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Registro string `json:"registro"`
		Rol      string `json:"rol"`
		Celular  string `json:"celular"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	if in.Rol != "comprador" && in.Rol != "vendedor" {
		return httpx.Invalido("Elige si vienes a comprar o a vender.")
	}
	in.Celular = limpiarCelular(in.Celular)
	if !reCelular.MatchString(in.Celular) {
		return httpx.Invalido("El celular debe tener 9 dígitos y empezar con 9.")
	}
	ctx := r.Context()
	var uid string
	err := m.app.EnTransaccion(ctx, func(tx *sql.Tx) error {
		var sub, email, nombre string
		err := tx.QueryRowContext(ctx, `UPDATE registros_google SET usado=true WHERE token_hash=$1 AND NOT usado AND expira_en > now()
			RETURNING google_sub, email, nombre`, seguridad.HashSHA256(in.Registro)).Scan(&sub, &email, &nombre)
		if core.SinFilas(err) {
			return httpx.Invalido("Tu registro con Google venció. Vuelve a tocar “Continuar con Google”.")
		}
		if err != nil {
			return err
		}
		var usado bool
		tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM usuarios WHERE celular=$1)`, in.Celular).Scan(&usado)
		if usado {
			return httpx.Conflicto("celular_registrado", "Ese celular ya tiene una cuenta. Ingresa con él y vincula Google desde tu perfil.")
		}
		var correo any
		if email != "" {
			var tomado bool
			tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM usuarios WHERE lower(email)=$1)`, email).Scan(&tomado)
			if !tomado {
				correo = email
			}
		}
		// Sin contraseña (password_hash vacío nunca coincide): puede crear una de respaldo en su perfil.
		// Google ya comprobó el correo (email_verified): la cuenta queda confirmada.
		return tx.QueryRowContext(ctx, `INSERT INTO usuarios (nombre, celular, email, password_hash, rol, google_sub, email_verificado)
			VALUES ($1,$2,$3,'',$4,$5, $3::text IS NOT NULL) RETURNING id`, nombre, in.Celular, correo, in.Rol, sub).Scan(&uid)
	})
	if err != nil {
		return err
	}
	m.app.Auditar(ctx, m.app.DB, uid, "registro_google", "usuario", uid, map[string]string{"rol": in.Rol})
	m.registrarAcceso(r, uid, true, "google (registro)")
	return m.responderSesion(w, r, uid)
}

// identidadGoogle cambia el code por la identidad de la persona y la valida.
func (m *Modulo) identidadGoogle(ctx context.Context, code, verificador, nonce string) (identidadGoogle, error) {
	var id identidadGoogle
	form := url.Values{
		"code":          {code},
		"client_id":     {m.app.Cfg.GoogleClientID},
		"client_secret": {m.app.Cfg.GoogleClientSecret},
		"redirect_uri":  {m.redireccionGoogle()},
		"grant_type":    {"authorization_code"},
		"code_verifier": {verificador},
	}
	req, err := http.NewRequestWithContext(ctx, "POST", URLGoogleToken, strings.NewReader(form.Encode()))
	if err != nil {
		return id, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := clienteGoogle.Do(req)
	if err != nil {
		return id, httpx.NuevoError(http.StatusBadGateway, "google_no_responde", "Google no respondió. Vuelve a intentarlo.")
	}
	defer res.Body.Close()
	var t struct {
		IDToken string `json:"id_token"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&t) != nil || t.IDToken == "" {
		return id, httpx.Invalido("Google no confirmó tu ingreso. Vuelve a intentarlo.")
	}
	partes := strings.Split(t.IDToken, ".")
	if len(partes) != 3 {
		return id, httpx.Invalido("Respuesta de Google no válida.")
	}
	crudo, err := base64.RawURLEncoding.DecodeString(partes[1])
	if err != nil || json.Unmarshal(crudo, &id) != nil {
		return id, httpx.Invalido("Respuesta de Google no válida.")
	}
	verificado := id.Validado == true || id.Validado == "true"
	switch {
	case id.Iss != "https://accounts.google.com" && id.Iss != "accounts.google.com",
		id.Aud != m.app.Cfg.GoogleClientID,
		time.Now().Unix() >= id.Exp,
		id.Nonce == "" || id.Nonce != nonce,
		id.Sub == "":
		return id, httpx.Invalido("No pudimos confirmar tu cuenta de Google. Vuelve a intentarlo.")
	case !verificado || id.Email == "":
		return id, httpx.Invalido("Tu cuenta de Google no tiene un correo verificado.")
	}
	return id, nil
}

func recortarNombre(n string) string {
	n = strings.TrimSpace(n)
	if r := []rune(n); len(r) > 80 {
		n = string(r[:80])
	}
	if len([]rune(n)) < 3 {
		return "Cliente VendiGo"
	}
	return n
}

// metodosAcceso: GET /me/acceso. Qué formas de entrar tiene la cuenta (para el respaldo en el perfil).
func (m *Modulo) metodosAcceso(w http.ResponseWriter, r *http.Request) error {
	u, _ := httpx.UsuarioDe(r.Context())
	var google, clave bool
	if err := m.app.DB.QueryRowContext(r.Context(), `SELECT google_sub IS NOT NULL, password_hash <> '' FROM usuarios WHERE id=$1`, u.ID).Scan(&google, &clave); err != nil {
		return err
	}
	httpx.OK(w, map[string]bool{"google": google, "password": clave, "google_disponible": m.app.Cfg.GoogleListo()})
	return nil
}

// claveRespaldo: POST /me/password-respaldo {password}. Quien entró solo con Google crea una contraseña
// para poder entrar con su celular o correo si un día no tiene acceso a Google. Solo si aún no tiene una.
func (m *Modulo) claveRespaldo(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Password string `json:"password"`
	}
	if err := httpx.Leer(r, &in); err != nil {
		return err
	}
	if msg := seguridad.ValidarPassword(in.Password); msg != "" {
		return httpx.Invalido(msg)
	}
	hash, err := seguridad.HashPassword(in.Password)
	if err != nil {
		return err
	}
	u, _ := httpx.UsuarioDe(r.Context())
	res, err := m.app.DB.ExecContext(r.Context(), `UPDATE usuarios SET password_hash=$2, password_cambiado_en=now() WHERE id=$1 AND password_hash=''`, u.ID, hash)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return httpx.Conflicto("ya_tiene_password", "Tu cuenta ya tiene contraseña. Para cambiarla usa “Cambiar contraseña”.")
	}
	m.app.Auditar(r.Context(), m.app.DB, u.ID, "crear_password_respaldo", "usuario", u.ID, nil)
	m.alertar(r.Context(), m.app.DB, u.ID, "Creaste una contraseña de respaldo", "Ahora también se puede entrar a tu cuenta con tu celular o correo y esa contraseña.")
	httpx.OK(w, map[string]string{"mensaje": "Contraseña de respaldo creada. Ahora también puedes entrar con tu celular o correo."})
	return nil
}
