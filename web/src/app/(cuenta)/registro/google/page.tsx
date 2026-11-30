"use client";

import { Suspense, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { ShoppingBag, Store } from "lucide-react";
import { Aviso, Boton, Campo, Entrada, cn } from "@/components/ui";
import type { Usuario } from "@/lib/tipos";

// Primera vez con Google: solo elegir comprar o vender y dejar el celular (sin código SMS).
function Formulario() {
  const router = useRouter();
  const nombre = useSearchParams().get("nombre") ?? "";
  const [rol, setRol] = useState<"comprador" | "vendedor" | "">("");
  const [celular, setCelular] = useState("");
  const [error, setError] = useState("");
  const [cargando, setCargando] = useState(false);

  async function crear(e: React.FormEvent) {
    e.preventDefault();
    if (!rol) return setError("Elige si vienes a comprar o a vender.");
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
      router.replace(d.usuario.rol === "vendedor" ? "/vendedor/crear-tienda" : "/mi-cuenta");
    } catch (err) {
      setError((err as Error).message);
      setCargando(false);
    }
  }

  const opcion = (valor: "comprador" | "vendedor", icono: React.ReactNode, titulo: string, texto: string) => (
    <button
      type="button"
      onClick={() => setRol(valor)}
      aria-pressed={rol === valor}
      className={cn("flex items-center gap-3 rounded-2xl bg-white p-4 text-left ring-1 transition", rol === valor ? "ring-2 ring-pino" : "ring-linea hover:ring-pino/50")}
    >
      <span className={cn("grid size-11 shrink-0 place-items-center rounded-xl", rol === valor ? "bg-pino text-white" : "bg-pino-claro text-pino")}>{icono}</span>
      <span>
        <b className="block text-tinta">{titulo}</b>
        <span className="text-sm text-gris">{texto}</span>
      </span>
    </button>
  );

  return (
    <form onSubmit={crear} className="space-y-4">
      <div>
        <h1 className="text-[28px] font-extrabold leading-tight text-pino">{nombre ? `¡Hola, ${nombre.split(" ")[0]}!` : "¡Hola!"}</h1>
        <p className="mt-1 text-gris">Un último paso para crear tu cuenta.</p>
      </div>
      {error && <Aviso tono="error">{error}</Aviso>}
      <div className="grid gap-3">
        {opcion("comprador", <ShoppingBag className="size-5" />, "Vengo a comprar", "Sigue tus pedidos y guarda tus tiendas favoritas.")}
        {opcion("vendedor", <Store className="size-5" />, "Vengo a vender", "Crea tu tienda y recibe pedidos con seguimiento.")}
      </div>
      <Campo etiqueta="Tu celular" ayuda={rol === "vendedor" ? "Tus clientes y las agencias te contactan a este número." : "Para avisarte de tus pedidos."}>
        <Entrada value={celular} onChange={(e) => setCelular(e.target.value)} placeholder="987 654 321" inputMode="tel" autoComplete="tel" required />
      </Campo>
      <Boton bloque tamano="lg" cargando={cargando}>Crear mi cuenta</Boton>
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
