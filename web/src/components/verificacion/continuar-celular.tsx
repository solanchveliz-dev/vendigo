"use client";

import { useEffect, useRef, useState } from "react";
import QRCode from "qrcode";
import { Smartphone, X } from "lucide-react";
import { api, ErrorApi } from "@/lib/api";
import { Boton, useAvisar } from "@/components/ui";

export type FotoCelular = { key: string; url: string };
export type FotosCelular = Record<string, FotoCelular>;

// "Continuar en mi celular": muestra un QR que abre en el celular una página para tomar las 3 fotos.
// El QR solo sirve para subir esas fotos (no abre la cuenta) y caduca a los 10 minutos.
// Mientras está abierto, revisa cada 3 segundos si llegaron fotos y se las pasa al formulario.
export function ContinuarEnCelular({ alRecibir }: { alRecibir: (f: FotosCelular) => void }) {
  const avisar = useAvisar();
  const [qr, setQr] = useState<{ img: string; vence: number } | null>(null);
  const [cargando, setCargando] = useState(false);
  const [restan, setRestan] = useState(0);
  const vistas = useRef<Set<string>>(new Set());

  async function abrir() {
    setCargando(true);
    try {
      const r = await api.post<{ token: string; expira_en: string }>("/vendedor/verificacion/celular");
      const enlace = `${window.location.origin}/verificar-celular/${r.token}`;
      setQr({ img: await QRCode.toDataURL(enlace, { width: 240, margin: 1 }), vence: new Date(r.expira_en).getTime() });
      vistas.current = new Set();
    } catch (e) {
      avisar((e as ErrorApi).message, "error");
    } finally {
      setCargando(false);
    }
  }

  useEffect(() => {
    if (!qr) return;
    const revisar = async () => {
      const quedan = Math.max(0, Math.round((qr.vence - Date.now()) / 1000));
      setRestan(quedan);
      if (!quedan) return;
      const d = await api.get<{ activo: boolean; fotos: FotosCelular }>("/vendedor/verificacion/celular").catch(() => null);
      if (!d) return;
      const nuevas = Object.entries(d.fotos ?? {}).filter(([, f]) => f && !vistas.current.has(f.key));
      if (nuevas.length) {
        nuevas.forEach(([, f]) => vistas.current.add(f.key));
        alRecibir(Object.fromEntries(nuevas));
      }
    };
    revisar();
    const t = setInterval(revisar, 3000);
    return () => clearInterval(t);
  }, [qr, alRecibir]);

  const vencido = !!qr && restan <= 0;

  if (!qr)
    return (
      <Boton type="button" variante="secundario" cargando={cargando} onClick={abrir}>
        <Smartphone className="size-4" /> Continuar en mi celular
      </Boton>
    );

  return (
    <div className="flex flex-wrap items-center gap-5 rounded-2xl bg-crema p-4 ring-1 ring-linea">
      {vencido ? (
        <div className="grid size-[160px] place-items-center rounded-xl bg-white text-center text-sm text-gris ring-1 ring-linea">Código vencido</div>
      ) : (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={qr.img} alt="Código QR para continuar en tu celular" className="size-[160px] rounded-xl bg-white p-1 ring-1 ring-linea" />
      )}
      <div className="min-w-0 flex-1 space-y-1.5 text-sm">
        <p className="font-bold text-tinta">Escanéalo con la cámara de tu celular</p>
        <p className="text-gris">Toma ahí las fotos de tu documento y tu selfie. Van apareciendo aquí solas.</p>
        <p className="text-xs text-gris">
          {vencido ? "El código venció." : `Vence en ${Math.floor(restan / 60)}:${String(restan % 60).padStart(2, "0")}.`} Solo sirve para subir estas fotos: no abre tu cuenta. No lo compartas.
        </p>
        <div className="flex gap-3 pt-1">
          {vencido && <button type="button" onClick={abrir} className="font-bold text-pino underline underline-offset-2">Generar otro código</button>}
          <button type="button" onClick={() => setQr(null)} className="inline-flex items-center gap-1 font-semibold text-gris underline underline-offset-2"><X className="size-3.5" /> Cerrar</button>
        </div>
      </div>
    </div>
  );
}
