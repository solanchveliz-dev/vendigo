"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ShieldAlert } from "lucide-react";
import { Aviso, Boton } from "@/components/ui";
import { api, ErrorApi } from "@/lib/api";

// Se abre desde el enlace "No fui yo" de un correo de seguridad. No actúa sola al abrirse (algunos
// correos revisan los enlaces automáticamente): la persona confirma con un botón.
export default function NoFuiYo() {
  const [token, setToken] = useState("");
  const [listo, setListo] = useState("");
  const [error, setError] = useState("");
  const [cargando, setCargando] = useState(false);

  useEffect(() => {
    // El token va después de "#": no viaja al servidor web ni queda en registros. Se quita de la barra.
    setToken(window.location.hash.slice(1));
    window.history.replaceState(null, "", window.location.pathname);
  }, []);

  async function bloquear() {
    setCargando(true);
    setError("");
    try {
      const r = await api.post<{ mensaje: string }>("/auth/no-fui-yo", { token });
      setListo(r.mensaje);
    } catch (e) {
      setError((e as ErrorApi).message);
    } finally {
      setCargando(false);
    }
  }

  return (
    <div className="space-y-5">
      <span className="grid size-14 place-items-center rounded-2xl bg-coral-claro text-coral">
        <ShieldAlert className="size-7" />
      </span>
      <div>
        <h1 className="text-[28px] font-extrabold leading-tight text-pino">¿No fuiste tú?</h1>
        <p className="mt-1.5 text-gris">Protegemos tu cuenta ahora mismo.</p>
      </div>

      {listo ? (
        <>
          <Aviso tono="ok">{listo}</Aviso>
          <Link href="/recuperar" className="block">
            <Boton bloque tamano="lg">Crear una contraseña nueva</Boton>
          </Link>
        </>
      ) : (
        <>
          {error && <Aviso tono="error">{error}</Aviso>}
          <ul className="space-y-2 rounded-2xl bg-white p-4 text-sm text-tinta ring-1 ring-linea">
            <li>• Cerramos la sesión en todos los equipos, también en el de quien entró.</li>
            <li>• Bloqueamos tu cuenta: nadie podrá entrar, ni con la contraseña.</li>
            <li>• Si cambiaron tu correo, lo devolvemos al anterior.</li>
            <li>• Para volver a entrar, creas una contraseña nueva con «¿Olvidaste tu contraseña?».</li>
          </ul>
          <Boton bloque tamano="lg" variante="peligro" cargando={cargando} disabled={!token} onClick={bloquear}>
            Sí, bloquear mi cuenta
          </Boton>
          {!token && <p className="text-center text-sm text-gris">Abre esta página desde el enlace del correo que te enviamos.</p>}
          <p className="text-center text-sm text-gris">
            ¿Sí fuiste tú? <Link href="/" className="font-bold text-pino hover:underline">No hagas nada</Link>.
          </p>
        </>
      )}
    </div>
  );
}
