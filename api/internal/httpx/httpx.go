package httpx

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
)

// Error es un error que se muestra al usuario con un código HTTP.
type Error struct {
	Estado  int    `json:"-"`
	Codigo  string `json:"codigo"`
	Mensaje string `json:"mensaje"`
}

func (e *Error) Error() string { return e.Mensaje }

func NuevoError(estado int, codigo, mensaje string) *Error {
	return &Error{Estado: estado, Codigo: codigo, Mensaje: mensaje}
}

var (
	ErrNoAutorizado = NuevoError(http.StatusUnauthorized, "no_autorizado", "Inicia sesión para continuar.")
	ErrProhibido    = NuevoError(http.StatusForbidden, "prohibido", "No tienes permiso para hacer esto.")
	ErrNoEncontrado = NuevoError(http.StatusNotFound, "no_encontrado", "No encontramos lo que buscas.")
)

func Invalido(mensaje string) *Error {
	return NuevoError(http.StatusBadRequest, "datos_invalidos", mensaje)
}

func Conflicto(codigo, mensaje string) *Error {
	return NuevoError(http.StatusConflict, codigo, mensaje)
}

func JSON(w http.ResponseWriter, estado int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if v != nil {
		json.NewEncoder(w).Encode(v)
	}
}

func OK(w http.ResponseWriter, v any) { JSON(w, http.StatusOK, v) }

func Fallo(w http.ResponseWriter, r *http.Request, err error) {
	var e *Error
	if errors.As(err, &e) {
		JSON(w, e.Estado, e)
		return
	}
	slog.Error("error interno", "ruta", r.URL.Path, "err", err)
	JSON(w, http.StatusInternalServerError, NuevoError(500, "error_interno", "Algo salió mal. Inténtalo de nuevo."))
}

// Leer decodifica el cuerpo JSON con un límite de 1 MB.
func Leer(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return Invalido("Los datos enviados no tienen el formato correcto.")
	}
	return nil
}

// Handler permite escribir handlers que devuelven error.
type Handler func(w http.ResponseWriter, r *http.Request) error

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h(w, r); err != nil {
		Fallo(w, r, err)
	}
}

func QueryInt(r *http.Request, k string, def int) int {
	if n, err := strconv.Atoi(r.URL.Query().Get(k)); err == nil {
		return n
	}
	return def
}

// ClaveProxy = PROXY_CLAVE: secreto que comparte la web con la API para enviar la IP del visitante. Lo fija main.
var ClaveProxy string

// IP devuelve la IP real del cliente.
// X-Forwarded-For lo puede escribir cualquiera, así que solo se cree cuando la petición llega desde
// nuestra propia red (la web de Next.js o Caddy, en la misma máquina o red interna de Docker). Aun así
// se toma el ÚLTIMO valor: es el que agregó nuestro proxy; los anteriores pudo inventarlos el cliente.
// Si alguien llama a la API directo desde internet, se usa la IP de la conexión y se ignora el encabezado.
func IP(r *http.Request) string {
	// En plataformas donde la web llega a la API por internet (Render), la web manda la IP del visitante en
	// X-VendiGo-Cliente junto con una clave compartida (PROXY_CLAVE). Sin la clave correcta, ese encabezado se ignora.
	if ClaveProxy != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-VendiGo-Proxy")), []byte(ClaveProxy)) == 1 {
		if v := strings.TrimSpace(r.Header.Get("X-VendiGo-Cliente")); net.ParseIP(v) != nil {
			return v
		}
	}
	remota := r.RemoteAddr
	if h, _, err := net.SplitHostPort(remota); err == nil {
		remota = h
	}
	if ip := net.ParseIP(remota); ip != nil && (ip.IsLoopback() || ip.IsPrivate()) {
		partes := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		for i := len(partes) - 1; i >= 0; i-- {
			if v := strings.TrimSpace(partes[i]); net.ParseIP(v) != nil {
				return v
			}
		}
	}
	return remota
}
