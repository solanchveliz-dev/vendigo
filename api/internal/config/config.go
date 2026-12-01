package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Entorno     string
	Puerto      string
	DatabaseURL string
	WebURL      string

	JWTSecreto     string
	AccesoDuracion time.Duration
	RefreshDias    int

	// Llave de 32 bytes en base64 para cifrar el DNI. En el servidor vive solo en el .env de la instancia.
	LlaveCifrado string

	S3Region   string
	SMSRegion  string // región de Amazon SNS (puede ser distinta a la de S3)
	S3Endpoint string // vacío en AWS; http://localhost:9000 con MinIO
	// S3EndpointPublico: dirección del almacenamiento que ve el NAVEGADOR (para las URLs firmadas de subida y
	// lectura). En el servidor la API habla con MinIO por la red interna (S3_ENDPOINT=http://storage:9000) y el
	// navegador por https://archivos.<dominio>. Vacío = la misma que S3_ENDPOINT (local).
	S3EndpointPublico string
	// ProxyClave (PROXY_CLAVE): secreto compartido con la web para que la API crea la IP del visitante que ella envía.
	ProxyClave string
	// TareasEnAPI (TAREAS_EN_API=1): la API hace también las tareas del worker (para plataformas sin worker gratis).
	TareasEnAPI    bool
	S3AccessKey    string
	S3SecretKey    string
	BucketPublico  string
	BucketPrivado  string
	MediaPublicURL string // bucket público de S3 o MinIO

	// OTPCanal: por dónde llega el código de 6 dígitos.
	// log (pruebas: se ve en la consola y la web lo completa), correo (al correo de la persona) o sms (al celular).
	OTPCanal string
	// Correo saliente (SMTP). Con Gmail: smtp.gmail.com, puerto 587 y una contraseña de aplicación.
	SMTPHost    string
	SMTPPuerto  string
	SMTPUsuario string
	SMTPClave   string
	CorreoDesde string
	// Con OTP_CANAL=sms: por dónde salen. twilio (TWILIO_*) o sns (Amazon SNS).
	SMSProveedor   string
	TwilioSID      string
	TwilioToken    string
	TwilioDesde    string // número de Twilio en formato +1...
	TwilioServicio string // o un Messaging Service SID (MG...)
	TwilioURL      string

	IAProveedor string // simulado (sin costo), gemini (plan gratuito de Google) o bedrock (AWS)
	GeminiClave string // GEMINI_API_KEY: se saca gratis en aistudio.google.com
	GeminiURL   string
	IAModelo    string
	IARegion    string

	// Mercado Pago (opcional por tienda): cada tienda vincula SU cuenta con OAuth y cobra directo; VendiGo no
	// recibe el dinero (comisión del marketplace en cero). Vacío = la opción no aparece.
	GoogleClientID     string // ingreso con Google (vacío = el botón no aparece)
	GoogleClientSecret string
	MPClientID         string
	MPClientSecret     string
	MPWebhookSecret    string // clave secreta de Webhooks de la aplicación (valida la firma x-signature)
	MPAPIURL           string
	MPAuthURL          string
	MPPrueba           bool // usa el checkout de prueba (sandbox_init_point)
	// MPVendiGoToken: Access Token de la cuenta de Mercado Pago DE VENDIGO. Solo cobra lo que las tiendas le
	// pagan a VendiGo (planes, ventas extra, impulsos y créditos de IA); nunca las ventas de las tiendas.
	// En pruebas es el de "Credenciales de prueba". Vacío = el pago con Mercado Pago no aparece.
	MPVendiGoToken string

	// DemoComprador habilita en el servidor el panel que simula acciones del comprador (pedidos de prueba,
	// preguntas). Solo para la demostración de la tesis: los pedidos quedan marcados como prueba y nunca envían SMS.
	DemoComprador bool
}

// MercadoPagoListo: la integración está configurada (sin credenciales, la opción no se muestra).
func (c Config) GoogleListo() bool { return c.GoogleClientID != "" && c.GoogleClientSecret != "" }

func (c Config) MercadoPagoListo() bool { return c.MPClientID != "" && c.MPClientSecret != "" }

// CobroMPListo: VendiGo puede cobrar sus planes y créditos con su propia cuenta de Mercado Pago.
func (c Config) CobroMPListo() bool { return c.MPVendiGoToken != "" }

func (c Config) EsDev() bool { return c.Entorno == "dev" }

// MostrarCodigoDev: en pruebas locales sin SMS la API devuelve el código OTP para completarlo solo.
// Solo con OTP_CANAL=log la web recibe el código (pruebas). Con correo o sms llega únicamente a la persona, aunque el entorno sea dev.
func (c Config) MostrarCodigoDev() bool { return c.EsDev() && c.OTPCanal == "log" }

// ConSimulador: las rutas /dev que simulan al comprador existen en local o si se activan a propósito en el servidor.
func (c Config) ConSimulador() bool { return c.EsDev() || c.DemoComprador }

// Valores de ejemplo que están publicados en el repositorio: nunca deben usarse fuera de local.
var secretosDeEjemplo = map[string]bool{
	"":                                  true,
	"cambia-este-secreto":               true,
	"cambia-este-secreto-en-produccion": true,
	"MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=": true,
}

// Validar impide arrancar fuera de local con secretos vacíos o de ejemplo: con ellos cualquiera
// podría fabricar sesiones (JWT) o descifrar datos guardados (DNI, llaves de pago).
func (c Config) Validar() error {
	// Pedir la IA real sin clave es un error en cualquier entorno: mejor avisar al arrancar que fallar en la demo.
	if c.IAProveedor == "gemini" && c.GeminiClave == "" {
		return fmt.Errorf("IA_PROVEEDOR=gemini necesita GEMINI_API_KEY (se saca gratis en aistudio.google.com)")
	}
	if c.OTPCanal == "correo" && !c.EsDev() && c.Entorno != "test" && (c.SMTPUsuario == "" || c.SMTPClave == "") {
		return fmt.Errorf("OTP_CANAL=correo necesita SMTP_USUARIO y SMTP_CLAVE (con Gmail, una contraseña de aplicación)")
	}
	if c.OTPCanal == "sms" && c.SMSProveedor == "twilio" && (c.TwilioSID == "" || c.TwilioToken == "" || (c.TwilioDesde == "" && c.TwilioServicio == "")) {
		return fmt.Errorf("SMS_PROVEEDOR=twilio necesita TWILIO_SID, TWILIO_TOKEN y TWILIO_DESDE (o TWILIO_SERVICIO)")
	}
	if c.EsDev() || c.Entorno == "test" {
		return nil
	}
	if secretosDeEjemplo[c.JWTSecreto] || len(c.JWTSecreto) < 32 {
		return fmt.Errorf("JWT_SECRET falta, es el de ejemplo o tiene menos de 32 caracteres (APP_ENV=%s). Genera uno con: openssl rand -base64 48", c.Entorno)
	}
	// En producción, si Mercado Pago está activo, los avisos (webhooks) deben poder validarse con su firma.
	if c.MercadoPagoListo() && c.MPWebhookSecret == "" {
		return fmt.Errorf("MP_WEBHOOK_SECRET falta: sin ella no se puede comprobar que los avisos vienen de Mercado Pago (Tus integraciones → Webhooks → Clave secreta)")
	}
	if secretosDeEjemplo[c.LlaveCifrado] {
		return fmt.Errorf("ENCRYPTION_KEY falta o es la de ejemplo (APP_ENV=%s). Genera una con: openssl rand -base64 32", c.Entorno)
	}
	return nil
}

// Carga lee las variables de entorno. Si existe un archivo .env lo usa como base.
func Carga() Config {
	cargarArchivo(".env")
	return Config{
		// Por defecto es producción: lo inseguro (códigos en pantalla, simulador) solo se activa
		// escribiendo APP_ENV=dev a propósito en el .env local.
		Entorno:            env("APP_ENV", "produccion"),
		Puerto:             env("PORT", "8080"),
		DatabaseURL:        env("DATABASE_URL", "postgres://vendigo:vendigo@localhost:5432/vendigo?sslmode=disable"),
		WebURL:             env("WEB_URL", "http://localhost:3000"),
		JWTSecreto:         env("JWT_SECRET", "cambia-este-secreto-en-produccion"),
		AccesoDuracion:     time.Duration(envInt("JWT_ACCESS_MIN", 15)) * time.Minute,
		RefreshDias:        envInt("JWT_REFRESH_DIAS", 30),
		LlaveCifrado:       env("ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="),
		S3Region:           env("S3_REGION", "us-east-1"),
		SMSRegion:          env("SMS_REGION", env("AWS_REGION", "us-east-1")),
		S3Endpoint:         env("S3_ENDPOINT", ""),
		S3EndpointPublico:  env("S3_ENDPOINT_PUBLICO", ""),
		ProxyClave:         env("PROXY_CLAVE", ""),
		TareasEnAPI:        env("TAREAS_EN_API", "") == "1",
		S3AccessKey:        env("S3_ACCESS_KEY", ""),
		S3SecretKey:        env("S3_SECRET_KEY", ""),
		BucketPublico:      env("S3_BUCKET_PUBLICO", "vendigo-publico"),
		BucketPrivado:      env("S3_BUCKET_PRIVADO", "vendigo-privado"),
		MediaPublicURL:     strings.TrimRight(env("MEDIA_PUBLIC_URL", "http://localhost:9000/vendigo-publico"), "/"),
		OTPCanal:           env("OTP_CANAL", "log"),
		SMTPHost:           env("SMTP_HOST", "smtp.gmail.com"),
		SMTPPuerto:         env("SMTP_PUERTO", "587"),
		SMTPUsuario:        env("SMTP_USUARIO", ""),
		SMTPClave:          env("SMTP_CLAVE", ""),
		CorreoDesde:        env("CORREO_DESDE", ""),
		SMSProveedor:       env("SMS_PROVEEDOR", "sns"),
		TwilioSID:          env("TWILIO_SID", ""),
		TwilioToken:        env("TWILIO_TOKEN", ""),
		TwilioDesde:        env("TWILIO_DESDE", ""),
		TwilioServicio:     env("TWILIO_SERVICIO", ""),
		TwilioURL:          env("TWILIO_URL", ""),
		IAProveedor:        env("IA_PROVEEDOR", "simulado"),
		IAModelo:           modeloIA(env("IA_PROVEEDOR", "simulado"), env("IA_MODELO", "")),
		GeminiClave:        env("GEMINI_API_KEY", ""),
		GeminiURL:          env("GEMINI_URL", ""),
		IARegion:           env("IA_REGION", "us-east-1"),
		DemoComprador:      env("DEMO_COMPRADOR", "0") == "1",
		GoogleClientID:     env("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: env("GOOGLE_CLIENT_SECRET", ""),
		MPClientID:         env("MP_CLIENT_ID", ""),
		MPClientSecret:     env("MP_CLIENT_SECRET", ""),
		MPWebhookSecret:    env("MP_WEBHOOK_SECRET", ""),
		MPAPIURL:           strings.TrimRight(env("MP_API_URL", "https://api.mercadopago.com"), "/"),
		MPAuthURL:          env("MP_AUTH_URL", "https://auth.mercadopago.com/authorization"),
		MPPrueba:           env("MP_PRUEBA", "1") == "1",
		MPVendiGoToken:     env("MP_VENDIGO_ACCESS_TOKEN", ""),
	}
}

// El modelo de IA. Si IA_MODELO está vacío o es de otro proveedor (por ejemplo, quedó el de AWS
// en un .env antiguo), se usa el modelo por defecto del proveedor elegido.
func modeloIA(proveedor, modelo string) string {
	if proveedor == "gemini" {
		if modelo == "" || !strings.HasPrefix(modelo, "gemini") {
			return "gemini-3.1-flash-lite" // gratis en el plan gratuito y lee imágenes
		}
		return modelo
	}
	if modelo == "" {
		return "amazon.nova-lite-v1:0"
	}
	return modelo
}

func env(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if n, err := strconv.Atoi(env(k, "")); err == nil {
		return n
	}
	return def
}

func cargarArchivo(ruta string) {
	f, err := os.Open(ruta)
	if err != nil {
		return
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		l := strings.TrimSpace(s.Text())
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if _, existe := os.LookupEnv(k); !existe {
			os.Setenv(k, strings.Trim(strings.TrimSpace(v), `"`))
		}
	}
}
