<script>
  import { revelar } from './revelar.js';
  const pasos = [
    { t: 'Da de alta tu local', d: 'Un asistente te pide tus servicios con duración y precio, tus horarios y tu equipo.', muestra: [['Corte de cabello', '40 min', '$220'], ['Corte y barba', '45 min', '$270'], ['Manicura gel', '1 h 30', '$380']] },
    { t: 'Comparte tu enlace', d: 'Ponlo en Instagram, WhatsApp o Google. Tus clientes reservan solos y tú decides si piden anticipo.', enlace: 'barbella.mx/ebano' },
    { t: 'Cobra y mira tus números', d: 'Cobras desde la cita, la caja se cuadra al cierre y ves cuánto vendió cada quien.', total: '$4,870' }
  ];
</script>

<section id="como" class="pasos" aria-labelledby="t-pasos">
  <div class="envoltura">
    <header use:revelar>
      <p class="rotulo">Cómo empiezas</p>
      <h2 id="t-pasos" class="titulo">Lo configuras en una tarde, sin instalar nada.</h2>
    </header>
    <ol>
      {#each pasos as p, i}
        <li class="tarjeta {i === 0 ? 'sd-baja' : i === 2 ? 'sd-sube' : ''}" use:revelar={{ retraso: i * 90 }}>
          <div class="vista" aria-hidden="true">
            {#if p.muestra}
              <div class="mini">{#each p.muestra as [n, dur, pr]}<div class="fila"><b>{n}</b><span>{dur}</span><span>{pr}</span></div>{/each}</div>
            {:else if p.enlace}
              <div class="mini enlace"><span class="url">{p.enlace}</span><span class="copiar">Copiar enlace</span></div>
            {:else}
              <div class="mini total"><span>Corte de caja · hoy</span><b>{p.total}</b><small>Sin diferencia</small></div>
            {/if}
          </div>
          <div class="txt">
            <span class="n">Paso {i + 1}</span>
            <h3>{p.t}</h3>
            <p>{p.d}</p>
          </div>
        </li>
      {/each}
    </ol>
    <div class="accion" use:revelar>
      <a class="btn" href="/registro">Crear mi cuenta gratis</a>
      <span>14 días con todo incluido. Sin tarjeta.</span>
    </div>
  </div>
</section>

<style>
  .pasos { padding: clamp(64px, 9vw, 120px) 0; }
  header { max-width: 680px; }
  ol { list-style: none; margin: 48px 0 0; padding: 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; }
  li { overflow: hidden; display: flex; flex-direction: column; }
  .vista { display: grid; place-items: center; height: 176px; padding: 24px; background: var(--surface-2); border-bottom: 1px solid var(--linea); }
  .mini { width: 100%; max-width: 280px; padding: 12px; border-radius: 12px; background: var(--carta); border: 1px solid var(--linea); box-shadow: var(--sombra); font-size: 0.8125rem; }
  .fila { display: grid; grid-template-columns: 1fr auto auto; gap: 12px; padding: 6px 4px; }
  .fila + .fila { border-top: 1px solid var(--linea); }
  .fila span { color: var(--tinta-suave); font-variant-numeric: tabular-nums; }
  .enlace { display: grid; gap: 8px; }
  .url { padding: 8px 10px; border-radius: 8px; background: var(--surface-2); font-weight: 500; }
  .copiar { display: grid; place-items: center; min-height: 32px; border-radius: 8px; background: var(--bermellon); color: #fff; font-weight: 600; }
  .total { display: grid; gap: 2px; }
  .total span { color: var(--tinta-suave); }
  .total b { font-size: 1.875rem; font-weight: 600; letter-spacing: -0.03em; font-variant-numeric: tabular-nums; }
  .total small { color: var(--salvia); font-weight: 600; }
  .txt { padding: 24px; }
  .n { font-size: 0.8125rem; font-weight: 600; color: var(--bermellon); }
  h3 { margin: 8px 0 0; font-size: 1.25rem; font-weight: 600; letter-spacing: -0.02em; }
  p { margin: 8px 0 0; line-height: 1.6; color: var(--tinta-suave); text-wrap: pretty; }
  .accion { margin-top: 40px; display: flex; flex-wrap: wrap; align-items: center; gap: 16px 24px; }
  .accion span { font-size: 0.875rem; color: var(--tinta-suave); }
  @media (max-width: 900px) { ol { grid-template-columns: 1fr; } }
</style>
