package httpx

import (
	"net/http/httptest"
	"testing"
)

// La IP del cliente se usa para limitar intentos y registrar accesos: no se debe poder falsificar.
func TestIPNoSeFalsifica(t *testing.T) {
	casos := []struct {
		nombre, remota, xff, quiero string
	}{
		{"directo desde internet: se ignora el encabezado inventado", "200.10.20.30:5000", "1.2.3.4", "200.10.20.30"},
		{"desde nuestra web (red interna): se usa la IP que agregó el proxy", "172.18.0.5:4000", "190.40.50.60", "190.40.50.60"},
		{"el cliente intenta colar una IP: vale la última", "127.0.0.1:4000", "1.2.3.4, 190.40.50.60", "190.40.50.60"},
		{"sin encabezado: la de la conexión", "127.0.0.1:4000", "", "127.0.0.1"},
		{"encabezado basura: la de la conexión", "10.0.0.2:4000", "hola", "10.0.0.2"},
	}
	for _, c := range casos {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remota
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		if got := IP(r); got != c.quiero {
			t.Errorf("%s: IP = %q, quiero %q", c.nombre, got, c.quiero)
		}
	}
}

// Con PROXY_CLAVE, solo la web (que conoce la clave) puede indicar la IP del visitante.
func TestIPConClaveDeProxy(t *testing.T) {
	ClaveProxy = "clave-de-prueba"
	defer func() { ClaveProxy = "" }()
	pedir := func(clave, cliente string) string {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "35.1.2.3:4000"
		r.Header.Set("X-VendiGo-Cliente", cliente)
		if clave != "" {
			r.Header.Set("X-VendiGo-Proxy", clave)
		}
		return IP(r)
	}
	if got := pedir("clave-de-prueba", "190.40.50.60"); got != "190.40.50.60" {
		t.Errorf("con la clave correcta: IP = %q", got)
	}
	if got := pedir("otra", "1.2.3.4"); got != "35.1.2.3" {
		t.Errorf("con clave falsa no debía creerse: IP = %q", got)
	}
	if got := pedir("", "1.2.3.4"); got != "35.1.2.3" {
		t.Errorf("sin clave no debía creerse: IP = %q", got)
	}
}
