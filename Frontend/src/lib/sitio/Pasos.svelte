<script>
  import { revelar } from './revelar.js';
  const pasos = [
    ['Da de alta tu local', 'Un asistente te pide tus servicios con su duración y precio, tus horarios y tu equipo. Si te equivocas, lo cambias después.'],
    ['Comparte tu enlace', 'Ponlo en tu Instagram, tu WhatsApp o tu perfil de Google. Tus clientes reservan solos y tú decides si piden anticipo.'],
    ['Cobra y mira tus números', 'Cobras desde la cita, la caja se cuadra al cierre y ves cuánto vendió cada quien en la semana.']
  ];
</script>

<section id="como" class="pasos" aria-labelledby="t-pasos">
  <div class="envoltura">
    <header use:revelar>
      <p class="rotulo">Cómo empiezas</p>
      <h2 id="t-pasos" class="titulo">Lo configuras en una tarde, sin instalar nada.</h2>
    </header>
    <ol>
      {#each pasos as [t, d], i}
        <li use:revelar={{ retraso: i * 90 }}>
          <span class="n" aria-hidden="true">{i + 1}</span>
          <h3>{t}</h3>
          <p>{d}</p>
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
  ol { list-style: none; margin: 48px 0 0; padding: 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 0; counter-reset: paso; }
  li { position: relative; padding: 32px 32px 0 0; border-top: 2px solid var(--tinta); }
  li + li { padding-left: 32px; border-left: 1px solid var(--border); }
  .n { display: block; margin-bottom: 24px; font-family: var(--display); font-stretch: var(--ancho); font-weight: 700; font-size: 3rem; line-height: 1; color: var(--laton); font-variant-numeric: tabular-nums; }
  h3 { margin: 0; font-size: 1.25rem; font-weight: 700; line-height: 1.3; }
  p { margin: 12px 0 0; line-height: 1.6; color: var(--tinta-suave); text-wrap: pretty; }
  .accion { margin-top: 48px; display: flex; flex-wrap: wrap; align-items: center; gap: 16px 24px; }
  .accion span { font-size: 0.875rem; color: var(--tinta-suave); }
  @media (max-width: 860px) {
    ol { grid-template-columns: 1fr; }
    li, li + li { padding: 24px 0; border-left: 0; }
    li + li { border-top: 1px solid var(--border); }
    .n { font-size: 2.25rem; margin-bottom: 12px; }
  }
</style>
