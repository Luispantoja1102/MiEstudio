<script>
  import { onMount } from 'svelte';
  // Portada: el rótulo al centro y el día impreso sobre el color, dos citas a cada lado.
  // Al aparecer, el reverso blanco pasa de la primera cita a la que sigue, una sola vez: así se lee la agenda de Barbella.
  const citas = [
    ['10:00', 'Adrián Ruiz', 'Corte y barba con Lalo'],
    ['11:30', 'Paola Medina', 'Uñas en gel con Sofi'],
    ['13:00', 'Jorge Jiménez', 'Degradado con Chuy'],
    ['14:15', 'Mariela Ortiz', 'Lifting de pestañas con Dani']
  ];
  let raiz;
  let sigue = $state(1);
  onMount(() => {
    if (matchMedia('(prefers-reduced-motion: reduce)').matches || !('IntersectionObserver' in window)) return;
    let t;
    sigue = 0;
    const io = new IntersectionObserver(([e]) => e.isIntersecting && (io.disconnect(), (t = setTimeout(() => (sigue = 1), 1100))), { threshold: 0.4 });
    io.observe(raiz);
    return () => (io.disconnect(), clearTimeout(t));
  });
</script>

{#snippet lado(desde)}
  <ul>
    {#each citas.slice(desde, desde + 2) as [h, n, q], k}
      <li class:sigue={sigue === desde + k}><b>{h}</b><strong>{n}</strong><span>{q}</span></li>
    {/each}
  </ul>
{/snippet}

<section class="orden" aria-labelledby="t-orden" bind:this={raiz}>
  {@render lado(0)}
  <div class="centro">
    <h1 id="t-orden" class="letra"><span>Todo</span> <span>en orden</span></h1>
    <p>Agenda, reservas en línea, anticipos y caja para barberías, estéticas, uñas, pestañas y spas.</p>
    <a class="btn" href="/registro">Probar 14 días gratis</a>
    <small>Sin tarjeta. Cancelas cuando quieras.</small>
  </div>
  {@render lado(2)}
  <p class="ejemplo">Agenda de ejemplo</p>
</section>

<style>
  .orden { position: relative; display: grid; grid-template-columns: minmax(220px, 300px) minmax(0, 1fr) minmax(220px, 300px); gap: 24px; align-items: center; max-width: 1800px; min-height: 100svh; margin: 0 auto; padding: clamp(96px, 13vh, 144px) clamp(16px, 3.4vw, 48px) 72px; }
  .centro { container-type: inline-size; text-align: center; }
  /* el rótulo mide lo que mide su columna: nunca toca las citas */
  .centro .letra.letra { font-size: min(24.5cqi, 15rem, 25svh); margin-bottom: 0.26em; }
  .centro p { margin: 0 auto 28px; max-width: 34ch; font-size: clamp(1.125rem, 1.6vw, 1.375rem); font-weight: 600; line-height: 1.4; text-wrap: balance; }
  small { display: block; margin-top: 14px; font-size: 0.9375rem; font-weight: 500; }
  ul { list-style: none; margin: 0; padding: 0; display: grid; gap: 16px; }
  li { padding: 22px 22px 24px; border-top: 3px solid var(--tinta); font-size: 1rem; line-height: 1.4; transition: background-color 500ms var(--ease), border-radius 500ms var(--ease), color 500ms var(--ease), border-color 500ms var(--ease); }
  li b { display: block; font-size: clamp(2.25rem, 3.1vw, 2.75rem); font-weight: 700; line-height: 1.05; letter-spacing: -0.035em; font-variant-numeric: tabular-nums; }
  li strong { display: block; margin-top: 8px; font-size: 1.25rem; font-weight: 700; }
  li.sigue { background: var(--activo); color: var(--activo-tx); border-color: var(--activo); border-radius: 18px; }
  .ejemplo { position: absolute; left: clamp(16px, 3.4vw, 48px); bottom: 24px; }
  @media (max-width: 1000px) {
    .orden { min-height: 0; align-items: start; grid-template-columns: 1fr 1fr; gap: 16px; }
    .centro { grid-column: 1 / -1; order: -1; margin-bottom: 40px; }
    .centro .letra.letra { font-size: min(24.5cqi, 13rem); }
  }
  @media (max-width: 520px) { li { padding: 16px 14px 18px; font-size: 0.9375rem; } li strong { font-size: 1.0625rem; } li b { font-size: 1.875rem; } }
</style>
