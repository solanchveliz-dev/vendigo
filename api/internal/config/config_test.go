package config

import "testing"

// Fuera de local la API no arranca con los secretos de ejemplo del repositorio ni sin ellos.
func TestSecretosObligatoriosFueraDeLocal(t *testing.T) {
	bueno := "Zx9" + "abcdefghijklmnopqrstuvwxyz0123456789"
	casos := []struct {
		c  Config
		ok bool
	}{
		{Config{Entorno: "dev"}, true},
		{Config{Entorno: "produccion"}, false},
		{Config{Entorno: "produccion", JWTSecreto: "cambia-este-secreto-en-produccion", LlaveCifrado: "otra"}, false},
		{Config{Entorno: "produccion", JWTSecreto: "corto", LlaveCifrado: "otra"}, false},
		{Config{Entorno: "produccion", JWTSecreto: bueno, LlaveCifrado: "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="}, false},
		{Config{Entorno: "produccion", JWTSecreto: bueno, LlaveCifrado: "otra-llave-real"}, true},
	}
	for i, x := range casos {
		if err := x.c.Validar(); (err == nil) != x.ok {
			t.Fatalf("caso %d: se esperaba ok=%v, salió %v", i, x.ok, err)
		}
	}
	t.Setenv("APP_ENV", "")
	if Carga().EsDev() {
		t.Fatal("sin APP_ENV debe asumirse producción, no local")
	}
}

// La IA real con Gemini necesita su clave, y un modelo de AWS que quedó en el .env no se usa con Gemini.
func TestGeminiNecesitaClaveYModeloPropio(t *testing.T) {
	if (Config{Entorno: "dev", IAProveedor: "gemini"}).Validar() == nil {
		t.Fatal("gemini sin GEMINI_API_KEY debe impedir el arranque")
	}
	if (Config{Entorno: "dev", IAProveedor: "gemini", GeminiClave: "k"}).Validar() != nil {
		t.Fatal("gemini con clave debe arrancar")
	}
	if m := modeloIA("gemini", "amazon.nova-lite-v1:0"); m != "gemini-3.1-flash-lite" {
		t.Fatalf("modelo inesperado %q", m)
	}
	if m := modeloIA("gemini", "gemini-3.5-flash-lite"); m != "gemini-3.5-flash-lite" {
		t.Fatalf("debe respetar el modelo elegido, salió %q", m)
	}
}
