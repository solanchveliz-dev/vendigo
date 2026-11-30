"use client";

import Image from "next/image";
import { use, useEffect, useState } from "react";
import { Camera, CheckCircle2, Lock } from "lucide-react";
import { api, ErrorApi } from "@/lib/api";
import { subirImagen } from "@/lib/subir";
import { Cargando } from "@/components/ui";

type Estado = { tienda: string; listas: string[] };

const FOTOS: { tipo: "frente" | "reverso" | "selfie"; titulo: string; ayuda: string; camara: "environment" | "user" }[] = [
  { tipo: "frente", titulo: "Documento: frente", ayuda: "Sobre una mesa, con buena luz y sin reflejos.", camara: "environment" },
  { tipo: "reverso", titulo: "Documento: reverso", ayuda: "Que se lean todos los datos.", camara: "environment" },
  { tipo: "selfie", titulo: "Selfie con tu documento", ayuda: "Tu cara y el documento juntos, bien visibles.", camara: "user" },
];

// Página que abre el QR de "Continuar en mi celular". No inicia sesión: el código solo permite subir estas
// 3 fotos de la verificación de identidad. Cada foto aparece sola en la computadora.
export default function VerificarDesdeCelular({ params }: { params: Promise<{ token: string }> }) {
  const { token } = use(params);
  const [estado, setEstado] = useState<Estado | null>(null);
  const [error, setError] = useState("");
  const [subiendo, setSubiendo] = useState("");

  useEffect(() => {
    api.get<Estado>(`/verificacion-celular/${token}`).then(setEstado, (e) => setError((e as ErrorApi).message));
  }, [token]);

  async function tomar(tipo: string, archivo?: File) {
    if (!archivo) return;
    setSubiendo(tipo);
    setError("");
    try {
      // La foto se reduce en el celular y va directo al almacenamiento privado con una URL firmada.
      const f = await subirImagen(archivo, tipo as "frente", `/verificacion-celular/${token}/archivo`);
      setEstado(await api.post<Estado>(`/verificacion-celular/${token}/foto`, { tipo, key: f.key }));
    } catch (e) {
      setError((e as ErrorApi).message || (e as Error).message);
    } finally {
      setSubiendo("");
    }
  }

  const listas = estado?.listas ?? [];
  const completo = listas.includes("frente") && listas.includes("selfie");

  return (
    <div className="min-h-screen bg-crema px-5 py-8">
      <div className="mx-auto max-w-md">
        <div className="flex items-center gap-2">
          <Image src="/logo.png" alt="" width={34} height={34} className="rounded-full bg-white" />
          <span className="font-display text-lg font-extrabold text-pino">Vendi<span className="text-coral">Go</span></span>
        </div>

        {!estado && !error && <Cargando />}

        {error && !estado && (
          <div className="mt-10 rounded-[22px] bg-white p-6 text-center shadow-suave ring-1 ring-linea/60">
            <p className="text-lg font-extrabold text-tinta">Este código ya no sirve</p>
            <p className="mt-2 text-sm text-gris">{error}</p>
          </div>
        )}

        {estado && (
          <>
            <h1 className="mt-6 text-2xl font-extrabold text-tinta">Verifica tu identidad</h1>
            <p className="mt-1 text-sm text-gris">Para la tienda <b className="text-tinta">{estado.tienda}</b>. Las fotos aparecen solas en tu computadora.</p>

            <div className="mt-5 space-y-3">
              {FOTOS.map((x) => {
                const lista = listas.includes(x.tipo);
                return (
                  <label key={x.tipo} className={`flex cursor-pointer items-center gap-4 rounded-[20px] bg-white p-4 shadow-suave ring-1 ${lista ? "ring-pino" : "ring-linea/60"}`}>
                    <span className={`grid size-12 shrink-0 place-items-center rounded-xl ${lista ? "bg-pino text-white" : "bg-pino-claro text-pino"}`}>
                      {lista ? <CheckCircle2 className="size-6" /> : <Camera className="size-6" />}
                    </span>
                    <span className="min-w-0 flex-1">
                      <b className="block text-tinta">{x.titulo}{x.tipo === "reverso" ? " (si tu documento lo tiene)" : ""}</b>
                      <span className="text-xs text-gris">{subiendo === x.tipo ? "Subiendo…" : lista ? "Lista. Toca para tomarla de nuevo." : x.ayuda}</span>
                    </span>
                    <input type="file" accept="image/jpeg,image/png,image/webp" capture={x.camara} className="hidden" disabled={!!subiendo} onChange={(e) => tomar(x.tipo, e.target.files?.[0])} />
                  </label>
                );
              })}
            </div>

            {error && <p className="mt-3 text-sm text-error">{error}</p>}

            {completo && (
              <p className="mt-5 rounded-2xl bg-pino-claro px-4 py-3 text-sm font-semibold text-pino">
                ¡Listo! Vuelve a tu computadora, revisa tus datos y toca “Enviar para revisión”.
              </p>
            )}
            <p className="mt-6 flex items-start gap-2 text-xs text-gris">
              <Lock className="mt-0.5 size-3.5 shrink-0" /> Tus fotos se guardan en un almacenamiento privado y solo las ve el equipo de VendiGo para verificarte. Este enlace caduca en 10 minutos y no abre tu cuenta.
            </p>
          </>
        )}
      </div>
    </div>
  );
}
