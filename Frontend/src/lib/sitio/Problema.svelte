<script>
  import { onMount } from 'svelte';
  // El problema se muestra, no se explica: el chat de medianoche de cualquier local y, encima, la misma cita ya resuelta por Barbella.
  // Los mensajes entran uno por uno cuando la escena aparece en pantalla.
  const chat = [
    ['c', '23:41', 'Hola buenas noches, ¿tienes espacio mañana para corte y barba?'],
    ['c', '23:42', '¿Como a las 5 o 6?'],
    ['y', '23:58', 'Déjame checar y te confirmo'],
    ['c', '09:12', '¿Siempre sí?'],
    ['c', '11:30', 'Ya mejor voy a otro lado, gracias']
  ];
  const pares = [
    ['Te dejan plantado y pierdes la hora', 'Pides anticipo al reservar y le llega su recordatorio por WhatsApp'],
    ['En la noche la caja no cuadra', 'El corte compara lo que contaste con lo que debe haber'],
    ['Sacas las comisiones con calculadora', 'Se calculan solas en cada cobro']
  ];
  let escena;
  let ve = $state(false);
  onMount(() => {
    if (matchMedia('(prefers-reduced-motion: reduce)').matches || !('IntersectionObserver' in window)) return void (ve = true);
    const io = new IntersectionObserver(([e]) => e.isIntersecting && ((ve = true), io.disconnect()), { threshold: 0.35 });
    io.observe(escena);
    return () => io.disconnect();
  });
</script>

<section class="problema" aria-labelledby="t-problema">
  <div class="envoltura">
    <div class="arriba">
      <h2 id="t-problema" class="titulo">Si hoy agendas por WhatsApp, esta plática ya la tuviste.</h2>

      <figure class="escena" class:ve bind:this={escena}>
        <ol class="chat" aria-label="Conversación de ejemplo por WhatsApp">
          {#each chat as [de, hora, texto], i}<li class={de} style="--i: {i}"><p>{texto}</p><time>{hora}</time></li>{/each}
        </ol>
        <div class="cita" style="--i: {chat.length + 1}">
          <p class="de">Reserva en línea, 23:43</p>
          <p class="que">Corte y barba con Marco</p>
          <p class="cuando">Mañana, 17:30</p>
          <p class="pie">Anticipo pagado: $100. Recordatorio programado.</p>
        </div>
        <figcaption class="ejemplo">Ejemplo ilustrativo</figcaption>
      </figure>
    </div>

    <dl class="pares">
      {#each pares as [antes, ahora]}<div><dt>{antes}</dt><dd>{ahora}</dd></div>{/each}
    </dl>
  </div>
</section>

<style>
  .problema { padding: clamp(80px, 11vw, 160px) 0 clamp(64px, 8vw, 112px); }
  .arriba { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); gap: 48px clamp(40px, 7vw, 112px); align-items: center; }
  .arriba .titulo { font-size: clamp(2.25rem, 4.6vw, 4rem); }

  .escena { position: relative; margin: 0; padding-bottom: 56px; }
  .chat { list-style: none; margin: 0; padding: 0 64px 0 0; display: grid; gap: 8px; }
  li { display: grid; justify-items: start; gap: 2px; max-width: 82%; opacity: 0; transform: translateY(12px); }
  li p { margin: 0; padding: 10px 16px; border-radius: 18px 18px 18px 4px; background: var(--carta); line-height: 1.45; }
  li time { padding-left: 16px; font-size: 0.75rem; color: var(--tinta-suave); font-variant-numeric: tabular-nums; }
  li.y { justify-self: end; justify-items: end; }
  li.y p { border-radius: 18px 18px 4px 18px; background: #dcf3e2; }
  li.y time { padding: 0 16px 0 0; }
  .cita { position: absolute; right: 0; bottom: 24px; width: min(320px, 78%); padding: 24px; border-radius: 16px; background: var(--bermellon); color: #fff; box-shadow: 0 32px 64px -24px rgb(90 20 34 / 0.6); opacity: 0; transform: translateY(40px) rotate(3deg); }
  .cita p { margin: 0; }
  .de { font-size: 0.875rem; color: rgb(255 255 255 / 0.8); }
  .que { margin-top: 16px !important; font-weight: 500; }
  .cuando { font-size: 1.875rem; font-weight: 600; line-height: 1.15; letter-spacing: -0.035em; font-variant-numeric: tabular-nums; }
  .pie { margin-top: 16px !important; font-size: 0.875rem; line-height: 1.45; color: rgb(255 255 255 / 0.85); }
  .escena .ejemplo { position: absolute; left: 0; bottom: 0; }
  .ve li, .ve .cita { opacity: 1; transform: none; transition: opacity 500ms var(--ease) calc(var(--i) * 260ms), transform 700ms var(--ease) calc(var(--i) * 260ms); }
  .ve .cita { transform: rotate(-1.5deg); }

  /* el dolor y su respuesta como dos renglones de un mismo registro, sin cajas ni palomitas */
  .pares { margin: clamp(56px, 8vw, 104px) 0 0; border-top: 1px solid var(--tinta); }
  .pares div { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); gap: 4px clamp(40px, 7vw, 112px); padding: 20px 0; border-bottom: 1px solid var(--linea); align-items: baseline; }
  dt { color: var(--tinta-suave); }
  dd { margin: 0; font-size: 1.25rem; font-weight: 500; letter-spacing: -0.02em; line-height: 1.35; text-wrap: balance; }
  @media (max-width: 860px) { .arriba, .pares div { grid-template-columns: minmax(0, 1fr); } .chat { padding-right: 0; } .escena { padding-bottom: 150px; } dd { font-size: 1.125rem; } }
  @media (prefers-reduced-motion: reduce) { li, .cita { opacity: 1; transform: none; } }
</style>
