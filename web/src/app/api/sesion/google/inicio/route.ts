import { NextResponse, type NextRequest } from "next/server";
import { tokens } from "@/lib/servidor/sesion";
import { COOKIE_G_DESTINO, COOKIE_G_STATE, llamarApi, opcionesCookie, origen, rutaSegura } from "@/lib/servidor/google";

// "Continuar con Google": pide a la API el enlace a Google y lleva allá a la persona.
// ?modo=vincular (con sesión) une Google a la cuenta actual. ?siguiente= es a dónde volver.
export async function GET(req: NextRequest) {
  const base = origen(req);
  const vincular = req.nextUrl.searchParams.get("modo") === "vincular";
  const destino = rutaSegura(req.nextUrl.searchParams.get("siguiente"), vincular ? "/mi-cuenta/perfil" : "");
  // Lo que eligió en el registro (solo estos dos valores). Se guarda para no volver a preguntarlo.
  const rolPedido = req.nextUrl.searchParams.get("rol");
  const rol = rolPedido === "comprador" || rolPedido === "vendedor" ? rolPedido : "";
  const { acceso } = await tokens();
  if (vincular && !acceso) return NextResponse.redirect(`${base}/ingresar`);

  const r = await llamarApi(req, vincular ? "/api/v1/me/google/inicio" : "/api/v1/auth/google/inicio", {}, vincular ? acceso : undefined);
  if (!r.ok) {
    const volver = vincular ? destino : "/ingresar";
    return NextResponse.redirect(`${base}${volver}${volver.includes("?") ? "&" : "?"}google_error=${encodeURIComponent(r.datos.mensaje ?? "No pudimos abrir Google.")}`);
  }
  const res = NextResponse.redirect(r.datos.url);
  res.cookies.set(COOKIE_G_STATE, r.datos.state, opcionesCookie(600));
  res.cookies.set(COOKIE_G_DESTINO, JSON.stringify({ destino, vincular, rol }), opcionesCookie(600));
  return res;
}
