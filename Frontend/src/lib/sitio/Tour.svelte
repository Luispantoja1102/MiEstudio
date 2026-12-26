<script>
  // El producto por dentro con capturas reales del negocio de demostración (static/img/panel, se regeneran con el panel).
  // Una pestaña por tarea del día; en celular se muestra la captura de celular.
  const partes = [
    { id: 'agenda', nombre: 'La agenda', texto: 'Una columna por persona. Tocas un hueco y agendas; si algo choca, Barbella no te deja.' },
    { id: 'reserva', nombre: 'La reserva', texto: 'Lo que ve tu cliente desde tu enlace: elige servicio, persona y hora, sin crear cuenta.' },
    { id: 'cobro', nombre: 'El cobro', texto: 'Servicios, productos y paquetes en el mismo ticket, con efectivo, tarjeta, transferencia o mixto.' },
    { id: 'cliente', nombre: 'El cliente', texto: 'Qué se hace, con quién, cada cuánto viene y lo que hay que recordar de su cabello o su piel.' },
    { id: 'numeros', nombre: 'Los números', texto: 'Cuánto vendiste, quién lo vendió y qué horas del día se te quedan vacías.' }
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

<section id="funciones" class="tour" aria-labelledby="t-tour">
  <div class="envoltura">
    <h2 id="t-tour" class="titulo">El día completo, en la misma pantalla.</h2>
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
  .tour { padding: clamp(80px, 11vw, 160px) 0; background: var(--bermellon); color: #fff; overflow-x: clip; }
  .titulo { max-width: 13ch; }
  .tabs { display: flex; gap: 4px clamp(20px, 3vw, 40px); margin-top: 48px; overflow-x: auto; scrollbar-width: none; }
  .tabs button { flex: none; min-height: 48px; padding: 0; border: 0; background: none; color: rgb(255 255 255 / 0.68); font: inherit; font-size: clamp(1.125rem, 1.8vw, 1.5rem); font-weight: 500; letter-spacing: -0.025em; cursor: pointer; text-decoration: underline transparent 2px; text-underline-offset: 8px; transition: color 200ms var(--ease), text-decoration-color 200ms var(--ease); }
  .tabs button:hover { color: #fff; }
  .tabs button[aria-selected='true'] { color: #fff; text-decoration-color: #e7a2ad; }
  .tabs button:focus-visible { outline: 2px solid #fff; outline-offset: -2px; border-radius: 6px; }
  .texto { min-height: 3.2em; margin: 20px 0 32px; max-width: 56ch; font-size: 1.125rem; color: rgb(255 255 255 / 0.88); text-wrap: pretty; }
  .pantalla { position: relative; aspect-ratio: 16 / 10; border-radius: 16px; overflow: clip; background: #f4f4f6; box-shadow: 0 48px 96px -32px rgb(40 6 14 / 0.75); }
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
