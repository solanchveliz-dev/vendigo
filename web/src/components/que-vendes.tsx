"use client";

import { Apple, Armchair, Dumbbell, Gem, Headphones, Palette, Shirt, Sparkles, type LucideIcon } from "lucide-react";
import { cn } from "@/components/ui";

// Lo que elige aquí se usa para dejar listo el rubro al crear su tienda.
// Lo usan el registro con correo y el registro con Google, para que pidan lo mismo.
export const QUE_VENDES: { id: string; texto: string; icono: LucideIcon }[] = [
  { id: "moda", texto: "Moda", icono: Shirt },
  { id: "belleza", texto: "Belleza", icono: Sparkles },
  { id: "hogar", texto: "Hogar", icono: Armchair },
  { id: "tecnologia", texto: "Tecnología", icono: Headphones },
  { id: "comida", texto: "Alimentos", icono: Apple },
  { id: "artesania", texto: "Artesanías", icono: Palette },
  { id: "accesorios", texto: "Accesorios", icono: Gem },
  { id: "deportes", texto: "Deportes", icono: Dumbbell },
];

export function QueVendes({ rubro, onCambiar }: { rubro: string; onCambiar: (id: string) => void }) {
  return (
    <div>
      <p className="mb-2 text-sm text-gris">
        <b className="text-tinta">¿Qué vendes?</b> · así dejamos lista tu tienda
      </p>
      <div className="grid grid-cols-2 gap-2.5">
        {QUE_VENDES.map(({ id, texto, icono: I }) => {
          const activo = rubro === id;
          return (
            <button
              key={id}
              type="button"
              onClick={() => onCambiar(activo ? "" : id)}
              aria-pressed={activo}
              className={cn(
                "flex h-14 items-center gap-3 rounded-2xl bg-white px-2.5 text-left text-sm font-bold text-tinta ring-1 transition",
                activo ? "ring-2 ring-pino" : "ring-linea hover:ring-pino/40",
              )}
            >
              <span className={cn("grid size-9 place-items-center rounded-xl", activo ? "bg-pino text-white" : "bg-coral-claro text-tinta")}>
                <I className="size-[18px]" />
              </span>
              {texto}
            </button>
          );
        })}
      </div>
    </div>
  );
}
