"use client";

import Image from "next/image";
import Link from "next/link";
import { useState } from "react";
import { ArrowUpRight, Plus } from "lucide-react";
import { soles } from "@/lib/formato";
import { rubros } from "@/lib/catalogos";
import type { ProductoConTienda } from "./datos";

// Productos reales de las tiendas, con filtro por rubro.
export function ProductosConFiltro({ productos }: { productos: ProductoConTienda[] }) {
  const presentes = [...new Set(productos.map((p) => p.rubro))].filter((r) => rubros[r]);
  const [rubro, setRubro] = useState("");
  const lista = rubro ? productos.filter((p) => p.rubro === rubro) : productos;
  const chip = (activo: boolean) =>
    `h-10 rounded-full px-4 text-sm font-semibold transition ${activo ? "bg-pino text-white" : "bg-white text-tinta ring-1 ring-linea hover:ring-pino/40"}`;

  return (
    <>
      {presentes.length > 1 && (
        <div className="mb-6 flex flex-wrap gap-2" role="group" aria-label="Filtrar por rubro">
          <button className={chip(!rubro)} onClick={() => setRubro("")} aria-pressed={!rubro}>Todos</button>
          {presentes.map((r) => (
            <button key={r} className={chip(rubro === r)} onClick={() => setRubro(r)} aria-pressed={rubro === r}>{rubros[r]}</button>
          ))}
        </div>
      )}
      <div className="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4">
        {lista.map((p) => (
          <Link key={p.id} href={`/t/${p.slug}/p/${p.id}`} className="group flex flex-col overflow-hidden rounded-[22px] bg-white ring-1 ring-linea transition hover:-translate-y-0.5 hover:shadow-suave">
            <div className="relative aspect-[4/3] bg-crema">
              <Image src={p.imagen_url} alt={p.nombre} fill sizes="(max-width: 1024px) 50vw, 25vw" className="object-cover transition duration-500 group-hover:scale-[1.03]" unoptimized />
              <span className="absolute left-3 top-3 rounded-full bg-pino px-2.5 py-1 text-[11px] font-bold text-white">{p.tienda}</span>
              {p.descuento_pct > 0 && <span className="absolute right-3 top-3 rounded-full bg-coral px-2.5 py-1 text-[11px] font-bold text-white">-{p.descuento_pct}%</span>}
            </div>
            <div className="flex flex-1 flex-col p-4">
              <p className="text-[11px] font-semibold uppercase tracking-wide text-gris">{rubros[p.rubro] ?? "Tienda"}</p>
              <p className="mt-1 line-clamp-2 font-display text-[15px] font-bold leading-snug text-tinta">{p.nombre}</p>
              <div className="mt-auto flex items-center justify-between pt-4">
                <span className="font-display text-lg font-extrabold text-tinta">{soles(p.precio_final_centimos)}</span>
                <span className="inline-flex items-center gap-1 rounded-full bg-pino px-3 py-1.5 text-xs font-bold text-white">Ver <ArrowUpRight className="size-3.5" /></span>
              </div>
            </div>
          </Link>
        ))}
      </div>
    </>
  );
}

const PASOS = {
  comprar: [
    ["Explora tiendas", "Descubre emprendimientos por rubro, ciudad o lo que buscas."],
    ["Elige lo que te gusta", "Revisa fotos, precios, variantes y opiniones de quienes ya compraron."],
    ["Separa en el live o compra", "Escribe el código que dice la tienda en su live, o compra cuando quieras. Págale directo por Yape, Plin o transferencia."],
    ["Sigue tu pedido", "Te avisamos cada paso por SMS o correo. Si algo sale mal, VendiGo media tu reclamo."],
  ],
  vender: [
    ["Registra tu negocio", "Tu celular, tu rubro y cómo entregas. Listo en minutos."],
    ["Publica con una foto", "La IA te sugiere nombre, descripción, colores y material. Tú revisas y pones el precio."],
    ["Vende en vivo o todos los días", "En tu live, tus clientas separan con el código del producto. Fuera del live, compran desde tu tienda."],
    ["Cobra directo", "Tus clientes te pagan a tu Yape, Plin o cuenta. Sin comisión por venta."],
  ],
} as const;

// "Cómo funciona": dos caminos, comprar o vender.
export function ComoFunciona() {
  const [modo, setModo] = useState<"comprar" | "vender">("comprar");
  const boton = (m: "comprar" | "vender", t: string) => (
    <button
      onClick={() => setModo(m)}
      aria-pressed={modo === m}
      className={`h-11 rounded-full px-5 text-sm font-bold transition ${modo === m ? "bg-pino text-white" : "bg-white text-tinta ring-1 ring-linea"}`}
    >
      {t}
    </button>
  );
  return (
    <>
      <div className="mb-8 flex gap-2">{boton("comprar", "Quiero comprar")}{boton("vender", "Quiero vender")}</div>
      <ol className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {PASOS[modo].map(([t, d], i) => (
          <li key={t} className="rounded-[22px] bg-white p-6 ring-1 ring-linea">
            <span className="font-display text-4xl font-extrabold text-coral">{String(i + 1).padStart(2, "0")}</span>
            <p className="mt-4 font-display text-lg font-bold text-tinta">{t}</p>
            <p className="mt-1.5 text-sm leading-relaxed text-gris">{d}</p>
          </li>
        ))}
      </ol>
    </>
  );
}

// Preguntas frecuentes en acordeón.
export function Preguntas({ items }: { items: [string, string][] }) {
  const [abierta, setAbierta] = useState<number | null>(0);
  return (
    <div className="divide-y divide-pino/15 border-y border-pino/15">
      {items.map(([p, r], i) => (
        <div key={p}>
          <button
            onClick={() => setAbierta(abierta === i ? null : i)}
            aria-expanded={abierta === i}
            className="flex w-full items-center justify-between gap-4 py-5 text-left font-display text-[17px] font-bold text-tinta"
          >
            {p}
            <Plus className={`size-5 shrink-0 text-coral transition ${abierta === i ? "rotate-45" : ""}`} />
          </button>
          {abierta === i && <p className="-mt-1 pb-5 pr-8 leading-relaxed text-gris">{r}</p>}
        </div>
      ))}
    </div>
  );
}
