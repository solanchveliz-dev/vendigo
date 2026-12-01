"use client";

import Link from "next/link";
import { Suspense, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { Aviso, Boton, Campo, Entrada, EntradaClave, cn } from "@/components/ui";
import { BotonGoogle, SeparadorO } from "@/components/boton-google";
import { api, ErrorApi } from "@/lib/api";
import { MedidorClave, claveValida } from "@/components/medidor-clave";
import { QueVendes } from "@/components/que-vendes";
import { AvisoTerminos } from "@/components/aviso-terminos";

function Formulario() {
  const router = useRouter();
  const params = useSearchParams();
  const [rol, setRol] = useState<"vendedor" | "comprador">(params.get("tipo") === "comprar" ? "comprador" : "vendedor");
  // Desde el seguimiento de un pedido llegan el nombre y el celular con los que compró.
  const [f, setF] = useState({ nombre: params.get("nombre") ?? "", email: "", celular: params.get("celular") ?? "", password: "" });
  const [rubro, setRubro] = useState("");
  const [error, setError] = useState("");
  const [cargando, setCargando] = useState(false);
  const cambiar = (k: keyof typeof f) => (e: React.ChangeEvent<HTMLInputElement>) => setF({ ...f, [k]: e.target.value });
  const vende = rol === "vendedor";

  async function enviar(e: React.FormEvent) {
    e.preventDefault();
    if (!claveValida(f.password)) return setError("Tu contraseña debe tener 8 caracteres o más, una mayúscula, una minúscula y un número.");
    setError("");
    setCargando(true);
    try {
      const r = await api.post<{ celular: string; codigo_dev?: string; canal?: string; destino?: string }>("/auth/registro", { ...f, celular: f.celular.replace(/\s/g, ""), rol });
      const q = new URLSearchParams({ celular: r.celular });
      if (r.codigo_dev) q.set("dev", r.codigo_dev);
      if (r.canal) q.set("canal", r.canal);
      if (r.destino) q.set("destino", r.destino);
      if (vende && rubro) q.set("rubro", rubro);
      const siguiente = params.get("siguiente");
      if (!vende && siguiente?.startsWith("/") && !siguiente.startsWith("//")) q.set("siguiente", siguiente);
      router.push(`/verificar?${q}`);
    } catch (err) {
      setError((err as ErrorApi).message);
    } finally {
      setCargando(false);
    }
  }

  return (
    <form onSubmit={enviar} className="space-y-4">
      <div>
        <h1 className="text-[31px] font-extrabold leading-tight tracking-[-0.02em] text-pino">{vende ? "Crea tu cuenta de vendedor" : "Crea tu cuenta para comprar"}</h1>
        <p className="mt-1.5 text-gris">{vende ? "Solo necesitamos unos datos. Lo demás lo completas después." : "Para seguir tus pedidos y comprar más rápido."}</p>
      </div>

      {/* Primero se elige comprar o vender: decide el resto del formulario y también lo que pide Google. */}
      <div className="grid grid-cols-2 rounded-full bg-white p-1 ring-1 ring-linea">
        {(["comprador", "vendedor"] as const).map((r) => (
          <button
            key={r}
            type="button"
            onClick={() => setRol(r)}
            className={cn("h-10 rounded-full text-sm font-semibold transition", rol === r ? "bg-pino text-white" : "text-tinta hover:text-pino")}
          >
            {r === "comprador" ? "Quiero comprar" : "Quiero vender"}
          </button>
        ))}
      </div>

      <BotonGoogle texto="Registrarme con Google" rol={rol} />
      <SeparadorO texto="o con tu correo" />

      {error && <Aviso tono="error">{error}</Aviso>}
      <Campo etiqueta="Nombre y apellido">
        <Entrada value={f.nombre} onChange={cambiar("nombre")} placeholder="Ej. Camila Rojas" autoComplete="name" required minLength={3} />
      </Campo>
      <Campo etiqueta="Correo" ayuda="Ahí te enviaremos el código para confirmar tu cuenta.">
        <Entrada type="email" value={f.email} onChange={cambiar("email")} placeholder="nombre@correo.pe" autoComplete="email" required />
      </Campo>
      <Campo etiqueta="Celular" ayuda="Para avisarte de tus pedidos y que te contacten por WhatsApp.">
        <Entrada value={f.celular} onChange={cambiar("celular")} placeholder="987 654 321" inputMode="numeric" autoComplete="tel" required />
      </Campo>
      <Campo etiqueta="Contraseña">
        <EntradaClave value={f.password} onChange={cambiar("password")} placeholder="Mínimo 8 caracteres" autoComplete="new-password" minLength={8} required />
        <MedidorClave clave={f.password} />
      </Campo>

      {vende && <QueVendes rubro={rubro} onCambiar={setRubro} />}

      <Boton bloque tamano="lg" variante="acento" cargando={cargando}>
        {vende ? "Crear cuenta y configurar mi tienda" : "Crear cuenta"}
      </Boton>
      <AvisoTerminos />
      <p className="text-center text-sm text-gris">
        ¿Ya tienes cuenta?{" "}
        <Link href="/ingresar" className="font-bold text-pino hover:underline">
          Ingresa
        </Link>
      </p>
    </form>
  );
}

export default function Registro() {
  return (
    <Suspense>
      <Formulario />
    </Suspense>
  );
}
