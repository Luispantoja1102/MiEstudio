<script>
  import { onMount } from 'svelte';
  import { revelar } from './revelar.js';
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
  const filas = (p) => [
    [true, 'Agenda y reserva en línea'],
    [true, p.max_staff === null ? 'Equipo sin límite' : p.max_staff === 1 ? '1 persona' : `Hasta ${p.max_staff} personas`],
    [true, p.max_branches === 1 ? '1 sucursal' : `Hasta ${p.max_branches} sucursales`],
    [p.pos, 'Caja, ventas, paquetes e inventario'],
    [p.pos, 'Comisiones y reportes'],
    [p.deposits, 'Anticipo por transferencia, con comprobante'],
    [p.deposits_mp, 'Anticipo con Mercado Pago'],
    [p.terminal, 'Cobro con terminal Mercado Pago'],
    [true, `Soporte ${p.support}`]
  ];
  const fuerte = (p) => p.id === 'crecimiento';
</script>

<section id="precios" class="precios" aria-labelledby="t-precios">
  <div class="envoltura">
    <div class="cab" use:revelar>
      <div>
        <p class="rotulo">Precios</p>
        <h2 id="t-precios" class="titulo">Un precio en pesos, sin sorpresas.</h2>
        <p class="entrada">Prueba 14 días con todo incluido, sin tarjeta. Después eliges el plan que va con el tamaño de tu local y lo cambias cuando quieras.</p>
      </div>
      <div class="periodo" role="group" aria-label="Periodo de pago">
        <button type="button" aria-pressed={!anual} class:on={!anual} onclick={() => (anual = false)}>Mensual</button>
        <button type="button" aria-pressed={anual} class:on={anual} onclick={() => (anual = true)}>Anual <span>2 meses gratis</span></button>
      </div>
    </div>

    <div class="planes" use:revelar={{ retraso: 100 }}>
      {#each plans as p (p.id)}
        <article class="plan" class:fuerte={fuerte(p)} aria-label="Plan {p.name}">
          {#if fuerte(p)}<span class="marca">Recomendado para salones con equipo</span>{/if}
          <h3>{p.name}</h3>
          <p class="desc">{p.description}</p>
          <p class="precio">
            <b>{money(anual ? Math.round(p.price_year / 12) : p.price_month)}</b><span>/mes</span>
          </p>
          <p class="nota">{anual ? `${money(p.price_year)} al año` : `o ${money(p.price_year)} al año`}</p>
          <ul>
            {#each filas(p) as [si, t]}
              <li class:no={!si}><span class="sr">{si ? 'Incluye' : 'No incluye'}:</span>{t}</li>
            {/each}
          </ul>
          <a class={fuerte(p) ? 'btn' : 'btn btn-linea'} href={`/registro?plan=${p.id}`}>Probar 14 días gratis</a>
        </article>
      {/each}
    </div>
  </div>
</section>

<style>
  .precios { padding: clamp(64px, 9vw, 120px) 0; }
  .cab { display: flex; flex-wrap: wrap; align-items: flex-end; justify-content: space-between; gap: 24px; }
  .cab > div:first-child { max-width: 680px; }
  .periodo { display: inline-flex; gap: 4px; padding: 4px; border-radius: 12px; background: var(--surface-2); }
  .periodo button { display: inline-flex; align-items: center; gap: 8px; min-height: 44px; padding: 0 16px; border: 0; border-radius: 8px; background: transparent; color: var(--tinta-suave); font: inherit; font-size: 0.875rem; font-weight: 600; cursor: pointer; transition: background-color 300ms var(--ease), color 300ms var(--ease); }
  .periodo button.on { background: var(--carta); color: var(--tinta); box-shadow: 0 1px 2px rgb(var(--ink-rgb) / 0.1); }
  .periodo span { font-size: 0.75rem; color: var(--salvia); }

  .planes { margin-top: 48px; display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); border-radius: 20px; background: var(--carta); box-shadow: 0 0 0 1px var(--border); overflow: hidden; }
  .plan { position: relative; display: grid; grid-template-rows: auto auto auto auto 1fr auto; padding: 40px 24px 24px; }
  .plan + .plan { box-shadow: inset 1px 0 0 var(--border); }
  .plan.fuerte { background: var(--rubor); box-shadow: inset 0 3px 0 var(--bermellon); }
  .marca { position: absolute; top: 14px; left: 24px; right: 24px; font-size: 0.75rem; font-weight: 600; color: var(--bermellon); }
  h3 { margin: 0; font-family: var(--display); font-stretch: var(--ancho); font-size: 1.5rem; letter-spacing: -0.015em; }
  .desc { margin: 8px 0 0; min-height: 3em; font-size: 0.875rem; line-height: 1.5; color: var(--tinta-suave); }
  .precio { margin: 24px 0 0; display: flex; align-items: baseline; gap: 4px; }
  .precio b { font-family: var(--display); font-stretch: var(--ancho); font-size: 2.25rem; line-height: 1; letter-spacing: -0.02em; font-variant-numeric: tabular-nums; }
  .precio span { color: var(--tinta-suave); }
  .nota { margin: 6px 0 0; font-size: 0.8125rem; color: var(--tinta-suave); }
  ul { list-style: none; margin: 24px 0; padding: 0; display: grid; gap: 10px; align-content: start; font-size: 0.875rem; }
  li { position: relative; padding-left: 22px; line-height: 1.4; }
  li::before { content: ''; position: absolute; left: 0; top: 0.45em; width: 12px; height: 7px; border-left: 2px solid var(--salvia); border-bottom: 2px solid var(--salvia); transform: rotate(-45deg) translate(1px, -1px); }
  li.no { color: rgb(var(--ink-rgb) / 0.4); }
  li.no::before { width: 10px; height: 0; border-left: 0; border-bottom: 2px solid rgb(var(--ink-rgb) / 0.3); transform: none; top: 0.65em; }
  .plan :global(.btn) { width: 100%; min-height: 48px; }
  @media (max-width: 1060px) {
    .planes { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .plan:nth-child(3) { box-shadow: inset 0 1px 0 var(--border); }
    .plan:nth-child(4) { box-shadow: inset 1px 0 0 var(--border), inset 0 1px 0 var(--border); }
    .plan.fuerte { box-shadow: inset 0 3px 0 var(--bermellon); }
  }
  @media (max-width: 620px) {
    .planes { grid-template-columns: 1fr; }
    .plan + .plan, .plan:nth-child(3), .plan:nth-child(4) { box-shadow: inset 0 1px 0 var(--border); }
    .desc { min-height: 0; }
  }
</style>
