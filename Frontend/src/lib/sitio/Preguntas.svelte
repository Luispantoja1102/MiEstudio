<script>
  import { revelar } from './revelar.js';
  const faqs = [
    ['¿Necesito tarjeta para probarlo?', 'No. Tienes 14 días para usar todo con tus propios clientes y decides después si contratas un plan.'],
    ['¿Mis clientes tienen que instalar algo?', 'No. Reservan desde un enlace, en el navegador de su celular, sin crear cuenta.'],
    ['¿Y si el cliente no llega?', 'El anticipo aparta el horario. Si cancela a tiempo se le devuelve; si no llega, tú decides conservarlo. Además le llega un recordatorio por correo y WhatsApp antes de su cita.'],
    ['¿Cómo me pagan el anticipo?', 'Con Mercado Pago, o por transferencia: tu cliente sube su comprobante y tú lo confirmas desde la agenda.'],
    ['¿Funciona desde el celular?', 'Sí. Barbella funciona en el navegador de la computadora del mostrador, de una tableta o de tu celular. No hay que instalar nada.'],
    ['¿Puedo imprimir tickets?', 'Sí. Puedes imprimir el ticket de cada venta y el corte de caja, también en impresora térmica.'],
    ['¿Sirve para varias sucursales?', 'Sí, con el plan Pro: hasta 10 sucursales, cada una con su agenda y su caja.'],
    ['¿Puedo cambiar de plan o cancelar?', 'Sí, cuando quieras. Tus datos siguen a salvo aunque tu suscripción venza.'],
    ['¿Qué pasa con los datos de mis clientes?', 'Son tuyos. Cada negocio ve solo lo suyo, y el sistema incluye aviso de privacidad y solicitudes ARCO para cumplir con la ley mexicana.']
  ];
</script>

<section id="preguntas" class="preguntas" aria-labelledby="t-preguntas">
  <div class="envoltura rejilla">
    <header use:revelar>
      <p class="rotulo">Preguntas frecuentes</p>
      <h2 id="t-preguntas" class="titulo">Lo que nos preguntan antes de empezar.</h2>
    </header>
    <div class="lista tarjeta" use:revelar={{ retraso: 100 }}>
      {#each faqs as [q, a]}
        <details>
          <summary>{q}<span class="mas" aria-hidden="true"></span></summary>
          <p>{a}</p>
        </details>
      {/each}
    </div>
  </div>
</section>

<style>
  .preguntas { padding: clamp(64px, 9vw, 120px) 0; background: var(--carta); border-top: 1px solid var(--linea); }
  .rejilla { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 7fr); gap: 48px; align-items: start; }
  header { position: sticky; top: 96px; }
  .lista { padding: 8px 24px; background: var(--ticket); box-shadow: none; }
  details + details { border-top: 1px solid var(--linea); }
  summary { display: flex; letter-spacing: -0.01em; align-items: center; justify-content: space-between; gap: 24px; min-height: 64px; padding: 16px 0; font-size: 1.125rem; font-weight: 600; cursor: pointer; list-style: none; }
  summary::-webkit-details-marker { display: none; }
  .mas { position: relative; flex: none; width: 28px; height: 28px; border-radius: 50%; background: var(--carta); box-shadow: 0 0 0 1px var(--linea), 0 1px 2px rgb(17 17 20 / 0.06); }
  .mas::before, .mas::after { content: ''; position: absolute; left: 50%; top: 50%; width: 12px; height: 2px; background: var(--tinta); transform: translate(-50%, -50%); transition: transform 300ms var(--ease); }
  .mas::after { transform: translate(-50%, -50%) rotate(90deg); }
  details[open] .mas::after { transform: translate(-50%, -50%) rotate(0deg); }
  details[open] .mas { background: var(--tinta); }
  details[open] .mas::before, details[open] .mas::after { background: var(--carta); }
  p { margin: 0 0 24px; max-width: 60ch; line-height: 1.6; color: var(--tinta-suave); text-wrap: pretty; }
  summary:focus-visible { outline: 3px solid var(--bermellon); outline-offset: 4px; border-radius: 4px; }
  @media (max-width: 860px) { .rejilla { grid-template-columns: 1fr; gap: 32px; } header { position: static; } summary { font-size: 1rem; } }
</style>
