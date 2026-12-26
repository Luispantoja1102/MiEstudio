<script>
  import { revelar } from './revelar.js';
  // Tres pasos en secuencia (aquí el número sí significa algo). El título y el botón se quedan a la izquierda mientras los pasos pasan.
  const pasos = [
    { t: 'Da de alta tu local', d: 'Un asistente te pide tus servicios con duración y precio, tus horarios y tu equipo.', filas: [['Corte de cabello', '40 min', '$220'], ['Corte y barba', '45 min', '$270'], ['Manicura en gel', '1 h 30', '$380']] },
    { t: 'Comparte tu enlace', d: 'Va en tu Instagram, tu WhatsApp o tu perfil de Google. Tus clientes reservan solos y tú decides si piden anticipo.', enlace: 'barbella.mx/reservar/tu-local' },
    { t: 'Cobra y cierra el día', d: 'Cobras desde la cita. Al cierre cuentas el efectivo y ves cuánto vendió cada quien.', total: [['Esperado', '$4,870'], ['Contado', '$4,870'], ['Diferencia', '$0']] }
  ];
</script>

<section id="como" class="pasos" aria-labelledby="t-pasos">
  <div class="envoltura rejilla">
    <header>
      <h2 id="t-pasos" class="titulo">Lo dejas listo hoy, sin instalar nada.</h2>
      <a class="btn" href="/registro">Crear mi cuenta gratis</a>
      <p>14 días con todo incluido. No pedimos tarjeta.</p>
    </header>
    <ol>
      {#each pasos as p, i}
        <li use:revelar>
          <span class="n" aria-hidden="true">{i + 1}</span>
          <div>
            <h3>{p.t}</h3>
            <p>{p.d}</p>
            {#if p.filas}<table aria-label="Ejemplo de servicios"><tbody>{#each p.filas as [a, b, c]}<tr><th scope="row">{a}</th><td>{b}</td><td>{c}</td></tr>{/each}</tbody></table>
            {:else if p.enlace}<p class="enlace">{p.enlace}</p>
            {:else}<table aria-label="Ejemplo de corte de caja"><tbody>{#each p.total as [a, b]}<tr><th scope="row">{a}</th><td>{b}</td></tr>{/each}</tbody></table>{/if}
          </div>
        </li>
      {/each}
    </ol>
  </div>
</section>

<style>
  .pasos { padding: clamp(80px, 11vw, 160px) 0; }
  .rejilla { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); gap: 56px clamp(40px, 7vw, 112px); align-items: start; }
  header { position: sticky; top: 112px; }
  header .btn { margin-top: 32px; }
  header p { margin: 12px 0 0; font-size: 0.875rem; color: var(--tinta-suave); }
  ol { list-style: none; margin: 0; padding: 0; }
  li { display: grid; grid-template-columns: clamp(56px, 8vw, 112px) minmax(0, 1fr); padding: 0 0 clamp(56px, 7vw, 96px); }
  li:last-child { padding-bottom: 0; }
  .n { font-size: clamp(3.5rem, 7vw, 6rem); font-weight: 600; line-height: 0.8; letter-spacing: -0.04em; color: var(--bermellon); }
  h3 { margin: 0; font-size: 1.5rem; font-weight: 600; line-height: 1.2; letter-spacing: -0.025em; }
  div > p { margin: 8px 0 0; max-width: 46ch; color: var(--tinta-suave); text-wrap: pretty; }
  table { width: 100%; margin-top: 24px; border-collapse: collapse; font-variant-numeric: tabular-nums; border-top: 1px solid var(--tinta); }
  th, td { padding: 12px 0; font-weight: 500; text-align: left; border-bottom: 1px solid var(--linea); }
  td { color: var(--tinta-suave); font-weight: 400; }
  td:last-child { text-align: right; color: var(--tinta); font-weight: 600; }
  div > .enlace { margin-top: 24px; max-width: none; padding: 16px 0; border-top: 1px solid var(--tinta); border-bottom: 1px solid var(--linea); font-size: clamp(1.125rem, 2vw, 1.5rem); font-weight: 500; letter-spacing: -0.02em; color: var(--bermellon); overflow-wrap: anywhere; }
  @media (max-width: 860px) { .rejilla { grid-template-columns: minmax(0, 1fr); } header { position: static; } }
</style>
