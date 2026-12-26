<script>
  // El producto por dentro con capturas reales del negocio de demostración (static/img/panel, se regeneran con el panel).
  // Una pestaña por tarea del día; en celular se muestra la captura de celular.
  const partes = [
    { id: 'agenda', nombre: 'La agenda', texto: 'Una columna por persona. Se agenda desde cualquier hueco libre y el sistema impide que dos citas se encimen.' },
    { id: 'reserva', nombre: 'La reserva', texto: 'Lo que ven tus clientes: eligen servicio, persona y hora desde tu enlace, sin crear cuenta.' },
    { id: 'cobro', nombre: 'El cobro', texto: 'Servicios, productos y paquetes en el mismo ticket, con efectivo, tarjeta, transferencia o mixto.' },
    { id: 'cliente', nombre: 'El cliente', texto: 'Datos de contacto, historial, paquetes y notas de cada servicio en una ficha.' },
    { id: 'numeros', nombre: 'Los números', texto: 'Ventas por día, por persona y por método de pago, con la ocupación de la agenda.' }
  ];
  let actual = $state(0);
  // flechas del teclado entre pestañas (patrón de pestañas accesibles)
  function teclas(e) {
    const n = partes.length;
    const i = { ArrowRight: (actual + 1) % n, ArrowLeft: (actual - 1 + n) % n, Home: 0, End: n - 1 }[e.key];
    if (i === undefined) return;
    e.preventDefault();
    actual = i;
    document.getElementById(`tab-${partes[i].id}`)?.focus();
  }
</script>

<section id="funciones" class="tour sobre-blanco" aria-labelledby="t-tour">
  <div class="envoltura">
    <h2 id="t-tour" class="titulo">Todo el negocio en una sola herramienta.</h2>
    <div class="tabs" role="tablist" aria-label="Partes de Barbella">
      {#each partes as p, i}
        <button type="button" role="tab" id="tab-{p.id}" aria-selected={actual === i} aria-controls="panel-tour" tabindex={actual === i ? 0 : -1} onclick={() => (actual = i)} onkeydown={teclas}>{p.nombre}</button>
      {/each}
    </div>
    <div id="panel-tour" role="tabpanel" aria-labelledby="tab-{partes[actual].id}">
      <p class="texto">{partes[actual].texto}</p>
      <div class="pantalla">
        {#each partes as p, i}
          <picture class:on={actual === i} aria-hidden={actual !== i}>
            <source media="(max-width: 700px)" srcset="/img/panel/{p.id}-m.jpg" />
            <img src="/img/panel/{p.id}.jpg" alt="Pantalla de Barbella: {p.nombre.toLowerCase()}" width="2000" height="1250" loading="lazy" decoding="async" />
          </picture>
        {/each}
      </div>
    </div>
  </div>
</section>

<style>
  .tour { padding: clamp(80px, 11vw, 160px) 0; overflow-x: clip; }
  .titulo { max-width: 15ch; }
  .tabs { display: flex; gap: 4px; margin-top: 40px; overflow-x: auto; scrollbar-width: none; }
  .tabs button { flex: none; min-height: 48px; padding: 0 18px; border: 0; border-radius: 12px; background: none; color: var(--tinta-suave); font: inherit; font-size: 1.125rem; font-weight: 600; cursor: pointer; transition: background-color 200ms var(--ease), color 200ms var(--ease); }
  .tabs button:first-child { margin-left: -18px; }
  .tabs button:first-child[aria-selected='true'] { margin-left: 0; }
  .tabs button:hover { color: var(--tinta); }
  .tabs button[aria-selected='true'] { background: var(--activo); color: #00312c; }
  .tabs button:focus-visible { outline-offset: -3px; }
  .texto { min-height: 3.2em; margin: 20px 0 28px; max-width: 58ch; font-size: 1.1875rem; line-height: 1.5; text-wrap: pretty; }
  .pantalla { position: relative; aspect-ratio: 16 / 10; border-radius: 16px; overflow: clip; background: #eef8f6; box-shadow: 0 40px 88px -32px rgb(0 49 44 / 0.6), 0 2px 8px rgb(0 49 44 / 0.12); }
  picture { position: absolute; inset: 0; opacity: 0; transform: translateY(16px); transition: opacity 350ms var(--ease), transform 500ms var(--ease); }
  picture.on { opacity: 1; transform: none; }
  img { display: block; width: 100%; height: 100%; object-fit: cover; object-position: top left; }
  @supports (animation-timeline: view()) {
    @media (prefers-reduced-motion: no-preference) { .pantalla { animation: acercar linear both; animation-timeline: view(); animation-range: entry 0% cover 40%; } }
  }
  @keyframes acercar { from { transform: perspective(1400px) rotateX(14deg) scale(0.9) translateY(60px); } to { transform: none; } }
  @media (min-width: 1100px) { .pantalla { margin-right: calc(-1 * clamp(0px, (100vw - 1200px) / 2.6, 160px)); } }
  @media (max-width: 700px) { .pantalla { aspect-ratio: 390 / 720; max-width: 420px; } }
</style>
