import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { ArrowUpRight, Camera, Hash, MessageCircleHeart, Radio, Search, Share2, ShieldCheck, Store, Timer, Wallet } from "lucide-react";
import { CuentaPublica } from "@/components/tienda/cuenta-publica";
import { rubros } from "@/lib/catalogos";
import { soles } from "@/lib/formato";
import { datosInicio, type PlanInicio, type TiendaInicio } from "@/components/inicio/datos";
import { ComoFunciona, Preguntas, ProductosConFiltro } from "@/components/inicio/interactivos";

export const metadata: Metadata = {
  title: { absolute: "VendiGo · Vende en tus lives sin perder ningún pedido" },
  description: "Para emprendedores que venden en vivo por TikTok, Facebook o Instagram: tus clientas separan con el código del producto, ven el stock real y te pagan directo. Crea tu tienda gratis.",
};

// La portada se vuelve a generar cada 2 minutos con las tiendas y productos reales.
export const revalidate = 120;

const CATEGORIAS: [string, string][] = [
  ["moda", "/inicio/casaca.jpg"],
  ["accesorios", "/inicio/aretes.jpg"],
  ["belleza", "/inicio/crema.jpg"],
  ["comida", "/inicio/pancakes.jpg"],
  ["hogar", "/inicio/vela.jpg"],
  ["tecnologia", "/inicio/smartwatch.jpg"],
  ["deportes", "/inicio/zapatillas.jpg"],
  ["artesania", "/inicio/collar.jpg"],
];

const PREGUNTAS: [string, string][] = [
  ["¿Qué es VendiGo?", "La tienda para emprendedores que venden en vivo por TikTok, Facebook o Instagram, y también todos los días. Tus clientas separan, te pagan directo y siguen su pedido paso a paso."],
  ["¿Cómo funciona el Modo live?", "Prendes el Modo live, eliges qué productos entran y cuántos minutos hay para pagar (3, 5, 10 o 15). Compartes el enlace en tu transmisión y dices el código de cada producto. Tus clientas escriben el código, ven el stock al momento y separan. Si no pagan a tiempo, el producto se libera solo."],
  ["¿Necesito dejar TikTok o mis redes?", "No. Sigues transmitiendo donde ya te ven. VendiGo se encarga de lo que pasa después del \"mío\": quién separó, cuánto stock queda y quién ya pagó."],
  ["¿Cómo pago mi compra?", "Le pagas directo a la tienda con Yape, Plin, transferencia o el link de tarjeta que ella ofrezca. VendiGo no recibe ni retiene el dinero de las ventas."],
  ["¿Necesito una cuenta para comprar?", "No. Puedes comprar con tu celular: te enviamos un código por SMS y el enlace para seguir tu pedido. Si quieres, también puedes entrar con Google."],
  ["¿Cómo sé en qué va mi pedido?", "Cada cambio (aceptado, enviado, listo para recojo, entregado) te llega por SMS o correo y lo ves en tu enlace de seguimiento."],
  ["¿Y si mi pedido no llega o tiene un problema?", "Abres un reclamo desde tu seguimiento. La tienda responde y, si no se ponen de acuerdo, VendiGo revisa el caso. También está el Libro de Reclamaciones."],
  ["¿Las opiniones son reales?", "Solo puede opinar quien compró el producto, con su código de pedido, y puede subir fotos de cómo le llegó."],
  ["¿Cuánto cuesta vender en VendiGo?", "Empiezas gratis. No cobramos comisión por venta: los planes de pago dan más ventas al mes, más productos y más créditos de IA, y el primero tiene un mes gratis."],
];

const contenedor = "mx-auto w-full max-w-[1320px] px-5 sm:px-10";
const etiqueta = "text-xs font-bold uppercase tracking-[0.14em] text-coral";
const titulo = "font-display text-[34px] font-extrabold leading-[1.05] tracking-[-0.03em] sm:text-5xl";
const pildora = "inline-flex h-12 items-center gap-1.5 rounded-full px-6 font-bold transition";

export default async function Inicio() {
  const { tiendas, productos, planes, paquete } = await datosInicio();

  return (
    <div className="min-h-screen bg-crema text-tinta">
      {/* Franja superior */}
      <div className="bg-[#0a2f33] text-[12px] text-white/75">
        <div className={`${contenedor} flex h-9 items-center justify-between`}>
          <span><span className="text-coral">✳</span> Tiendas de emprendedores del Perú · pedidos con seguimiento</span>
          <span className="hidden sm:inline">Un lugar para comprar. Una oportunidad para crecer.</span>
        </div>
      </div>

      {/* Navegación */}
      <header className="sticky top-0 z-30 border-b border-linea/70 bg-crema/90 backdrop-blur">
        <div className={`${contenedor} flex h-[76px] items-center justify-between gap-6`}>
          <Link href="/" className="flex items-center gap-2.5" aria-label="VendiGo, inicio">
            <Image src="/logo.png" alt="" width={44} height={44} priority />
            <span className="font-display text-[22px] font-extrabold tracking-tight text-pino">Vendi<span className="text-coral">Go</span></span>
          </Link>
          <nav className="hidden items-center gap-7 text-[15px] font-semibold lg:flex" aria-label="Secciones">
            <a href="#live" className="hover:text-coral">Modo live</a>
            <a href="#tiendas" className="hover:text-coral">Tiendas</a>
            <a href="#categorias" className="hover:text-coral">Categorías</a>
            <a href="#como-funciona" className="hover:text-coral">Cómo funciona</a>
            <a href="#vender" className="hover:text-coral">Vende con nosotros</a>
            <a href="#planes" className="hover:text-coral">Planes</a>
          </nav>
          <div className="flex items-center gap-2">
            <Link href="/buscar" className="hidden items-center gap-1.5 rounded-full px-3 py-2.5 text-sm font-bold text-pino hover:bg-pino-claro sm:inline-flex">
              <Search className="size-4" /> Buscar
            </Link>
            <CuentaPublica />
          </div>
        </div>
      </header>

      <main>
        {/* Portada */}
        <section className="relative overflow-hidden bg-pino text-white">
          <div className="pointer-events-none absolute -right-40 -top-40 size-[720px] rounded-full border-[70px] border-white/[0.04]" />
          <div className={`${contenedor} relative grid items-center gap-12 pb-20 pt-12 lg:grid-cols-[1.05fr_1fr] lg:pb-24 lg:pt-16`}>
            <div>
              <p className="inline-flex items-center gap-2 rounded-full border border-white/25 px-4 py-2 text-[11px] font-bold uppercase tracking-[0.14em] text-white/85">
                <Radio className="size-3.5 text-coral" /> Para quienes venden en vivo
              </p>
              <h1 className="mt-7 font-display text-[46px] font-extrabold leading-[0.98] tracking-[-0.045em] sm:text-[68px] xl:text-[80px]">
                Tú vendes en tu live. <span className="text-coral">Nosotros ordenamos</span>{" "}
                <span className="font-serif font-medium italic tracking-[-0.02em] text-[#cfe6e4]">cada &ldquo;mío&rdquo;.</span>
              </h1>
              <p className="mt-6 max-w-[46ch] text-lg leading-relaxed text-white/80">
                Transmite en TikTok, Facebook o Instagram como siempre. Dices el código del producto, tus clientas lo separan con el stock real y te pagan por Yape o Plin en minutos. Lo que no se paga, se libera solo.
              </p>
              <div className="mt-8 flex flex-wrap gap-3">
                <Link href="/registro" className={`${pildora} bg-coral text-white hover:brightness-95`}>Crear mi tienda gratis <ArrowUpRight className="size-4" /></Link>
                <a href="#live" className={`${pildora} text-white ring-1 ring-white/40 hover:bg-white/10`}>Ver cómo funciona</a>
              </div>
              <form action="/buscar" className="mt-10 flex max-w-xl items-center gap-2 rounded-full bg-white py-1.5 pl-5 pr-1.5 shadow-[0_24px_60px_-24px_rgba(0,0,0,0.5)]">
                <Search className="size-5 shrink-0 text-gris" />
                <input name="q" placeholder="¿Buscas algo? Tiendas, marcas o productos…" aria-label="Buscar en VendiGo" className="h-11 min-w-0 flex-1 bg-transparent text-[15px] text-tinta outline-none placeholder:text-gris" />
                <button className="h-11 rounded-full bg-coral px-5 text-sm font-bold text-white hover:brightness-95">Explorar</button>
              </form>
            </div>

            {/* Composición: foto + celular con una tienda */}
            <div className="relative mx-auto hidden h-[560px] w-full max-w-[600px] sm:block">
              <div className="absolute right-0 top-6 h-[480px] w-[86%] overflow-hidden rounded-t-[260px] rounded-b-[32px]">
                <Image src="/inicio/equipo.jpg" alt="Emprendedoras trabajando juntas en su negocio" fill priority sizes="(max-width: 1024px) 90vw, 520px" className="object-cover" />
              </div>
              <div className="absolute bottom-0 left-0 w-[250px] -rotate-[5deg] rounded-[38px] bg-[#0a2f33] p-2.5 shadow-[0_40px_80px_-30px_rgba(0,0,0,0.6)]">
                <div className="overflow-hidden rounded-[30px] bg-crema text-tinta">
                  <div className="mx-auto mt-2 h-5 w-24 rounded-full bg-[#0a2f33]" />
                  <div className="flex items-center justify-between px-4 pt-3">
                    <p className="font-display text-sm font-extrabold text-pino">Vendi<span className="text-coral">Go</span></p>
                    <span className="inline-flex items-center gap-1 rounded-full bg-coral px-2 py-0.5 text-[10px] font-bold text-white"><span className="size-1.5 animate-pulse rounded-full bg-white" /> EN VIVO</span>
                  </div>
                  <div className="mx-3 mt-3 flex items-center gap-2 rounded-xl bg-white px-3 py-2 text-[11px] text-gris ring-1 ring-linea"><Hash className="size-3.5" /> Código que dice en el live</div>
                  <div className="mx-3 mt-2 flex gap-2.5 rounded-2xl bg-white p-2 ring-1 ring-linea">
                    <div className="relative size-16 shrink-0 overflow-hidden rounded-xl"><Image src="/inicio/aretes.jpg" alt="" fill sizes="64px" className="object-cover" /><span className="absolute left-1 top-1 rounded bg-pino px-1 text-[10px] font-bold text-white">12</span></div>
                    <div className="min-w-0 text-[11px]">
                      <p className="font-bold leading-tight">Aretes de filigrana</p>
                      <p className="mt-0.5 font-display text-sm font-extrabold">S/ 36.00</p>
                      <p className="text-ok">Quedan 2</p>
                    </div>
                  </div>
                  <div className="mx-3 mt-2 flex gap-2.5 rounded-2xl bg-white p-2 opacity-60 ring-1 ring-linea">
                    <div className="relative size-16 shrink-0 overflow-hidden rounded-xl"><Image src="/inicio/vela.jpg" alt="" fill sizes="64px" className="object-cover" /><span className="absolute left-1 top-1 rounded bg-pino px-1 text-[10px] font-bold text-white">15</span></div>
                    <div className="min-w-0 text-[11px]">
                      <p className="font-bold leading-tight">Vela de almendras</p>
                      <p className="mt-0.5 font-display text-sm font-extrabold">S/ 35.00</p>
                      <p className="text-error">Agotado</p>
                    </div>
                  </div>
                  <div className="m-3 rounded-full bg-coral py-2.5 text-center text-xs font-bold text-white">Separar código 12</div>
                </div>
              </div>
              <div className="absolute right-2 top-28 rotate-[3deg] rounded-2xl bg-white px-4 py-3 text-tinta shadow-[0_20px_50px_-20px_rgba(0,0,0,0.45)]">
                <p className="flex items-center gap-1.5 text-sm font-bold"><Timer className="size-4 text-coral" /> Separado · 04:59</p>
                <p className="text-xs text-gris">Paga por Yape o Plin para confirmar</p>
              </div>
              <div className="absolute -bottom-2 right-6 -rotate-[2deg] rounded-xl bg-coral px-4 py-2.5 text-sm font-bold text-white shadow-lg">Ningún &ldquo;mío&rdquo; se pierde.</div>
            </div>
          </div>
        </section>

        {/* Franja de rubros */}
        <div className="overflow-hidden bg-coral py-3.5 text-white" aria-hidden>
          <div className="flex w-max animate-[desliza_38s_linear_infinite] gap-10 whitespace-nowrap text-sm font-bold uppercase tracking-[0.16em]">
            {[0, 1].map((n) => (
              <div key={n} className="flex gap-10">
                {Object.values(rubros).filter((r) => r !== "Otros").map((r) => (<span key={r + n}>{r} <span className="ml-10 opacity-60">✳</span></span>))}
              </div>
            ))}
          </div>
        </div>

        {/* Modo live */}
        <section id="live" className={`${contenedor} scroll-mt-24 py-20`}>
          <div className="grid gap-12 lg:grid-cols-[0.9fr_1.1fr] lg:items-center">
            <div>
              <p className={etiqueta}>Modo live</p>
              <h2 className={`${titulo} mt-3`}>Del &ldquo;mío&rdquo; en los comentarios <span className="font-serif font-medium italic">al pedido pagado.</span></h2>
              <p className="mt-4 max-w-[52ch] text-lg leading-relaxed text-gris">
                En un live todo pasa rápido: comentarios, &ldquo;mío&rdquo;, mensajes al WhatsApp, capturas de Yape. VendiGo ordena eso por ti mientras sigues vendiendo.
              </p>
              <div className="relative mt-8 aspect-[4/3] overflow-hidden rounded-[26px]">
                <Image src="/inicio/live.jpg" alt="Emprendedora vendiendo en vivo frente a su celular" fill sizes="(max-width: 1024px) 100vw, 45vw" className="object-cover" />
                <span className="absolute left-4 top-4 inline-flex items-center gap-1.5 rounded-full bg-coral px-3 py-1.5 text-xs font-bold text-white"><span className="size-2 animate-pulse rounded-full bg-white" /> EN VIVO</span>
              </div>
            </div>
            <ol className="grid gap-4 sm:grid-cols-2">
              {[
                [Radio, "Prende el Modo live", "Eliges qué productos entran y cuántos minutos hay para pagar: 3, 5, 10 o 15."],
                [Share2, "Comparte tu enlace", "Lo pones en tu live de TikTok, Facebook o Instagram. Tus clientas lo abren sin descargar nada."],
                [Hash, "Di el código", "\"Código 12, aretes de filigrana\". Escriben el código, ven el stock real y separan al instante."],
                [Timer, "Cobra en minutos", "Te pagan por Yape o Plin. Si no pagan a tiempo, el producto se libera solo para la siguiente."],
              ].map(([Icono, t, d], i) => {
                const I = Icono as typeof Radio;
                return (
                  <li key={t as string} className="rounded-[22px] bg-white p-6 ring-1 ring-linea">
                    <div className="flex items-center justify-between">
                      <span className="grid size-11 place-items-center rounded-full bg-pino-claro text-pino"><I className="size-5" /></span>
                      <span className="font-display text-3xl font-extrabold text-coral/80">{String(i + 1).padStart(2, "0")}</span>
                    </div>
                    <p className="mt-5 font-display text-lg font-bold">{t as string}</p>
                    <p className="mt-1.5 text-sm leading-relaxed text-gris">{d as string}</p>
                  </li>
                );
              })}
              <li className="rounded-[22px] bg-pino p-6 text-white sm:col-span-2">
                <p className="font-display text-lg font-bold">Tu tablero se actualiza solo</p>
                <p className="mt-1.5 text-sm leading-relaxed text-white/80">Ves quién separó, cuánto le queda para pagar y qué ya se vendió, sin contar comentarios a mano. Cada persona puede tener hasta 3 separaciones sin pagar, así nadie acapara el stock.</p>
              </li>
            </ol>
          </div>
        </section>

        {/* Tiendas reales */}
        <section id="tiendas" className={`${contenedor} scroll-mt-24 py-20`}>
          <div className="flex flex-wrap items-end justify-between gap-6">
            <div>
              <p className={etiqueta}>Pequeñas marcas, grandes hallazgos</p>
              <h2 className={`${titulo} mt-3`}>Tiendas con algo <span className="font-serif font-medium italic">especial.</span></h2>
              <p className="mt-3 max-w-[52ch] text-gris">Espacios creados por emprendedores. Cada tienda tiene su propio estilo, catálogo y manera de hacer las cosas.</p>
            </div>
            <Link href="/buscar" className={`${pildora} bg-tinta text-white hover:bg-pino`}>Ver todas las tiendas <ArrowUpRight className="size-4" /></Link>
          </div>
          {tiendas.length ? <Tiendas tiendas={tiendas} /> : <SinTiendas />}
        </section>

        {/* Categorías */}
        <section id="categorias" className="scroll-mt-24 bg-arena py-20">
          <div className={contenedor}>
            <p className={etiqueta}>Explora a tu manera</p>
            <h2 className={`${titulo} mt-3`}>¿Qué te gustaría <span className="font-serif font-medium italic">encontrar?</span></h2>
            <div className="mt-10 grid grid-cols-2 gap-3 sm:grid-cols-4 sm:gap-4">
              {CATEGORIAS.map(([id, foto]) => (
                <Link key={id} href={`/buscar?rubro=${id}`} className="group relative aspect-[4/3] overflow-hidden rounded-[22px] bg-white">
                  <Image src={foto} alt="" fill sizes="(max-width: 640px) 50vw, 25vw" className="object-cover transition duration-500 group-hover:scale-105" />
                  <div className="absolute inset-0 bg-gradient-to-t from-black/60 via-black/0" />
                  <span className="absolute bottom-3 left-4 font-display text-base font-bold text-white">{rubros[id]}</span>
                </Link>
              ))}
            </div>
          </div>
        </section>

        {/* Productos reales */}
        {productos.length > 0 && (
          <section className={`${contenedor} py-20`}>
            <p className={etiqueta}>Una selección para inspirarte</p>
            <h2 className={`${titulo} mt-3 mb-8`}>Lo que podrías <span className="font-serif font-medium italic">descubrir hoy.</span></h2>
            <ProductosConFiltro productos={productos} />
          </section>
        )}

        {/* Lo que ofrece VendiGo */}
        <section className="bg-pino py-20 text-white">
          <div className={contenedor}>
            <p className={etiqueta}>Más que un catálogo</p>
            <h2 className={`${titulo} mt-3`}>Todo lo que necesitas para <span className="font-serif font-medium italic text-[#cfe6e4]">conectar.</span></h2>
            <div className="mt-10 grid gap-4 lg:grid-cols-[1.35fr_1fr]">
              <Tarjeta n="01" t="Tu espacio" h="Tu tienda tiene su propio espacio." d="Presenta tu marca con logo, portada, colores e historia, y organiza tu catálogo como quieras." foto="/inicio/retrato.jpg" alta />
              <div className="grid gap-4">
                <Tarjeta n="02" t="Pago" h="Pagas directo a la tienda." d="Yape, Plin, transferencia o el link de tarjeta de la tienda. VendiGo no retiene tu dinero." foto="/inicio/hero_tienda.jpg" />
                <Tarjeta n="03" t="Seguimiento" h="Sigue cada paso de tu pedido." d="Aceptado, enviado, listo para recojo o entregado: te avisamos por SMS o correo." foto="/inicio/mochila.jpg" />
              </div>
              <div className="relative overflow-hidden rounded-[26px] bg-coral p-8 lg:col-span-2">
                <p className="text-xs font-bold uppercase tracking-[0.14em] text-white/85">✳ 04 / Descubrimiento</p>
                <h3 className="mt-3 max-w-[16ch] font-display text-[28px] font-extrabold leading-tight sm:text-[34px]">Un lugar para descubrir nuevas marcas.</h3>
                <p className="mt-3 max-w-[40ch] text-white/90">Busca por rubro, ciudad o forma de entrega y encuentra tiendas que no conocías.</p>
                <div className="absolute inset-y-0 right-0 hidden w-[44%] sm:block">
                  <Image src="/inicio/compras.jpg" alt="" fill sizes="45vw" className="object-cover" />
                  <div className="absolute inset-0 bg-gradient-to-r from-coral via-coral/10 to-transparent" />
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Cómo funciona */}
        <section id="como-funciona" className={`${contenedor} scroll-mt-24 py-20`}>
          <p className={etiqueta}>Así de sencillo</p>
          <h2 className={`${titulo} mt-3 mb-3`}>VendiGo se adapta a <span className="font-serif font-medium italic">tu camino.</span></h2>
          <p className="mb-8 text-gris">Dos formas de vivir la plataforma, una misma experiencia conectada.</p>
          <ComoFunciona />
        </section>

        {/* Confianza */}
        <section className="bg-[#0a2f33] py-20 text-white">
          <div className={contenedor}>
            <p className={etiqueta}>Una experiencia clara</p>
            <h2 className={`${titulo} mt-3`}>La confianza también es parte de <span className="font-serif font-medium italic text-[#cfe6e4]">comprar bien.</span></h2>
            <div className="mt-12 grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
              {[
                [ShieldCheck, "Tiendas verificadas", "Las tiendas pueden verificar su identidad con VendiGo y lo muestran con una insignia."],
                [Wallet, "Pagas a la tienda", "El dinero va directo a la tienda por el medio que elijas. Sin intermediarios."],
                [MessageCircleHeart, "Reclamos con respaldo", "Si algo sale mal, abres un reclamo y VendiGo media entre tú y la tienda."],
                [Camera, "Opiniones con fotos", "Solo opina quien compró, y puede mostrar cómo le llegó el producto."],
              ].map(([Icono, t, d]) => {
                const I = Icono as typeof ShieldCheck;
                return (
                  <div key={t as string} className="border-t border-white/15 pt-6">
                    <I className="size-6 text-coral" />
                    <p className="mt-4 font-display text-lg font-bold">{t as string}</p>
                    <p className="mt-1.5 text-sm leading-relaxed text-white/70">{d as string}</p>
                  </div>
                );
              })}
            </div>
          </div>
        </section>

        {/* Para vender */}
        <section id="vender" className={`${contenedor} scroll-mt-24 py-20`}>
          <div className="grid overflow-hidden rounded-[32px] bg-coral text-white lg:grid-cols-2">
            <div className="p-8 sm:p-12">
              <p className="text-xs font-bold uppercase tracking-[0.14em] text-white/85">Para quienes hacen que las ideas sucedan</p>
              <h2 className="mt-4 font-display text-[40px] font-extrabold leading-[1.02] tracking-[-0.035em] sm:text-[54px]">
                Tu emprendimiento merece <span className="font-serif font-medium italic">más espacio.</span>
              </h2>
              <ul className="mt-6 space-y-2.5 text-white/95">
                {["Vende en tus lives con el Modo live: separaciones con stock real y tiempo para pagar.", "Publica con una foto: la IA te sugiere nombre, descripción y colores.", "Recibe pedidos ordenados y cobra directo a tu Yape o Plin.", "Sin comisión por venta. Empiezas gratis."].map((x) => (
                  <li key={x} className="flex gap-2.5"><Store className="mt-0.5 size-5 shrink-0" /> {x}</li>
                ))}
              </ul>
              <Link href="/registro" className={`${pildora} mt-8 bg-tinta text-white hover:bg-[#0a2f33]`}>Quiero crear mi tienda <ArrowUpRight className="size-4" /></Link>
            </div>
            <div className="relative min-h-[320px]">
              <Image src="/inicio/emprendedora.jpg" alt="Emprendedora preparando los pedidos de su tienda" fill sizes="(max-width: 1024px) 100vw, 50vw" className="object-cover" />
            </div>
          </div>
        </section>

        {/* Planes reales */}
        {planes.length > 0 && <Planes planes={planes} paquete={paquete} />}

        {/* Preguntas */}
        <section className="bg-arena py-20">
          <div className={`${contenedor} grid gap-10 lg:grid-cols-[1fr_1.3fr]`}>
            <div>
              <p className={etiqueta}>¿Tienes preguntas?</p>
              <h2 className={`${titulo} mt-3`}>Te contamos cómo funciona.</h2>
              <p className="mt-3 text-gris">Lo esencial para comprar o abrir tu tienda.</p>
            </div>
            <Preguntas items={PREGUNTAS} />
          </div>
        </section>

        {/* Cierre */}
        <section className="bg-pino py-20 text-white">
          <div className={`${contenedor} flex flex-wrap items-end justify-between gap-8`}>
            <h2 className="font-display text-[40px] font-extrabold leading-[1.02] tracking-[-0.035em] sm:text-[58px]">
              Descubre algo nuevo.<br />O haz que <span className="text-coral">te descubran.</span>
            </h2>
            <div className="flex flex-col gap-3">
              <Link href="/buscar" className={`${pildora} justify-center bg-coral text-white hover:brightness-95`}>Explorar tiendas <ArrowUpRight className="size-4" /></Link>
              <Link href="/registro" className={`${pildora} justify-center ring-1 ring-white/40 hover:bg-white/10`}>Crear mi tienda <ArrowUpRight className="size-4" /></Link>
            </div>
          </div>
        </section>
      </main>

      <footer className="bg-[#0a2f33] text-white/75">
        <div className={`${contenedor} grid gap-10 py-14 sm:grid-cols-2 lg:grid-cols-[1.4fr_1fr_1fr_1fr]`}>
          <div>
            <div className="flex items-center gap-2.5">
              <Image src="/logo.png" alt="" width={40} height={40} className="rounded-full bg-white p-0.5" />
              <span className="font-display text-xl font-extrabold text-white">Vendi<span className="text-coral">Go</span></span>
            </div>
            <p className="mt-4 max-w-[36ch] text-sm leading-relaxed">Un espacio para descubrir tiendas, conectar con emprendedores y hacer que cada negocio tenga nuevas oportunidades.</p>
          </div>
          <Columna t="Descubre" l={[["Tiendas", "/buscar"], ["Categorías", "#categorias"], ["Cómo funciona", "#como-funciona"]]} />
          <Columna t="Vende" l={[["Crear mi tienda", "/registro"], ["Planes", "#planes"], ["Ingresar", "/ingresar"]]} />
          <Columna t="Información" l={[["Términos y condiciones", "/terminos"], ["Privacidad", "/privacidad"], ["Cambios y devoluciones", "/devoluciones"], ["Libro de Reclamaciones", "/libro-reclamaciones"]]} />
        </div>
        <div className={`${contenedor} flex flex-wrap justify-between gap-2 border-t border-white/10 py-6 text-xs`}>
          <span>© {new Date().getFullYear()} VendiGo. Hecho en Perú.</span>
          <span>Proyecto de Fin de Carrera · Tecsup</span>
        </div>
      </footer>
    </div>
  );
}

function Tiendas({ tiendas }: { tiendas: TiendaInicio[] }) {
  return (
    <div className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {tiendas.map((t) => {
        const portada = t.productos.find((p) => p.imagen_url)?.imagen_url;
        return (
          <Link key={t.id} href={`/t/${t.slug}`} className="group relative flex aspect-[3/4] flex-col justify-end overflow-hidden rounded-[26px] bg-pino text-white">
            {portada && <Image src={portada} alt="" fill sizes="(max-width: 640px) 100vw, 25vw" className="object-cover transition duration-500 group-hover:scale-105" unoptimized />}
            <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-black/10 to-transparent" />
            <div className="relative p-5">
              <p className="text-[11px] font-bold uppercase tracking-[0.12em] text-white/75">{rubros[t.rubro] ?? "Tienda"}{t.lugar ? ` · ${t.lugar}` : ""}</p>
              <p className="mt-1 font-display text-2xl font-extrabold">{t.nombre}</p>
              {t.descripcion && <p className="mt-1 line-clamp-2 text-sm text-white/85">{t.descripcion}</p>}
              <span className="mt-3 inline-flex items-center gap-1 rounded-full bg-white px-3 py-1.5 text-xs font-bold text-tinta">Visitar tienda <ArrowUpRight className="size-3.5" /></span>
            </div>
          </Link>
        );
      })}
    </div>
  );
}

function SinTiendas() {
  return (
    <div className="mt-10 grid overflow-hidden rounded-[26px] bg-white ring-1 ring-linea md:grid-cols-[1fr_1.1fr]">
      <div className="relative min-h-[260px]">
        <Image src="/inicio/sala.jpg" alt="" fill sizes="(max-width: 768px) 100vw, 45vw" className="object-cover" />
      </div>
      <div className="flex flex-col justify-center p-8 sm:p-12">
        <p className={etiqueta}>Las primeras tiendas</p>
        <p className="mt-3 font-display text-3xl font-extrabold leading-tight">Tu tienda puede ser la primera que vean aquí.</p>
        <p className="mt-3 text-gris">Estamos abriendo VendiGo a emprendedores de todo el Perú. Crea tu tienda gratis y aparece en esta portada.</p>
        <Link href="/registro" className={`${pildora} mt-6 w-fit bg-coral text-white hover:brightness-95`}>Crear mi tienda <ArrowUpRight className="size-4" /></Link>
      </div>
    </div>
  );
}

function Tarjeta({ n, t, h, d, foto, alta = false }: { n: string; t: string; h: string; d: string; foto: string; alta?: boolean }) {
  return (
    <div className={`relative overflow-hidden rounded-[26px] bg-white/[0.06] p-7 ring-1 ring-white/10 ${alta ? "min-h-[420px]" : "min-h-[200px]"}`}>
      <div className={`absolute inset-y-0 right-0 ${alta ? "w-[58%]" : "w-[40%]"}`}>
        <Image src={foto} alt="" fill sizes="35vw" className="object-cover" />
        <div className="absolute inset-0 bg-gradient-to-r from-pino via-pino/40 to-transparent" />
      </div>
      <div className="relative max-w-[60%]">
        <p className="text-xs font-bold uppercase tracking-[0.14em] text-coral">✳ {n} / {t}</p>
        <h3 className={`mt-3 font-display font-extrabold leading-tight ${alta ? "text-[30px] sm:text-[36px]" : "text-2xl"}`}>{h}</h3>
        <p className="mt-2 text-sm leading-relaxed text-white/75">{d}</p>
      </div>
    </div>
  );
}

function Planes({ planes, paquete }: { planes: PlanInicio[]; paquete: { ventas: number; precio: number } | null }) {
  const destacado = planes.length > 2 ? 1 : -1;
  const max = (n: number | null, u: string) => (n === null ? `${u} ilimitad${u.endsWith("s") ? "os" : "as"}` : `${n.toLocaleString("es-PE")} ${u}`);
  return (
    <section id="planes" className="scroll-mt-24 bg-white py-20">
      <div className={contenedor}>
        <p className={etiqueta}>Crece a tu ritmo</p>
        <h2 className={`${titulo} mt-3`}>Un plan para cada <span className="font-serif font-medium italic">etapa.</span></h2>
        <p className="mt-3 max-w-[56ch] text-gris">
          Sin comisión por venta. Cada plan trae un cupo de ventas al mes
          {paquete ? `; si llegas al límite, sumas +${paquete.ventas} ventas por ${soles(paquete.precio)}` : ""}. Tu primer plan de pago tiene el primer mes gratis.
        </p>
        <div className={`mt-10 grid gap-4 sm:grid-cols-2 ${planes.length >= 4 ? "lg:grid-cols-4" : "lg:grid-cols-3"}`}>
          {planes.map((p, i) => {
            const top = i === destacado;
            return (
              <div key={p.id} className={`flex flex-col rounded-[26px] p-7 ${top ? "bg-pino text-white shadow-suave lg:-translate-y-3" : "bg-crema ring-1 ring-linea"}`}>
                <p className="font-display text-xl font-extrabold">{p.nombre}{top && <span className="ml-2 rounded-full bg-coral px-2.5 py-1 align-middle text-[11px] text-white">Más elegido</span>}</p>
                <p className="mt-4 font-display text-[42px] font-extrabold tracking-tight">
                  {p.precio_centimos ? soles(p.precio_centimos).replace(".00", "") : "S/ 0"}
                  <span className={`text-base font-semibold ${top ? "text-white/70" : "text-gris"}`}> /mes</span>
                </p>
                <ul className={`mt-5 flex-1 space-y-2.5 border-t pt-5 text-sm ${top ? "border-white/15 text-white/90" : "border-linea"}`}>
                  <li>✓ {max(p.ventas_mes, "ventas")} al mes</li>
                  <li>✓ {max(p.productos_max, "productos")}</li>
                  <li>✓ {p.creditos_ia.toLocaleString("es-PE")} créditos de IA al mes</li>
                  <li>✓ Pedidos con seguimiento</li>
                </ul>
                <Link href="/registro" className={`${pildora} mt-7 justify-center ${top ? "bg-coral text-white" : "bg-tinta text-white hover:bg-pino"}`}>
                  {p.precio_centimos ? `Elegir ${p.nombre}` : "Empezar gratis"} <ArrowUpRight className="size-4" />
                </Link>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
}

function Columna({ t, l }: { t: string; l: [string, string][] }) {
  return (
    <div>
      <p className="text-xs font-bold uppercase tracking-[0.14em] text-white">{t}</p>
      <ul className="mt-4 space-y-2.5 text-sm">
        {l.map(([n, h]) => (<li key={n}><Link href={h} className="hover:text-white">{n}</Link></li>))}
      </ul>
    </div>
  );
}
