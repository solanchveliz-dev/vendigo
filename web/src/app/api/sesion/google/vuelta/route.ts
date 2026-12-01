import { NextResponse, type NextRequest } from "next/server";
import { guardarSesion, type Sesion } from "@/lib/servidor/sesion";
import { COOKIE_G_DESTINO, COOKIE_G_REGISTRO, COOKIE_G_STATE, limpiarCookiesGoogle, llamarApi, opcionesCookie, origen, rutaSegura } from "@/lib/servidor/google";

// Google vuelve aquí con ?code&state. Se comprueba que el state sea el de este navegador y la API
// termina el ingreso. Nada de esto queda en la URL final ni en el historial.
export async function GET(req: NextRequest) {
  const base = origen(req);
  const q = req.nextUrl.searchParams;
  let ida: { destino: string; vincular: boolean; rol?: string } = { destino: "", vincular: false };
  try {
    ida = JSON.parse(req.cookies.get(COOKIE_G_DESTINO)?.value ?? "{}");
  } catch {}
  const volverConError = (mensaje: string) => {
    const pagina = ida.vincular ? rutaSegura(ida.destino, "/mi-cuenta/perfil") : "/ingresar";
    const res = NextResponse.redirect(`${base}${pagina}${pagina.includes("?") ? "&" : "?"}google_error=${encodeURIComponent(mensaje)}`);
    limpiarCookiesGoogle(res);
    return res;
  };

  if (q.get("error")) return volverConError("Cancelaste el ingreso con Google.");
  const state = q.get("state") ?? "";
  const code = q.get("code") ?? "";
  // El state tiene que ser el mismo que guardamos al salir hacia Google (evita que alguien te haga entrar a su cuenta).
  if (!state || state !== req.cookies.get(COOKIE_G_STATE)?.value) return volverConError("El ingreso con Google venció. Vuelve a intentarlo.");

  const r = await llamarApi(req, "/api/v1/auth/google", { code, state });
  if (!r.ok) return volverConError(r.datos.mensaje ?? "No pudimos completar el ingreso con Google.");
  const d = r.datos;

  if (d.vinculado) {
    const pagina = rutaSegura(ida.destino, "/mi-cuenta/perfil");
    const res = NextResponse.redirect(`${base}${pagina}${pagina.includes("?") ? "&" : "?"}google=vinculado`);
    limpiarCookiesGoogle(res);
    return res;
  }
  if (d.pendiente) {
    // Persona nueva: falta elegir comprar o vender. El registro viaja en una cookie httpOnly, no en la URL.
    const q = new URLSearchParams({ nombre: d.nombre ?? "" });
    if (ida.rol === "comprador" || ida.rol === "vendedor") q.set("rol", ida.rol);
    // A dónde volver después (por ejemplo, el checkout donde estaba comprando).
    const volver = rutaSegura(ida.destino, "");
    if (volver && !volver.startsWith("/vendedor")) q.set("siguiente", volver);
    const res = NextResponse.redirect(`${base}/registro/google?${q}`);
    res.cookies.set(COOKIE_G_REGISTRO, d.registro, opcionesCookie(1800));
    limpiarCookiesGoogle(res);
    return res;
  }
  if (d.mfa && d.desafio) {
    // Activó el segundo paso: la página de ingreso lo pide. Va en el fragmento (#), que no llega a ningún servidor.
    const datos = Buffer.from(JSON.stringify(d)).toString("base64url");
    const res = NextResponse.redirect(`${base}/ingresar#g_mfa=${datos}`);
    limpiarCookiesGoogle(res);
    return res;
  }
  const s = d as Sesion;
  const destino =
    s.usuario.rol === "comprador"
      ? rutaSegura(ida.destino && !ida.destino.startsWith("/vendedor") ? ida.destino : null, "/mi-cuenta")
      : s.usuario.tienda_id
        ? rutaSegura(ida.destino, "/vendedor")
        : "/vendedor/crear-tienda";
  const res = NextResponse.redirect(`${base}${destino}`);
  guardarSesion(res, s, true);
  limpiarCookiesGoogle(res);
  return res;
}
