"use client";

import { useState } from "react";
import { api, ErrorApi } from "@/lib/api";
import { Aviso, Boton, Campo, Entrada, EntradaClave, Modal, useAvisar } from "@/components/ui";

// Campo "Correo" del perfil: se ve, pero se cambia aparte porque a ese correo llegan los códigos para
// recuperar la cuenta. Pide la contraseña y un código que llega al correo NUEVO; al correo anterior le
// avisamos con un enlace "No fui yo".
export function CampoCorreo({ correo, alCambiar }: { correo: string; alCambiar: () => void }) {
  const avisar = useAvisar();
  const [abierto, setAbierto] = useState(false);
  const [paso, setPaso] = useState<"datos" | "codigo">("datos");
  const [nuevo, setNuevo] = useState("");
  const [clave, setClave] = useState("");
  const [codigo, setCodigo] = useState("");
  const [destino, setDestino] = useState("");
  const [error, setError] = useState("");
  const [enviando, setEnviando] = useState(false);

  function abrir() {
    setPaso("datos");
    setNuevo("");
    setClave("");
    setCodigo("");
    setError("");
    setAbierto(true);
  }

  async function enviar(e: React.FormEvent) {
    e.preventDefault();
    setEnviando(true);
    setError("");
    try {
      if (paso === "datos") {
        const r = await api.post<{ destino: string; codigo_dev?: string }>("/me/correo/codigo", { nuevo: nuevo.trim(), password: clave });
        setDestino(r.destino);
        if (r.codigo_dev) setCodigo(r.codigo_dev);
        setPaso("codigo");
      } else {
        await api.post("/me/correo", { codigo: codigo.trim() });
        setAbierto(false);
        avisar("Listo, cambiaste tu correo.");
        alCambiar();
      }
    } catch (err) {
      setError((err as ErrorApi).message);
    } finally {
      setEnviando(false);
    }
  }

  return (
    <>
      <Campo etiqueta="Correo" ayuda="Aquí te llegan los códigos y los avisos de seguridad.">
        <div className="flex gap-2">
          <Entrada value={correo || "Sin correo"} disabled className="bg-crema text-gris" />
          <Boton type="button" variante="secundario" onClick={abrir}>
            {correo ? "Cambiar" : "Agregar"}
          </Boton>
        </div>
      </Campo>

      <Modal abierto={abierto} onCerrar={() => setAbierto(false)} titulo={correo ? "Cambiar correo" : "Agregar correo"}>
        <form onSubmit={enviar} className="space-y-4">
          {error && <Aviso tono="error">{error}</Aviso>}
          {paso === "datos" ? (
            <>
              <p className="text-sm text-gris">
                Te enviaremos un código al correo nuevo para confirmar que es tuyo.
                {correo && " También le avisaremos al correo actual, por si no fuiste tú."}
              </p>
              <Campo etiqueta="Correo nuevo">
                <Entrada type="email" value={nuevo} onChange={(e) => setNuevo(e.target.value)} autoComplete="email" placeholder="tucorreo@ejemplo.com" required />
              </Campo>
              <Campo etiqueta="Tu contraseña" ayuda="Para confirmar que eres tú.">
                <EntradaClave value={clave} onChange={(e) => setClave(e.target.value)} autoComplete="current-password" required />
              </Campo>
              <Boton bloque cargando={enviando}>Enviarme el código</Boton>
            </>
          ) : (
            <>
              <p className="text-sm text-gris">
                Escribe el código de 6 dígitos que enviamos a <b className="text-tinta">{destino}</b>. Si no lo ves, revisa la carpeta de spam.
              </p>
              <Campo etiqueta="Código">
                <Entrada value={codigo} onChange={(e) => setCodigo(e.target.value.replace(/\D/g, "").slice(0, 6))} inputMode="numeric" autoComplete="one-time-code" placeholder="000000" required />
              </Campo>
              <Boton bloque cargando={enviando}>Cambiar correo</Boton>
              <button type="button" onClick={() => setPaso("datos")} className="w-full text-center text-sm font-semibold text-pino hover:underline">
                Usar otro correo
              </button>
            </>
          )}
        </form>
      </Modal>
    </>
  );
}
