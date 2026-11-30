import { NextResponse, type NextRequest } from "next/server";
import { guardarSesion, type Sesion } from "@/lib/servidor/sesion";
import { COOKIE_G_REGISTRO, llamarApi } from "@/lib/servidor/google";

// Termina el registro con Google: la persona eligió comprar o vender y dejó su celular.
export async function POST(req: NextRequest) {
  const registro = req.cookies.get(COOKIE_G_REGISTRO)?.value;
  if (!registro) return NextResponse.json({ mensaje: "Tu registro con Google venció. Vuelve a tocar “Continuar con Google”." }, { status: 400 });
  const { rol, celular } = await req.json().catch(() => ({}));
  const r = await llamarApi(req, "/api/v1/auth/google/completar", { registro, rol, celular });
  if (!r.ok) return NextResponse.json(r.datos, { status: r.estado });
  const s = r.datos as Sesion;
  const res = NextResponse.json({ usuario: s.usuario });
  guardarSesion(res, s, true);
  res.cookies.set(COOKIE_G_REGISTRO, "", { path: "/", maxAge: 0 });
  return res;
}
