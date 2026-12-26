<script>
  // Todo lo que trae, escrito como la carta de servicios de un salón: renglón, puntos y, en vez del precio, desde qué plan viene.
  // Los planes salen de internal/api/plans.go: sin «pos» no hay cobros, comisiones, reportes, lealtad ni inventario.
  const T = 'Todos los planes', C = 'Crecimiento', P = 'Pro';
  const carta = [
    ['Agenda', [['Agenda por profesional, con horarios y descansos', T], ['Página de reservas con tu enlace', T], ['Lista de espera para los huecos que se liberan', T], ['Anticipo por transferencia, con comprobante', T], ['Anticipo con Mercado Pago', C]]],
    ['Clientes', [['Ficha con historial, notas y fotos', T], ['Recordatorios por correo y WhatsApp', T], ['Mensajes de cumpleaños y de «te extrañamos»', T], ['Encuesta después de cada cita', T], ['Tarjeta de sellos', C]]],
    ['Cobro', [['Venta de servicios, productos y paquetes', C], ['Efectivo, tarjeta, transferencia o mixto', C], ['Corte de caja con diferencia', C], ['Ticket en impresora térmica', C], ['Terminal Mercado Pago', C]]],
    ['El negocio', [['Comisiones por persona, servicio o producto', C], ['Inventario con existencia mínima', C], ['Reportes de ventas, ocupación y clientes que regresan', C], ['Página pública con tus productos', C], ['Hasta 10 sucursales', P]]]
  ];
</script>

<section class="incluye" aria-labelledby="t-incluye">
  <div class="envoltura">
    <h2 id="t-incluye" class="titulo">La carta completa.</h2>
    <div class="hojas">
      {#each carta as [nombre, items]}
        <div class="hoja">
          <h3>{nombre}</h3>
          <dl>{#each items as [que, plan]}<div><dt>{que}</dt><i aria-hidden="true"></i><dd class:todos={plan === T}>{plan}</dd></div>{/each}</dl>
        </div>
      {/each}
    </div>
  </div>
</section>

<style>
  .incluye { padding: clamp(80px, 11vw, 160px) 0; background: var(--noche); color: #f4f4f5; }
  .hojas { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 64px clamp(40px, 6vw, 96px); margin-top: 64px; }
  h3 { margin: 0 0 16px; font-size: 1.5rem; font-weight: 600; letter-spacing: -0.025em; color: #e7a2ad; }
  dl { margin: 0; }
  dl div { display: flex; align-items: baseline; gap: 10px; padding: 9px 0; line-height: 1.4; }
  dt { flex: 0 1 auto; }
  /* los puntos que llevan la vista del servicio al precio, como en la carta de la pared */
  i { flex: 1 1 24px; min-width: 24px; border-bottom: 2px dotted rgb(255 255 255 / 0.28); transform: translateY(-4px); }
  dd { flex: none; margin: 0; font-weight: 600; white-space: nowrap; }
  dd.todos { font-weight: 400; color: #a8a8b3; }
  @media (max-width: 860px) { .hojas { grid-template-columns: minmax(0, 1fr); gap: 48px; margin-top: 48px; } }
</style>
