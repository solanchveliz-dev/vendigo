import { NextResponse, type NextRequest } from "next/server";
import { API_URL, borrarSesion, guardarSesion, renovar, tokens, type Sesion } from "@/lib/servidor/sesion";
import { cabecerasCliente } from "@/lib/servidor/cliente";

// Acciones que crean o cierran la sesión. El resto de llamadas pasa por /api/v1/*.
const destinos: Record<string, string> = {
  ingresar: "/api/v1/auth/login",
  verificar: "/api/v1/auth/verificar",
  mfa: "/api/v1/auth/mfa",
};

export async function POST(req: NextRequest, { params }: { params: Promise<{ accion: string }> }) {
  const { accion } = await params;

  if (accion === "salir") {
    const { refresh } = await tokens();
    if (refresh) {
      await fetch(`${API_URL}/api/v1/auth/logout`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refresh }),
      }).catch(() => null);
    }
    const res = NextResponse.json({ mensaje: "Sesión cerrada." });
    borrarSesion(res);
    return res;
  }

  if (accion === "renovar") {
    const { refresh, recordar } = await tokens();
    const s = refresh ? await renovar(refresh) : null;
    if (!s) return NextResponse.json({ codigo: "no_autorizado", mensaje: "Inicia sesión para continuar." }, { status: 401 });
    const res = NextResponse.json({ usuario: s.usuario });
    guardarSesion(res, s, recordar);
    return res;
  }

  const destino = destinos[accion];
  if (!destino) return NextResponse.json({ mensaje: "No encontrado." }, { status: 404 });

  // "recordar" solo lo usa esta capa (duración de las cookies); a la API no se le envía.
  let cuerpo = await req.text();
  let recordar = true;
  try {
    const { recordar: r, ...resto } = JSON.parse(cuerpo);
    recordar = r !== false;
    cuerpo = JSON.stringify(resto);
  } catch {}
  const r = await fetch(API_URL + destino, {
    method: "POST",
    // La IP y el navegador se reenvían para el historial de accesos y el aviso de "nuevo inicio de sesión".
    headers: {
      "Content-Type": "application/json",
      ...cabecerasCliente(req),
      "User-Agent": req.headers.get("user-agent") ?? "",
    },
    body: cuerpo,
    cache: "no-store",
  });
  const datos = await r.json().catch(() => ({}));
  if (!r.ok) return NextResponse.json(datos, { status: r.status });
  // Administrador: la contraseña fue correcta pero falta el código de su app (no hay sesión todavía).
  if (!datos.access_token) return NextResponse.json(datos);
  const s = datos as Sesion & { codigos_respaldo?: string[] };
  const res = NextResponse.json({ usuario: s.usuario, codigos_respaldo: s.codigos_respaldo });
  // Las sesiones de administrador nunca se "recuerdan": se cierran al cerrar el navegador.
  guardarSesion(res, s, recordar && s.usuario.rol !== "admin");
  return res;
}
