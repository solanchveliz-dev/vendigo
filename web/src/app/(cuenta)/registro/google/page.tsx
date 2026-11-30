"use client";

import Link from "next/link";
import { Suspense, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { ShoppingBag, Store } from "lucide-react";
import { Aviso, Boton, Campo, Entrada, cn } from "@/components/ui";
import { QueVendes } from "@/components/que-vendes";
import type { Usuario } from "@/lib/tipos";

type Rol = "comprador" | "vendedor";

// Primera vez con Google. Si ya eligió comprar o vender en el registro, no se vuelve a preguntar:
// solo falta el celular (y, si vende, qué vende). Si entró desde "Ingresar", aquí elige.
function Formulario() {
  const router = useRouter();
  const params = useSearchParams();
  const nombre = params.get("nombre") ?? "";
  const rolInicial = params.get("rol");
  const yaEligio = rolInicial === "comprador" || rolInicial === "vendedor";
  const [rol, setRol] = useState<Rol | "">(yaEligio ? rolInicial : "");
  const [cambiando, setCambiando] = useState(!yaEligio);
  const [celular, setCelular] = useState("");
  const [rubro, setRubro] = useState("");
  const [acepto, setAcepto] = useState(false);
  const [error, setError] = useState("");
  const [cargando, setCargando] = useState(false);
  const vende = rol === "vendedor";

  async function crear(e: React.FormEvent) {
    e.preventDefault();
    if (!rol) return setError("Elige si vienes a comprar o a vender.");
    if (!acepto) return setError("Acepta los términos y la política de privacidad para continuar.");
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
      router.replace(d.usuario.rol === "vendedor" ? `/vendedor/crear-tienda${rubro ? `?rubro=${rubro}` : ""}` : "/mi-cuenta");
    } catch (err) {
      setError((err as Error).message);
      setCargando(false);
    }
  }

  const opcion = (valor: Rol, icono: React.ReactNode, titulo: string, texto: string) => (
    <button
      type="button"
      onClick={() => {
        setRol(valor);
        setCambiando(false);
      }}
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
      {yaEligio ? (
        <div>
          <h1 className="text-[28px] font-extrabold leading-tight text-pino">{nombre ? `¡Hola, ${nombre.split(" ")[0]}!` : "¡Hola!"}</h1>
          <p className="mt-1 text-gris">Un último paso para crear tu cuenta.</p>
        </div>
      ) : (
        // Llegó desde "Ingresar" con un Google que no tiene cuenta: se dice claro que va a crear una nueva.
        <div>
          <h1 className="text-[28px] font-extrabold leading-tight text-pino">No encontramos una cuenta con este Google</h1>
          <p className="mt-1 text-gris">
            {nombre ? `${nombre.split(" ")[0]}, ¿quieres` : "¿Quieres"} crear una? Es un solo paso.
          </p>
        </div>
      )}
      {error && <Aviso tono="error">{error}</Aviso>}

      {cambiando || !rol ? (
        <div className="grid gap-3">
          {opcion("comprador", <ShoppingBag className="size-5" />, "Vengo a comprar", "Sigue tus pedidos y guarda tus tiendas favoritas.")}
          {opcion("vendedor", <Store className="size-5" />, "Vengo a vender", "Crea tu tienda y recibe pedidos con seguimiento.")}
        </div>
      ) : (
        <div className="flex items-center justify-between gap-3 rounded-2xl bg-white px-4 py-3 ring-1 ring-linea">
          <span className="flex items-center gap-3 text-sm">
            <span className="grid size-9 place-items-center rounded-xl bg-pino text-white">{vende ? <Store className="size-[18px]" /> : <ShoppingBag className="size-[18px]" />}</span>
            <b className="text-tinta">{vende ? "Vas a vender" : "Vas a comprar"}</b>
          </span>
          <button type="button" onClick={() => setCambiando(true)} className="text-sm font-bold text-pino hover:underline">
            Cambiar
          </button>
        </div>
      )}

      <Campo etiqueta="Tu celular" ayuda={vende ? "Tus clientes y las agencias te contactan a este número." : "Para avisarte de tus pedidos."}>
        <Entrada value={celular} onChange={(e) => setCelular(e.target.value)} placeholder="987 654 321" inputMode="tel" autoComplete="tel" required />
      </Campo>

      {vende && <QueVendes rubro={rubro} onCambiar={setRubro} />}

      <label className="flex items-center gap-3 pt-1 text-sm text-tinta">
        <input type="checkbox" checked={acepto} onChange={(e) => setAcepto(e.target.checked)} className="size-[18px] accent-pino" />
        <span>
          Acepto los{" "}
          <Link href="/terminos" target="_blank" className="font-bold text-pino hover:underline">
            términos
          </Link>{" "}
          y la{" "}
          <Link href="/privacidad" target="_blank" className="font-bold text-pino hover:underline">
            política de privacidad
          </Link>
        </span>
      </label>
      <Boton bloque tamano="lg" variante="acento" cargando={cargando}>
        {vende ? "Crear cuenta y configurar mi tienda" : "Crear mi cuenta"}
      </Boton>
      {!yaEligio && (
        <p className="text-center text-sm text-gris">
          ¿Ya tienes cuenta con tu celular?{" "}
          <Link href="/ingresar" className="font-bold text-pino hover:underline">
            Ingresa aquí
          </Link>{" "}
          y vincula Google desde tu perfil.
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
