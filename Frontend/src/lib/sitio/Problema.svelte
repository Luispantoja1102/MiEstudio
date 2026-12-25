<script>
  import { revelar } from './revelar.js';
  // El antes y el después, en el idioma del mostrador. Cada fila es un dolor real y lo que cambia con Barbella.
  const filas = [
    ['Contestas mensajes a medianoche para apartar una cita.', 'Tus clientes reservan solos, a cualquier hora, y solo ven los horarios libres.'],
    ['Te dejan plantado y pierdes la hora.', 'Pides anticipo al reservar y les llega un recordatorio por WhatsApp antes de su cita.'],
    ['Cobras en efectivo, tarjeta y transferencia, y en la noche no cuadra.', 'Cada cobro entra a la caja. El corte compara lo contado con lo esperado.'],
    ['Haces cuentas a mano para pagar comisiones.', 'La comisión de cada quien se calcula en el momento de cobrar.'],
    ['Tu cliente frecuente deja de venir y nadie lo nota.', 'Mensajes de reactivación y cumpleaños, y una tarjeta de sellos para que regrese.']
  ];
</script>

<section class="problema" aria-labelledby="t-problema">
  <div class="envoltura">
    <header use:revelar>
      <p class="rotulo">El día a día, ordenado</p>
      <h2 id="t-problema" class="titulo">Si hoy agendas por WhatsApp, esto te va a sonar.</h2>
    </header>

    <div class="tabla" role="table" aria-label="Antes y con Barbella">
      <div class="cab" role="row">
        <span role="columnheader">Hoy</span>
        <span role="columnheader">Con Barbella</span>
      </div>
      {#each filas as [antes, ahora], i}
        <div class="fila" role="row" use:revelar={{ retraso: i * 70 }}>
          <p class="antes" role="cell">{antes}</p>
          <p class="ahora" role="cell"><svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6" /></svg>{ahora}</p>
        </div>
      {/each}
    </div>
  </div>
</section>

<style>
  .problema { padding: clamp(64px, 9vw, 120px) 0; }
  header { max-width: 680px; }
  .tabla { margin-top: 48px; border-top: 1px solid var(--tinta); }
  .cab, .fila { display: grid; grid-template-columns: 1fr 1fr; gap: 32px; }
  .cab { padding: 12px 0; font-size: 0.75rem; font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase; color: var(--tinta-suave); border-bottom: 1px solid var(--border); }
  .cab span:last-child { color: var(--bermellon); }
  .fila { padding: 24px 0; border-bottom: 1px solid var(--border); align-items: start; }
  p { margin: 0; font-size: 1.125rem; line-height: 1.5; text-wrap: pretty; }
  .antes { color: var(--tinta-suave); }
  .ahora { position: relative; padding-left: 32px; font-weight: 600; color: var(--tinta); }
  .ahora svg { position: absolute; left: 0; top: 4px; fill: none; stroke: var(--bermellon); stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; }
  @media (max-width: 720px) {
    .cab { display: none; }
    .fila { grid-template-columns: 1fr; gap: 8px; }
    p { font-size: 1rem; }
  }
</style>
