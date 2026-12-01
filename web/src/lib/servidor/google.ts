import type { NextRequest, NextResponse } from "next/server";
import { API_URL } from "./sesion";
import { cabecerasCliente } from "./cliente";

// Cookies del viaje a Google (httpOnly: el JavaScript del navegador no las lee).
export const COOKIE_G_STATE = "vg_g_state"; // el state, para comprobar a la vuelta que es el mismo navegador
export const COOKIE_G_DESTINO = "vg_g_dest"; // a dónde volver después
export const COOKIE_G_REGISTRO = "vg_g_reg"; // registro a medias (falta elegir comprar o vender)

const seguro = process.env.NODE_ENV === "production";
export const opcionesCookie = (segundos: number) => ({ httpOnly: true, secure: seguro, sameSite: "lax" as const, path: "/", maxAge: segundos });

// La dirección pública desde donde entró la persona (con ngrok es el dominio de ngrok, no localhost).
export function origen(req: NextRequest) {
  const host = req.headers.get("x-forwarded-host") ?? req.headers.get("host") ?? "localhost:3000";
  const proto = req.headers.get("x-forwarded-proto") ?? (host.startsWith("localhost") ? "http" : "https");
  return `${proto}://${host}`;
}

// Solo rutas internas de VendiGo (nada de "//otro-sitio.com").
export function rutaSegura(ruta: string | null, porDefecto: string) {
  return ruta && ruta.startsWith("/") && !ruta.startsWith("//") && !ruta.startsWith("/admin") ? ruta : porDefecto;
}

export function cabecerasApi(req: NextRequest): Record<string, string> {
  return {
    "Content-Type": "application/json",
    ...cabecerasCliente(req),
    "User-Agent": req.headers.get("user-agent") ?? "",
  };
}

export async function llamarApi(req: NextRequest, ruta: string, cuerpo: unknown, acceso?: string) {
  const h = cabecerasApi(req);
  if (acceso) h.Authorization = `Bearer ${acceso}`;
  const r = await fetch(API_URL + ruta, { method: "POST", headers: h, body: JSON.stringify(cuerpo), cache: "no-store" }).catch(() => null);
  const datos = r ? await r.json().catch(() => ({})) : { mensaje: "No pudimos conectar con VendiGo. Inténtalo de nuevo." };
  return { ok: !!r?.ok, estado: r?.status ?? 502, datos };
}

export function limpiarCookiesGoogle(res: NextResponse) {
  for (const c of [COOKIE_G_STATE, COOKIE_G_DESTINO]) res.cookies.set(c, "", { path: "/", maxAge: 0 });
}
