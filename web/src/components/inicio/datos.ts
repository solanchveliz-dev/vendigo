import { API_URL } from "@/lib/servidor/sesion";

// Datos reales para la página de inicio: tiendas, productos y planes de la base de VendiGo.
// Si la API no responde, la página igual se muestra (sin esas secciones), nunca con datos inventados.

export type ProductoInicio = { id: string; nombre: string; precio_final_centimos: number; descuento_pct: number; imagen_url: string; destacado: boolean };
export type TiendaInicio = {
  id: string; nombre: string; slug: string; rubro: string; descripcion: string; lugar: string; logo_url: string;
  reputacion: string; ventas: number; entregas: string[]; productos: ProductoInicio[];
};
export type PlanInicio = { id: string; nombre: string; precio_centimos: number; ventas_mes: number | null; creditos_ia: number; productos_max: number | null };

async function leer<T>(ruta: string, vacio: T): Promise<T> {
  try {
    const r = await fetch(`${API_URL}/api/v1${ruta}`, { next: { revalidate: 120 }, signal: AbortSignal.timeout(8000) });
    return r.ok ? ((await r.json()) as T) : vacio;
  } catch {
    return vacio;
  }
}

export async function datosInicio() {
  const [busqueda, planes] = await Promise.all([
    leer<{ tiendas: TiendaInicio[] }>("/buscar", { tiendas: [] }),
    leer<{ planes: PlanInicio[]; paquete_ventas?: number; paquete_precio_centimos?: number }>("/planes", { planes: [] }),
  ]);
  const tiendas = (busqueda.tiendas ?? []).filter((t) => t.productos?.length);
  const productos = tiendas.flatMap((t) =>
    t.productos.filter((p) => p.imagen_url).map((p) => ({ ...p, tienda: t.nombre, slug: t.slug, rubro: t.rubro })),
  );
  return {
    tiendas: tiendas.slice(0, 4),
    productos: productos.slice(0, 12),
    planes: planes.planes ?? [],
    paquete: planes.paquete_ventas ? { ventas: planes.paquete_ventas, precio: planes.paquete_precio_centimos ?? 0 } : null,
  };
}

export type ProductoConTienda = Awaited<ReturnType<typeof datosInicio>>["productos"][number];
