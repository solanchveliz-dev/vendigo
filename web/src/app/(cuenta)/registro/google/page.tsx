"use client";

import Link from "next/link";
import { Suspense, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { ArrowLeft, ShoppingBag, Store } from "lucide-react";
import { Aviso, Boton, Campo, Entrada, cn } from "@/components/ui";
import { QueVendes } from "@/components/que-vendes";
import { AvisoTerminos } from "@/components/aviso-terminos";
import type { Usuario } from "@/lib/tipos";

type Rol = "comprador" | "vendedor";

// Primera vez con Google, en 2 pasos cortos (una tarea por pantalla):
//   1. ¿Comprar o vender?  (se salta si ya lo eligió en /registro)
//   2. Celular (Google no lo da y VendiGo lo necesita) y, si vende, qué vende.
function Formulario() {
  const router = useRouter();
  const params = useSearchParams();
  const nombre = params.get("nombre") ?? "";
  const primerNombre = nombre.split(" ")[0];
  const rolInicial = params.get("rol");
  const yaEligio = rolInicial === "comprador" || rolInicial === "vendedor";
  const [rol, setRol] = useState<Rol | "">(yaEligio ? rolInicial : "");
  const [celular, setCelular] = useState("");
  const [rubro, setRubro] = useState("");
  const [error, setError] = useState("");
  const [cargando, setCargando] = useState(false);
  const vende = rol === "vendedor";

  async function crear(e: React.FormEvent) {
    e.preventDefault();
    if (!rol) return;
    setError("");
    setCargando(true);
    try {
      const r = await fetch("/api/sesion/google/completar", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ rol, celular: celular.replace(/\s/g, "").replace(/^\+51/, "") }),
      });
      const d = (await r.json().catch(() => ({}))) as { usuario?: Usuario; mensaje?: string };
      if (!r.ok || !d.usuario) throw new Error(d.mensaje ?? "No pudimos crear tu cuenta.");
      // Igual que el registro con correo: lo que vende deja listo el rubro de su tienda.
      // Si venía comprando, vuelve al checkout; si no, a su cuenta.
      const volver = params.get("siguiente");
      const seguro = volver?.startsWith("/") && !volver.startsWith("//") ? volver : "/mi-cuenta";
      router.replace(d.usuario.rol === "vendedor" ? `/vendedor/crear-tienda${rubro ? `?rubro=${rubro}` : ""}` : seguro);
    } catch (err) {
      setError((err as Error).message);
      setCargando(false);
    }
  }

  const pasoDe = (n: number) => !yaEligio && <p className="text-xs font-bold text-gris">Paso {n} de 2</p>;

  // ---------- Paso 1: elegir ----------
  if (!rol) {
    const opcion = (valor: Rol, icono: React.ReactNode, titulo: string, texto: string) => (
      <button
        type="button"
        onClick={() => setRol(valor)}
        className="flex items-center gap-3 rounded-2xl bg-white p-4 text-left ring-1 ring-linea transition hover:ring-2 hover:ring-pino/60"
      >
        <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-pino-claro text-pino">{icono}</span>
        <span>
          <b className="block text-tinta">{titulo}</b>
          <span className="text-sm text-gris">{texto}</span>
        </span>
      </button>
    );
    return (
      <div className="space-y-5">
        <div className="space-y-1">
          {pasoDe(1)}
          {yaEligio ? (
            // Vino desde /registro y tocó "Cambiar".
            <h1 className="text-[28px] font-extrabold leading-tight text-pino">¿Vienes a comprar o a vender?</h1>
          ) : (
            <>
              <h1 className="text-[28px] font-extrabold leading-tight text-pino">No encontramos una cuenta con este Google</h1>
              <p className="text-gris">{primerNombre ? `${primerNombre}, ¿quieres` : "¿Quieres"} crear una? Es rápido.</p>
            </>
          )}
        </div>
        <div className="grid gap-3">
          {opcion("comprador", <ShoppingBag className="size-5" />, "Vengo a comprar", "Sigue tus pedidos y guarda tus tiendas favoritas.")}
          {opcion("vendedor", <Store className="size-5" />, "Vengo a vender", "Crea tu tienda y recibe pedidos con seguimiento.")}
        </div>
        <p className="text-center text-sm text-gris">
          ¿Ya tienes cuenta con tu celular?{" "}
          <Link href="/ingresar" className="font-bold text-pino hover:underline">
            Ingresa aquí
          </Link>{" "}
          y vincula Google desde tu perfil.
        </p>
      </div>
    );
  }

  // ---------- Paso 2: completar ----------
  return (
    <form onSubmit={crear} className="space-y-5">
      <div className="space-y-1">
        <div className="flex items-center justify-between">
          {pasoDe(2)}
          <button type="button" onClick={() => setRol("")} className="ml-auto flex items-center gap-1 text-sm font-bold text-pino hover:underline">
            <ArrowLeft className="size-4" /> {yaEligio ? "Cambiar" : "Volver"}
          </button>
        </div>
        <h1 className="text-[28px] font-extrabold leading-tight text-pino">
          {yaEligio && primerNombre ? `¡Hola, ${primerNombre}! ` : ""}
          {vende ? "Vas a vender" : "Vas a comprar"}
        </h1>
        <p className="text-gris">Solo falta tu celular{vende ? " y qué vendes" : ""}.</p>
      </div>
      {error && <Aviso tono="error">{error}</Aviso>}

      <Campo
        etiqueta="Tu celular"
        ayuda={vende ? "Por aquí te avisamos de tus pedidos y te escriben tus clientes." : "Por aquí te avisamos cómo va tu pedido."}
      >
        <Entrada value={celular} onChange={(e) => setCelular(e.target.value)} placeholder="987 654 321" inputMode="tel" autoComplete="tel" required autoFocus />
      </Campo>

      {vende && <QueVendes rubro={rubro} onCambiar={setRubro} />}

      <div className="space-y-2.5">
        <Boton bloque tamano="lg" variante="acento" cargando={cargando}>
          Crear mi cuenta
        </Boton>
        <AvisoTerminos />
      </div>
      {vende && (
        <p className={cn("rounded-2xl bg-pino-claro px-4 py-3 text-sm text-pino")}>
          Después crearás tu tienda: nombre y logo. Te toma 1 minuto.
        </p>
      )}
    </form>
  );
}

export default function RegistroGoogle() {
  return (
    <Suspense>
      <Formulario />
    </Suspense>
  );
}
