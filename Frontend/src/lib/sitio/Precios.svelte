<script>
  import { onMount } from 'svelte';
  // La fuente es GET /api/plans (la plataforma puede cambiarlos). Este respaldo solo se usa si el catálogo no carga.
  let plans = $state([
    { id: 'individual', name: 'Individual', description: 'Para quien trabaja solo: agenda, citas y anticipo por transferencia', price_month: 150, price_year: 1500, max_staff: 1, max_branches: 1, pos: false, deposits: true, deposits_mp: false, terminal: false, support: 'por correo' },
    { id: 'basico', name: 'Básico', description: 'Agenda y citas, con anticipo por transferencia', price_month: 350, price_year: 3500, max_staff: 2, max_branches: 1, pos: false, deposits: true, deposits_mp: false, terminal: false, support: 'por correo' },
    { id: 'crecimiento', name: 'Crecimiento', description: 'Todo incluido: citas, caja, ventas, anticipos y más', price_month: 700, price_year: 7000, max_staff: 6, max_branches: 1, pos: true, deposits: true, deposits_mp: true, terminal: true, support: 'prioritario' },
    { id: 'pro', name: 'Pro', description: 'Todo, con varias sucursales y equipos grandes', price_month: 1200, price_year: 12000, max_staff: null, max_branches: 10, pos: true, deposits: true, deposits_mp: true, terminal: true, support: 'dedicado' }
  ]);
  let anual = $state(false);
  onMount(async () => {
    try {
      const r = await fetch('/api/plans');
      if (r.ok) {
        const d = await r.json();
        if (Array.isArray(d) && d.length) plans = d;
      }
    } catch {
      /* se queda el respaldo */
    }
  });
  const money = (n) => n.toLocaleString('es-MX', { style: 'currency', currency: 'MXN', maximumFractionDigits: 0 });
  // solo lo que cambia entre planes; lo demás está en «Todo lo que incluye»
  const gente = (p) => (p.max_staff === null ? 'Equipo sin límite' : p.max_staff === 1 ? '1 persona' : `Hasta ${p.max_staff} personas`);
  const locales = (p) => (p.max_branches === 1 ? '1 sucursal' : `Hasta ${p.max_branches} sucursales`);
  const trae = (p) => (p.pos ? 'Agenda, reservas, caja, inventario, comisiones y reportes' : 'Agenda, reservas en línea y recordatorios');
  const anticipo = (p) => (p.deposits_mp ? 'Anticipo por Mercado Pago o transferencia' : p.deposits ? 'Anticipo por transferencia' : 'Sin anticipos');
  const fuerte = (p) => p.id === 'crecimiento';
</script>

<section id="precios" class="precios sobre-blanco" aria-labelledby="t-precios">
  <div class="envoltura">
    <div class="cab">
      <h2 id="t-precios" class="titulo">Un plan para cada tamaño de negocio.</h2>
      <div class="periodo" role="group" aria-label="Periodo de pago">
        <button type="button" aria-pressed={!anual} class:on={!anual} onclick={() => (anual = false)}>Mensual</button>
        <button type="button" aria-pressed={anual} class:on={anual} onclick={() => (anual = true)}>Anual, 2 meses gratis</button>
      </div>
    </div>

    <ul class="planes">
      {#each plans as p (p.id)}
        <li class:fuerte={fuerte(p)}>
          <div class="nom"><h3>{p.name}</h3><p>{gente(p)}, {locales(p).toLowerCase()}</p></div>
          <p class="trae">{trae(p)}<span>{anticipo(p)}</span></p>
          <p class="precio"><b>{money(anual ? Math.round(p.price_year / 12) : p.price_month)}</b> al mes<span>{anual ? `${money(p.price_year)} al año` : `o ${money(p.price_year)} al año`}</span></p>
          <a class="btn" class:btn-linea={!fuerte(p)} href={`/registro?plan=${p.id}`}>Probar {p.name}</a>
        </li>
      {/each}
    </ul>
    <p class="nota">Todos empiezan con 14 días gratis y sin tarjeta. Precios en pesos mexicanos. Cambias o cancelas cuando quieras.</p>
  </div>
</section>

<style>
  .precios { padding: clamp(80px, 11vw, 160px) 0; }
  .cab { display: flex; flex-wrap: wrap; align-items: flex-end; justify-content: space-between; gap: 32px; }
  .titulo { max-width: 15ch; }
  .periodo { display: inline-flex; gap: 4px; padding: 4px; border-radius: 12px; background: rgb(var(--ink-rgb) / 0.07); }
  .periodo button { min-height: 44px; padding: 0 16px; border: 0; border-radius: 8px; background: transparent; color: var(--tinta-suave); font: inherit; font-size: 0.9375rem; font-weight: 500; cursor: pointer; transition: background-color 200ms var(--ease), color 200ms var(--ease); }
  .periodo button.on { background: var(--activo); color: #00312c; font-weight: 700; }

  /* un renglón por plan: se comparan de arriba a abajo; el recomendado es el único con fondo */
  .planes { list-style: none; margin: 56px 0 0; padding: 0; }
  li { display: grid; grid-template-columns: minmax(0, 1.1fr) minmax(0, 1.5fr) minmax(0, 0.9fr) 176px; gap: 12px 32px; align-items: center; padding: 28px 0; border-top: 1px solid rgb(var(--ink-rgb) / 0.16); }
  li p { margin: 0; line-height: 1.45; }
  h3 { margin: 0; font-size: 1.75rem; font-weight: 800; line-height: 1.15; letter-spacing: -0.035em; }
  .nom p, .trae span, .precio, .precio span { color: var(--tinta-suave); }
  .trae span, .precio span { display: block; font-size: 0.9375rem; }
  .precio { font-variant-numeric: tabular-nums; }
  .precio b { font-size: 1.75rem; font-weight: 600; letter-spacing: -0.035em; color: var(--tinta); }
  .planes .btn { width: 100%; padding: 0 12px; white-space: nowrap; }
  li.fuerte { margin: 0 -32px; padding: 40px 32px; border: 0; border-radius: 16px; background: #12bfae; color: #00312c; --tinta: #00312c; --tinta-suave: #00453e; --bermellon: #00312c; --bermellon-osc: #00524a; --btn-tx: #fff; }
  li.fuerte + li { border-top: 0; }
  li.fuerte h3, li.fuerte .precio b { font-size: 2.25rem; }
  .nota { margin: 32px 0 0; max-width: 70ch; font-size: 0.9375rem; color: var(--tinta-suave); }
  @media (max-width: 1280px) { li.fuerte { margin: 0 -16px; padding: 32px 16px; } }
  @media (max-width: 960px) {
    li { grid-template-columns: minmax(0, 1fr) auto; }
    .trae { grid-column: 1 / -1; order: 3; }
    .precio { text-align: right; }
    .planes .btn { grid-column: 1 / -1; order: 4; margin-top: 8px; }
  }
  @media (max-width: 520px) { li { grid-template-columns: minmax(0, 1fr); } .precio { text-align: left; } }
</style>
