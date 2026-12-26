<script>
  import { revelar } from './revelar.js';
  // El antes y el después, en el idioma del mostrador: dos tarjetas lado a lado, fila por fila.
  const filas = [
    ['Contestas mensajes a medianoche para apartar una cita.', 'Tus clientes reservan solos, a cualquier hora, y solo ven horarios libres.'],
    ['Te dejan plantado y pierdes la hora.', 'Pides anticipo al reservar y le llega un recordatorio por WhatsApp.'],
    ['Cobras en efectivo, tarjeta y transferencia, y en la noche no cuadra.', 'Cada cobro entra a la caja y el corte compara lo contado con lo esperado.'],
    ['Haces cuentas a mano para pagar comisiones.', 'La comisión de cada quien se calcula al cobrar.'],
    ['Tu cliente frecuente deja de venir y nadie lo nota.', 'Mensajes de reactivación y cumpleaños, y tarjeta de sellos.']
  ];
</script>

<section class="problema" aria-labelledby="t-problema">
  <div class="envoltura">
    <header use:revelar>
      <p class="rotulo">El día a día, ordenado</p>
      <h2 id="t-problema" class="titulo">Si hoy agendas por WhatsApp, esto te va a sonar.</h2>
    </header>

    <div class="par">
      <div class="lado hoy sd-baja" use:revelar>
        <h3><span class="etq gris">Hoy</span>Libreta, WhatsApp y calculadora</h3>
        <ul>
          {#each filas as [antes], i}
            <li style="--i: {i}"><svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M7 7l10 10M17 7 7 17" /></svg>{antes}</li>
          {/each}
        </ul>
      </div>
      <div class="lado con tarjeta sd-sube" use:revelar={{ retraso: 120 }}>
        <h3><span class="etq vino">Con Barbella</span>Todo en un solo lugar</h3>
        <ul>
          {#each filas as [, ahora], i}
            <li style="--i: {i}"><svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>{ahora}</li>
          {/each}
        </ul>
      </div>
    </div>
  </div>
</section>

<style>
  .problema { padding: clamp(64px, 9vw, 120px) 0; }
  header { max-width: 680px; }
  .par { margin-top: 48px; display: grid; grid-template-columns: 1fr 1fr; gap: 24px; align-items: stretch; }
  .lado { padding: 32px; border-radius: 20px; }
  .hoy { background: var(--papel-2); border: 1px solid var(--linea); }
  .con { box-shadow: var(--sombra-alta); }
  h3 { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; margin: 0 0 24px; font-size: 1.125rem; font-weight: 600; letter-spacing: -0.01em; }
  .etq { padding: 2px 10px; border-radius: 999px; font-size: 0.75rem; font-weight: 600; }
  .gris { background: var(--carta); color: var(--tinta-suave); border: 1px solid var(--linea); }
  .vino { background: var(--bermellon); color: #fff; }
  ul { list-style: none; margin: 0; padding: 0; display: grid; gap: 0; }
  li { display: flex; gap: 12px; align-items: flex-start; padding: 16px 0; border-top: 1px solid var(--linea); line-height: 1.5; text-wrap: pretty; }
  .hoy li { color: var(--tinta-suave); }
  .con li { font-weight: 500; }
  svg { flex: none; margin-top: 4px; fill: none; stroke-width: 2.2; stroke-linecap: round; stroke-linejoin: round; }
  .hoy svg { stroke: #a1a1aa; }
  .con svg { stroke: #fff; background: var(--salvia); border-radius: 50%; padding: 2px; width: 18px; height: 18px; margin-top: 3px; }
  .lado li { opacity: 0; transform: translateX(-16px); transition: opacity 700ms var(--ease) calc(200ms + var(--i) * 90ms), transform 700ms var(--ease) calc(200ms + var(--i) * 90ms); }
  .con li { transform: translateX(16px); }
  .lado:global(.visto) li { opacity: 1; transform: none; }
  @media (prefers-reduced-motion: reduce) { .lado li { opacity: 1; transform: none; transition: none; } }
  @media (max-width: 860px) { .par { grid-template-columns: 1fr; } .lado { padding: 24px; } }
</style>
