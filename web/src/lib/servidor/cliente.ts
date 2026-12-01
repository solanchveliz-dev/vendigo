import type { NextRequest } from "next/server";

// IP real del visitante, para los límites de intentos y el historial de accesos de la API.
// Detrás de un proxy (Caddy, Render) la ÚLTIMA IP de X-Forwarded-For es la que puso ese proxy; las anteriores
// las pudo inventar el visitante. IP_CLIENTE_CABECERA permite usar otra cabecera que la plataforma garantiza.
const CABECERA = (process.env.IP_CLIENTE_CABECERA ?? "").toLowerCase();
// Clave compartida con la API (PROXY_CLAVE): sin ella la API no cree la IP que le mandamos.
const CLAVE = process.env.PROXY_CLAVE ?? "";

export function ipCliente(req: NextRequest): string {
  if (CABECERA) {
    const v = req.headers.get(CABECERA)?.trim();
    if (v) return v;
  }
  const partes = (req.headers.get("x-forwarded-for") ?? "").split(",").map((s) => s.trim()).filter(Boolean);
  return partes.at(-1) ?? "";
}

// Cabeceras con la IP del visitante para reenviar a la API.
export function cabecerasCliente(req: NextRequest): Record<string, string> {
  const h: Record<string, string> = { "X-Forwarded-For": req.headers.get("x-forwarded-for") ?? "" };
  if (CLAVE) {
    h["X-VendiGo-Cliente"] = ipCliente(req);
    h["X-VendiGo-Proxy"] = CLAVE;
  }
  return h;
}
