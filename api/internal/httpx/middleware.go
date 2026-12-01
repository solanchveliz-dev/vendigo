package httpx

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/solanchveliz-dev/vendigo/api/internal/seguridad"
)

type ctxKey int

const usuarioKey ctxKey = 1

type Usuario struct {
	ID  string
	Rol string
}

func UsuarioDe(ctx context.Context) (Usuario, bool) {
	u, ok := ctx.Value(usuarioKey).(Usuario)
	return u, ok
}

// ConUsuario se usa en pruebas para simular una sesión.
func ConUsuario(ctx context.Context, u Usuario) context.Context {
	return context.WithValue(ctx, usuarioKey, u)
}

// Autenticar valida el token Bearer y guarda el usuario en el contexto.
func Autenticar(secreto string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			token, ok := strings.CutPrefix(h, "Bearer ")
			if !ok || token == "" {
				Fallo(w, r, ErrNoAutorizado)
				return
			}
			c, err := seguridad.LeerAcceso(secreto, token)
			if err != nil {
				Fallo(w, r, ErrNoAutorizado)
				return
			}
			ctx := context.WithValue(r.Context(), usuarioKey, Usuario{ID: c.Subject, Rol: c.Rol})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UsuarioOpcional lee la sesión en una ruta pública (sin exigirla). Sirve, por ejemplo, para que la dueña de una
// tienda todavía no verificada pueda ver su vista previa, que los compradores no ven.
func UsuarioOpcional(r *http.Request, secreto string) (Usuario, bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		return Usuario{}, false
	}
	c, err := seguridad.LeerAcceso(secreto, token)
	if err != nil {
		return Usuario{}, false
	}
	return Usuario{ID: c.Subject, Rol: c.Rol}, true
}

// Rol permite el paso solo a los roles indicados.
// AlDenegar se llama cuando alguien con sesión intenta entrar a una sección sin permiso
// (queda en "Intentos de acceso denegados" del panel admin).
var AlDenegar func(r *http.Request, u Usuario)

func Rol(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UsuarioDe(r.Context())
			if !ok {
				Fallo(w, r, ErrNoAutorizado)
				return
			}
			for _, rol := range roles {
				if u.Rol == rol {
					next.ServeHTTP(w, r)
					return
				}
			}
			if AlDenegar != nil {
				AlDenegar(r, u)
			}
			Fallo(w, r, ErrProhibido)
		})
	}
}

func CORS(origen string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", origen)
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func Seguridad(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		// La API solo devuelve JSON: no necesita cámara, micrófono, ubicación ni pagos del navegador.
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

type grabador struct {
	http.ResponseWriter
	estado int
}

func (g *grabador) WriteHeader(c int) { g.estado = c; g.ResponseWriter.WriteHeader(c) }

func Registro(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ini := time.Now()
		g := &grabador{ResponseWriter: w, estado: 200}
		next.ServeHTTP(g, r)
		slog.Info("petición", "metodo", r.Method, "ruta", r.URL.Path, "estado", g.estado, "ms", time.Since(ini).Milliseconds())
	})
}

// Limite aplica un límite simple de peticiones por IP (ventana fija).
// En producción se complementa con AWS WAF.
func Limite(maximo int, ventana time.Duration) func(http.Handler) http.Handler {
	var mu sync.Mutex
	conteo := map[string]int{}
	inicio := time.Now()
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			if time.Since(inicio) > ventana {
				conteo = map[string]int{}
				inicio = time.Now()
			}
			k := IP(r) + r.URL.Path
			conteo[k]++
			n := conteo[k]
			mu.Unlock()
			if n > maximo {
				Fallo(w, r, NuevoError(http.StatusTooManyRequests, "demasiados_intentos", "Hiciste demasiados intentos. Espera unos minutos."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SoloActivos corta al instante el acceso de una cuenta suspendida por el administrador,
// aunque su token todavía no haya vencido.
func SoloActivos(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UsuarioDe(r.Context())
			if !ok {
				Fallo(w, r, ErrNoAutorizado)
				return
			}
			var activo bool
			if err := db.QueryRowContext(r.Context(), `SELECT activo FROM usuarios WHERE id=$1`, u.ID).Scan(&activo); err != nil || !activo {
				Fallo(w, r, NuevoError(http.StatusForbidden, "cuenta_suspendida", "Tu cuenta está suspendida. Escríbenos a ayuda@vendigo.pe."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
