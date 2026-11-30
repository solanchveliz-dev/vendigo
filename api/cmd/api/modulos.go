package main

import (
	"net/http"

	"context"
	"log/slog"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/solanchveliz-dev/vendigo/api/internal/admin"
	"github.com/solanchveliz-dev/vendigo/api/internal/auth"
	"github.com/solanchveliz-dev/vendigo/api/internal/billetera"
	"github.com/solanchveliz-dev/vendigo/api/internal/comprador"
	"github.com/solanchveliz-dev/vendigo/api/internal/compras"
	"github.com/solanchveliz-dev/vendigo/api/internal/core"
	"github.com/solanchveliz-dev/vendigo/api/internal/demo"
	"github.com/solanchveliz-dev/vendigo/api/internal/httpx"
	"github.com/solanchveliz-dev/vendigo/api/internal/ia"
	"github.com/solanchveliz-dev/vendigo/api/internal/libro"
	"github.com/solanchveliz-dev/vendigo/api/internal/live"
	"github.com/solanchveliz-dev/vendigo/api/internal/mercadopago"
	"github.com/solanchveliz-dev/vendigo/api/internal/pedidos"
	"github.com/solanchveliz-dev/vendigo/api/internal/planes"
	"github.com/solanchveliz-dev/vendigo/api/internal/productos"
	"github.com/solanchveliz-dev/vendigo/api/internal/tiendas"
)

// registrarModulos monta las rutas de cada módulo del monolito.
func registrarModulos(app *core.App, api chi.Router) {
	mAuth := auth.Nuevo(app)
	mTiendas := tiendas.Nuevo(app)
	mProductos := productos.Nuevo(app)
	mPedidos := pedidos.Nuevo(app)
	mBilletera := billetera.Nuevo(app)
	mPlanes := planes.Nuevo(app)
	mLive := live.Nuevo(app)
	mMP := mercadopago.Nuevo(app)

	var proveedor ia.Proveedor = ia.Simulado{}
	switch app.Cfg.IAProveedor {
	case "gemini":
		g, err := ia.NuevoGemini(app.Cfg.GeminiClave, app.Cfg.IAModelo, app.Cfg.GeminiURL)
		if err != nil {
			slog.Error("ia", "err", err)
		} else {
			proveedor = g
			slog.Info("ia: usando Gemini", "modelo", app.Cfg.IAModelo)
		}
	case "bedrock":
		b, err := ia.NuevoBedrock(context.Background(), app.Cfg.IARegion, app.Cfg.IAModelo)
		if err != nil {
			slog.Error("ia", "err", err)
		} else {
			proveedor = b
		}
	}
	mIA := ia.Nuevo(app, proveedor)

	mAuth.TiendaDe = mTiendas.DeUsuario
	mPedidos.ValidarCupo = mPlanes.ValidarCupo
	httpx.AlDenegar = func(r *http.Request, u httpx.Usuario) {
		app.DB.ExecContext(r.Context(), `INSERT INTO accesos_denegados (usuario_id, rol, ruta, ip) VALUES ($1,$2,$3,$4)`,
			u.ID, u.Rol, r.URL.Path, httpx.IP(r))
	}

	// Públicas
	api.Route("/auth", mAuth.RutasPublicas)
	api.Group(func(r chi.Router) {
		r.Use(httpx.Limite(300, time.Minute))
		mTiendas.RutasPublicas(r)
		mProductos.RutasPublicas(r)
		mPlanes.RutasPublicas(r)
		mLive.RutasPublicas(r)
		mMP.RutasPublicas(r)
	})
	// Libro de Reclamaciones y compras sin cuenta: públicos y con un límite más estricto para evitar abuso.
	mLibro := libro.Nuevo(app)
	mCompras := compras.Nuevo(app)
	mCompras.EnviarCodigo, mCompras.ValidarOTP = mAuth.GenerarOTP, mAuth.ValidarOTP
	api.Group(func(r chi.Router) {
		r.Use(httpx.Limite(30, time.Minute))
		mLibro.RutasPublicas(r)
		mCompras.Rutas(r)
		mBilletera.RutasCelular(r) // fotos de la verificación desde el celular (con el código del QR)
	})

	// Con sesión
	api.Group(func(r chi.Router) {
		r.Use(httpx.Autenticar(app.Cfg.JWTSecreto))
		r.Use(httpx.SoloActivos(app.DB))
		mAuth.RutasPrivadas(r)
		mTiendas.RutasCuenta(r)

		r.Route("/vendedor", func(v chi.Router) {
			v.Use(httpx.Rol("vendedor"))
			mTiendas.RutasVendedor(v)
			mProductos.RutasVendedor(v)
			mPedidos.RutasVendedor(v)
			mBilletera.RutasVendedor(v)
			mPlanes.RutasVendedor(v)
			mIA.RutasVendedor(v)
			mLive.RutasVendedor(v)
			mMP.RutasVendedor(v)
		})

		// Cuenta del comprador (opcional): sus compras en un solo lugar. Una vendedora también puede comprar.
		r.Route("/comprador", func(c chi.Router) {
			c.Use(httpx.Rol("comprador", "vendedor"))
			comprador.Nuevo(app).Rutas(c)
		})

		// Panel del administrador: solo cuentas con rol admin (no se pueden crear desde el registro).
		r.Route("/admin", func(a chi.Router) {
			a.Use(httpx.Rol("admin"))
			mAdmin := admin.Nuevo(app)
			mAdmin.EnviarCodigo = mAuth.GenerarOTP
			mAdmin.Rutas(a)
			mLibro.RutasAdmin(a)
		})

		if app.Cfg.ConSimulador() {
			r.Route("/dev", func(d chi.Router) {
				d.Use(httpx.Rol("vendedor"))
				demo.Nuevo(app).Rutas(d)
			})
		}
	})
}
