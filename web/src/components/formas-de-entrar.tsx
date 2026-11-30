"use client";

import { useEffect, useState } from "react";
import { CheckCircle2 } from "lucide-react";
import { api, ErrorApi, useApi } from "@/lib/api";
import { Aviso, Boton, Campo, EntradaClave, Modal, useAvisar } from "@/components/ui";
import { BotonGoogle } from "@/components/boton-google";

type Acceso = { google: boolean; password: boolean; google_disponible: boolean };

// "Formas de entrar" en el perfil: vincular Google y crear una contraseña de respaldo.
// El respaldo sirve para entrar con el celular o el correo si un día no hay acceso a Google.
export function FormasDeEntrar({ Fila, volver }: { Fila: (p: { titulo: string; detalle?: string; children: React.ReactNode }) => React.ReactNode; volver: string }) {
  const { datos, recargar } = useApi<Acceso>("/me/acceso");
  const avisar = useAvisar();
  const [abierto, setAbierto] = useState(false);
  const [clave, setClave] = useState("");
  const [repite, setRepite] = useState("");
  const [error, setError] = useState("");
  const [cargando, setCargando] = useState(false);

  // Al volver de Google se avisa el resultado una sola vez.
  useEffect(() => {
    // Se lee de la dirección sin useSearchParams (así la página no necesita Suspense).
    const params = new URLSearchParams(window.location.search);
    if (params.get("google") === "vinculado") avisar("Listo, uniste tu cuenta de Google. Ya puedes entrar con ella.");
    const e = params.get("google_error");
    if (e) avisar(e, "error");
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  if (!datos) return null;

  async function crear(e: React.FormEvent) {
    e.preventDefault();
    if (clave !== repite) return setError("Las contraseñas no coinciden.");
    setError("");
    setCargando(true);
    try {
      const r = await api.post<{ mensaje: string }>("/me/password-respaldo", { password: clave });
      avisar(r.mensaje);
      setAbierto(false);
      recargar();
    } catch (err) {
      setError((err as ErrorApi).message);
    } finally {
      setCargando(false);
    }
  }

  return (
    <>
      {(datos.google_disponible || datos.google) && (
        <Fila titulo="Google" detalle={datos.google ? "Puedes entrar con un toque usando tu cuenta de Google." : "Entra más rápido, sin escribir tu contraseña."}>
          {datos.google ? (
            <span className="inline-flex items-center gap-1.5 text-sm font-bold text-pino"><CheckCircle2 className="size-4" /> Vinculada</span>
          ) : (
            <div className="w-56"><BotonGoogle modo="vincular" siguiente={volver} texto="Vincular Google" /></div>
          )}
        </Fila>
      )}
      {!datos.password && (
        <Fila titulo="Contraseña de respaldo" detalle="Si un día no puedes entrar con Google, entras con tu celular o correo y esta contraseña.">
          <Boton variante="secundario" onClick={() => { setClave(""); setRepite(""); setError(""); setAbierto(true); }}>Crear contraseña</Boton>
        </Fila>
      )}
      <Modal abierto={abierto} onCerrar={() => setAbierto(false)} titulo="Crear contraseña de respaldo">
        <form onSubmit={crear} className="space-y-4">
          {error && <Aviso tono="error">{error}</Aviso>}
          <Campo etiqueta="Contraseña" ayuda="Mínimo 8 caracteres, con mayúscula, minúscula y número.">
            <EntradaClave value={clave} onChange={(e) => setClave(e.target.value)} autoComplete="new-password" required />
          </Campo>
          <Campo etiqueta="Repítela">
            <EntradaClave value={repite} onChange={(e) => setRepite(e.target.value)} autoComplete="new-password" required />
          </Campo>
          <Boton bloque cargando={cargando}>Guardar contraseña</Boton>
        </form>
      </Modal>
    </>
  );
}
