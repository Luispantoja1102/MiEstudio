<script>
  import { revelar } from './revelar.js';
  // Todo lo que trae, agrupado. Solo funciones que existen hoy en el producto.
  const grupos = [
    ['Agenda y reservas', ['Agenda por profesional y por sucursal', 'Reserva en línea con tu propio enlace', 'Anticipo con Mercado Pago o transferencia', 'Lista de espera para huecos que se liberan', 'Bloqueos de horario y descansos', 'Recordatorios por correo y WhatsApp']],
    ['Cobro y caja', ['Punto de venta con servicios y productos', 'Pagos mixtos, propina y descuento', 'Cobro con terminal Mercado Pago', 'Caja con corte y diferencia', 'Ticket en impresora térmica', 'Paquetes de sesiones y membresías']],
    ['Clientes', ['Ficha con historial y notas', 'Tarjeta de sellos de lealtad', 'Mensajes de cumpleaños y de reactivación', 'Encuesta después de cada cita', 'Exportar los datos de un cliente']],
    ['Equipo', ['Roles: dueño, recepción, caja y profesional', 'Horario de cada persona', 'Comisiones por servicio o producto', 'Verificación en dos pasos']],
    ['Números', ['Ventas por día, método y persona', 'Ocupación de la agenda y clientes que regresan', 'Inventario con existencia mínima']],
    ['Tus datos', ['Aviso de privacidad y solicitudes ARCO incluidos', 'Cada negocio ve solo lo suyo', 'Varias sucursales con el plan Pro']]
  ];
</script>

<section class="incluye" aria-labelledby="t-incluye">
  <div class="envoltura">
    <header use:revelar>
      <p class="rotulo">Todo incluido</p>
      <h2 id="t-incluye" class="titulo">Lo que necesita un local, sin pagar cinco aplicaciones.</h2>
    </header>
    <div class="grupos">
      {#each grupos as [t, items], i}
        <div class="g tarjeta {i % 3 === 0 ? 'sd-baja' : i % 3 === 2 ? 'sd-sube' : ''}" use:revelar={{ retraso: (i % 3) * 80 }}>
          <h3>{t}</h3>
          <ul>{#each items as it}<li>{it}</li>{/each}</ul>
        </div>
      {/each}
    </div>
  </div>
</section>

<style>
  .incluye { padding: clamp(64px, 9vw, 120px) 0; background: var(--carta); border-top: 1px solid var(--linea); border-bottom: 1px solid var(--linea); }
  .g { padding: 24px; background: var(--ticket); box-shadow: none; transition: box-shadow 500ms var(--ease), background-color 500ms var(--ease); }
  .g:hover { background: var(--carta); box-shadow: var(--sombra); }
  header { max-width: 680px; }
  .grupos { margin-top: 48px; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 40px 16px; }
  h3 { margin: 0 0 16px; font-size: 1.125rem; font-weight: 600; letter-spacing: -0.02em; }
  ul { list-style: none; margin: 0; padding: 0; display: grid; gap: 10px; }
  li { position: relative; padding-left: 24px; font-size: 0.9375rem; line-height: 1.45; color: var(--tinta); }
  li::before { content: ''; position: absolute; left: 0; top: 0.35em; width: 14px; height: 14px; border-radius: 50%; background: #e3f1ea url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='%232f7a5b' stroke-width='3.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M5 12.5l4.5 4.5L19 7.5'/%3E%3C/svg%3E") center / 10px no-repeat; }
  @media (max-width: 900px) { .grupos { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
  @media (max-width: 560px) { .grupos { grid-template-columns: 1fr; } }
</style>
