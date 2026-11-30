"use client";

import { useEffect, useState } from "react";

// Solo se muestra si la API tiene configurado el ingreso con Google.
let estado: Promise<boolean> | null = null;
export function useGoogleActivo() {
  const [activo, setActivo] = useState(false);
  useEffect(() => {
    // Solo se recuerda el "sí": si la API estaba apagada, la próxima página vuelve a preguntar.
    estado ??= fetch("/api/v1/auth/google/estado", { cache: "no-store" })
      .then((r) => (r.ok ? r.json() : { activo: false }))
      .then((d: { activo: boolean }) => d.activo)
      .catch(() => false);
    estado.then((a) => {
      if (!a) estado = null;
      setActivo(a);
    });
  }, []);
  return activo;
}

// Logo oficial de Google (las 4 formas de colores), como piden sus pautas de marca para este botón.
function LogoGoogle() {
  return (
    <svg viewBox="0 0 48 48" className="size-5" aria-hidden>
      <path fill="#EA4335" d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.85-6.85C35.9 2.38 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.22l7.98 6.19C12.43 13.72 17.74 9.5 24 9.5z" />
      <path fill="#4285F4" d="M46.98 24.55c0-1.57-.15-3.09-.38-4.55H24v9.02h12.94c-.58 2.96-2.26 5.48-4.78 7.18l7.73 6c4.51-4.18 7.09-10.36 7.09-17.65z" />
      <path fill="#FBBC05" d="M10.53 28.59c-.48-1.45-.76-2.99-.76-4.59s.27-3.14.76-4.59l-7.98-6.19C.92 16.46 0 20.12 0 24c0 3.88.92 7.54 2.56 10.78l7.97-6.19z" />
      <path fill="#34A853" d="M24 48c6.48 0 11.93-2.13 15.89-5.81l-7.73-6c-2.15 1.45-4.92 2.3-8.16 2.3-6.26 0-11.57-4.22-13.47-9.91l-7.98 6.19C6.51 42.62 14.62 48 24 48z" />
    </svg>
  );
}

// "Continuar con Google". modo "vincular" (con sesión) une Google a la cuenta actual.
// rol: lo que eligió en el registro (comprar o vender), para no volver a preguntarlo al regresar de Google.
export function BotonGoogle({
  siguiente = "",
  modo = "entrar",
  texto = "Continuar con Google",
  rol,
}: {
  siguiente?: string;
  modo?: "entrar" | "vincular";
  texto?: string;
  rol?: "comprador" | "vendedor";
}) {
  const activo = useGoogleActivo();
  if (!activo) return null;
  const q = new URLSearchParams();
  if (modo === "vincular") q.set("modo", "vincular");
  if (siguiente) q.set("siguiente", siguiente);
  if (rol) q.set("rol", rol);
  return (
    <a
      href={`/api/sesion/google/inicio${q.size ? `?${q}` : ""}`}
      className="flex h-12 w-full items-center justify-center gap-3 rounded-full bg-white px-5 text-sm font-bold text-tinta ring-1 ring-linea transition hover:bg-arena/40"
    >
      <LogoGoogle /> {texto}
    </a>
  );
}

// Separador "o" entre Google y el formulario de siempre.
export function SeparadorO({ texto = "o con tu celular" }: { texto?: string }) {
  const activo = useGoogleActivo();
  if (!activo) return null;
  return (
    <div className="flex items-center gap-3 text-xs font-semibold text-gris">
      <span className="h-px flex-1 bg-linea" /> {texto} <span className="h-px flex-1 bg-linea" />
    </div>
  );
}
