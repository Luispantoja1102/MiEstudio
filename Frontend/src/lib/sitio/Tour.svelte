<script>
  import { revelar } from './revelar.js';
  // Recorrido por el producto: una pestaña por módulo, con una pantalla de ejemplo armada a mano (no capturas, no stock).
  const partes = [
    { id: 'agenda', nombre: 'Agenda', titulo: 'Una agenda por persona que no deja empalmar', puntos: ['Cada profesional con su horario, descansos y servicios.', 'Mueve una cita y Barbella revisa que no choque.', 'Bloquea horas para comida o pendientes con un toque.'] },
    { id: 'reservas', nombre: 'Reservas en línea', titulo: 'Tu página de reservas, abierta las 24 horas', puntos: ['Tu enlace para Instagram, WhatsApp o Google.', 'Tus clientes eligen servicio, persona y hora, sin crear cuenta.', 'Anticipo con Mercado Pago o transferencia con comprobante.'] },
    { id: 'cobro', nombre: 'Cobro y caja', titulo: 'Cobra en un minuto y cierra la caja cuadrada', puntos: ['Servicios, productos y paquetes en el mismo ticket.', 'Efectivo con cambio, tarjeta, transferencia o terminal.', 'Comisiones y propinas calculadas en cada venta.'] },
    { id: 'clientes', nombre: 'Clientes', titulo: 'Clientes que vuelven, sin que tengas que perseguirlos', puntos: ['Historial, notas y paquetes en la ficha de cada cliente.', 'Recordatorios antes de la cita y mensajes de cumpleaños.', 'Tarjeta de sellos para premiar a los frecuentes.'] },
    { id: 'reportes', nombre: 'Reportes', titulo: 'Sabes cuánto vendiste y quién llenó la agenda', puntos: ['Ventas por día, método de pago y persona.', 'Ocupación de cada profesional y clientes que regresan.', 'Inventario con aviso cuando algo se está acabando.'] }
  ];
  let actual = $state(0);
  const elegir = (i) => (actual = i);
  // flechas del teclado entre pestañas (patrón de pestañas accesibles)
  function teclas(e) {
    const n = partes.length;
    let i = actual;
    if (e.key === 'ArrowDown' || e.key === 'ArrowRight') i = (actual + 1) % n;
    else if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') i = (actual - 1 + n) % n;
    else if (e.key === 'Home') i = 0;
    else if (e.key === 'End') i = n - 1;
    else return;
    e.preventDefault();
    actual = i;
    document.getElementById(`tab-${partes[i].id}`)?.focus();
  }
  const horas = ['10:00', '11:00', '12:00', '13:00'];
  const dias = [['L', 2410], ['M', 1980], ['M', 2350], ['J', 2690], ['V', 3420], ['S', 3870]];
  const maxDia = Math.max(...dias.map((d) => d[1]));
</script>

<section id="funciones" class="tour" aria-labelledby="t-tour">
  <div class="envoltura">
    <header use:revelar>
      <p class="rotulo">Así se ve por dentro</p>
      <h2 id="t-tour" class="titulo">Todo tu local en una sola pantalla.</h2>
      <p class="entrada">Agenda, reservas, caja, clientes y números. Lo usas desde la computadora del mostrador o desde tu celular entre un cliente y otro.</p>
    </header>

    <div class="cuerpo" use:revelar={{ retraso: 120 }}>
      <div class="pestanas" role="tablist" aria-label="Módulos de Barbella" aria-orientation="horizontal">
        {#each partes as p, i}
          <button
            type="button"
            role="tab"
            id="tab-{p.id}"
            aria-selected={actual === i}
            aria-controls="panel-{p.id}"
            tabindex={actual === i ? 0 : -1}
            class:on={actual === i}
            onclick={() => elegir(i)}
            onkeydown={teclas}
          >
            <span class="orden">0{i + 1}</span>
            <span class="nom">{p.nombre}</span>
          </button>
        {/each}
      </div>

      {#each partes as p, i}
        {#if actual === i}
          <div class="panel" role="tabpanel" id="panel-{p.id}" aria-labelledby="tab-{p.id}" tabindex="0">
            <div class="texto">
              <h3>{p.titulo}</h3>
              <ul>{#each p.puntos as t}<li>{t}</li>{/each}</ul>
            </div>

            <div class="pantalla" aria-hidden="true">
              <div class="marco">
                <span class="punto"></span><span class="punto"></span><span class="punto"></span>
                <span class="url">barbella.mx/panel/{p.id === 'cobro' ? 'ventas' : p.id === 'reservas' ? 'reserva' : p.id}</span>
              </div>

              {#if p.id === 'agenda'}
                <div class="m agenda">
                  <div class="m-top"><b>Hoy · jueves 19</b><span class="seg"><i class="on">Día</i><i>Semana</i><i>Mes</i></span></div>
                  <div class="rej">
                    <div class="col-h" style="grid-column:1"></div>
                    <div class="col-h"><i class="c1"></i>Marco</div>
                    <div class="col-h"><i class="c2"></i>Dani</div>
                    <div class="col-h"><i class="c3"></i>Sofi</div>
                    {#each horas as h, k}<div class="h" style="grid-row:{k + 2}">{h}</div>{#each [2, 3, 4] as c}<div class="cel" style="grid-column:{c};grid-row:{k + 2}"></div>{/each}{/each}
                    <div class="cita c1" style="grid-column:2;grid-row:2 / span 1"><b>Toño</b><span>Fade · 45 min</span></div>
                    <div class="cita c1" style="grid-column:2;grid-row:3"><b>Iker</b><span>Barba · 30 min</span></div>
                    <div class="cita c2" style="grid-column:3;grid-row:2 / span 2"><b>Mariela</b><span>Acrílico · 2 h</span><em>Anticipo pagado</em></div>
                    <div class="cita c3" style="grid-column:4;grid-row:3 / span 1"><b>Paola</b><span>Lifting de pestañas</span></div>
                    <div class="cita c1 sig" style="grid-column:2;grid-row:4"><b>Luis</b><span>Corte y barba</span><em>Siguiente</em></div>
                    <div class="bloqueo" style="grid-column:4;grid-row:5"><span>Comida</span></div>
                    <div class="ahora" style="--y: 1.33"><span>11:20</span></div>
                  </div>
                </div>
              {:else if p.id === 'reservas'}
                <div class="m reservas">
                  <div class="cel-tel">
                    <p class="negocio">Barbería y Salón Ébano</p>
                    <div class="serv"><div><b>Corte y barba</b><span>45 min · con Marco</span></div><b>$270</b></div>
                    <p class="mini">Jueves 19 de noviembre</p>
                    <div class="dias">{#each ['L 16', 'M 17', 'M 18', 'J 19', 'V 20'] as d, k}<span class:on={k === 3}>{d}</span>{/each}</div>
                    <div class="horas">
                      {#each [['10:30', 0], ['11:15', 1], ['12:00', 0], ['12:45', 1], ['16:00', 1], ['17:30', 1]] as [h, libre]}
                        <span class:libre={libre} class:elegida={h === '12:45'}>{h}<small>{libre ? 'Libre' : 'Ocupado'}</small></span>
                      {/each}
                    </div>
                    <div class="pago"><span>Anticipo para apartar</span><b>$150</b></div>
                    <span class="confirmar">Confirmar y pagar anticipo</span>
                  </div>
                </div>
              {:else if p.id === 'cobro'}
                <div class="m cobro">
                  <div class="ticket">
                    <div class="t-fila"><div><b>Corte y barba</b><span>Marco</span></div><b>$270</b></div>
                    <div class="t-fila"><div><b>Pomada mate 80 g</b><span>Producto</span></div><b>$120</b></div>
                    <div class="t-fila sutil"><span>Propina 10 %</span><span>$39</span></div>
                    <div class="t-fila sutil"><span>Anticipo en línea</span><span>−$150</span></div>
                    <div class="t-total"><span>Por cobrar</span><b>$279</b></div>
                    <div class="metodos"><span class="on">Efectivo $300</span><span>Tarjeta</span><span>Transferencia</span><span>Terminal</span></div>
                    <p class="cambio">Cambio: $21 · Comisión de Marco: $94.50</p>
                    <span class="cobrar">Cobrar $279</span>
                  </div>
                </div>
              {:else if p.id === 'clientes'}
                <div class="m clientes">
                  <div class="ficha">
                    <div class="quien"><span class="ini">AS</span><div><b>Andrea Solís</b><span>14 visitas · cliente desde marzo</span></div></div>
                    <div class="sellos"><span class="lbl">Tarjeta de sellos</span><div>{#each Array(10) as _, k}<i class:on={k < 7}></i>{/each}</div><small>Le faltan 3 para su manicura de regalo</small></div>
                    <div class="paq"><span>Paquete 5 manicuras</span><b>Quedan 2</b></div>
                    <div class="wa">
                      <span class="wa-lbl">Recordatorio por WhatsApp</span>
                      <p>Hola Andrea, te esperamos mañana a las 10:00 con Dani en Ébano. Si necesitas cambiar tu cita, hazlo desde tu enlace.</p>
                    </div>
                  </div>
                </div>
              {:else}
                <div class="m reportes">
                  <div class="cifras">
                    <div><span>Vendido esta semana</span><b>$16,720</b><small class="sube">+8.4 % vs anterior</small></div>
                    <div><span>Ocupación</span><b>78.6 %</b><small>de horas disponibles</small></div>
                    <div><span>Clientes que regresan</span><b>61.3 %</b><small>en 60 días</small></div>
                  </div>
                  <div class="barras">
                    {#each dias as [d, v], k}
                      <div class="b" class:top={v === maxDia}><span class="v">${(v / 1000).toFixed(1)}k</span><i style="height: {(v / maxDia) * 100}%"></i><span class="d">{d}</span></div>
                    {/each}
                  </div>
                </div>
              {/if}
              <p class="ejemplo pie">Ejemplo ilustrativo</p>
            </div>
          </div>
        {/if}
      {/each}
    </div>
  </div>
</section>

<style>
  .tour { padding: clamp(64px, 9vw, 120px) 0; background: var(--carta); border-top: 1px solid var(--linea); border-bottom: 1px solid var(--linea); }
  header { max-width: 680px; }
  .cuerpo { margin-top: 48px; display: grid; gap: 40px; }

  .pestanas { display: flex; flex-wrap: wrap; gap: 4px; padding: 4px; border-radius: 14px; background: var(--surface-2); border: 1px solid var(--linea); justify-self: start; }
  .pestanas button { display: flex; align-items: center; gap: 8px; min-height: 44px; padding: 0 16px; border: 0; border-radius: 10px; background: transparent; color: var(--tinta-suave); font: inherit; font-size: 1rem; font-weight: 600; text-align: left; cursor: pointer; transition: background-color 300ms var(--ease), color 300ms var(--ease); }
  .pestanas button:hover { color: var(--tinta); background: rgb(var(--ink-rgb) / 0.05); }
  .pestanas button.on { color: var(--tinta); background: var(--carta); box-shadow: 0 1px 2px rgb(var(--ink-rgb) / 0.06), 0 8px 24px -16px rgb(var(--ink-rgb) / 0.4); }
  .orden { font-family: var(--rotulo); font-stretch: 80%; font-size: 0.875rem; color: var(--laton); font-variant-numeric: tabular-nums; }
  .on .orden { color: var(--bermellon); }

  .panel { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 8fr); gap: 64px; align-items: center; outline: none; animation: aparecer 500ms var(--ease); }
  @keyframes aparecer { from { opacity: 0; transform: translateY(8px); } }
  h3 { margin: 0; font-family: var(--display); font-stretch: var(--ancho); font-size: 1.5rem; line-height: 1.2; letter-spacing: -0.015em; text-wrap: balance; }
  .texto ul { margin: 24px 0 0; padding: 0; list-style: none; display: grid; gap: 12px; }
  .texto li { position: relative; padding-left: 24px; line-height: 1.5; color: var(--tinta); }
  .texto li::before { content: ''; position: absolute; left: 0; top: 0.55em; width: 10px; height: 10px; border-radius: 3px; background: var(--rubor-2); box-shadow: inset 0 0 0 2px var(--bermellon); }

  /* ventana de producto */
  .pantalla { position: relative; padding: 8px; border-radius: 20px; background: var(--carta); border: 1px solid var(--linea); box-shadow: var(--sombra-alta); }
  .marco { display: flex; align-items: center; gap: 6px; padding: 8px 12px 12px; }
  .punto { width: 10px; height: 10px; border-radius: 50%; background: #e4e4e8; }
  .url { margin-left: 12px; font-size: 0.75rem; color: var(--tinta-suave); }
  .m { border-radius: 12px; background: var(--ticket); border: 1px solid var(--linea); padding: 16px; min-height: 340px; }
  .pie { position: absolute; right: 20px; bottom: -28px; }
  .c1 { --c: var(--bermellon); } .c2 { --c: var(--salvia); } .c3 { --c: var(--laton); }

  /* agenda */
  .m-top { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; font-size: 0.875rem; }
  .seg { display: inline-flex; gap: 2px; padding: 2px; border-radius: 8px; background: var(--surface-2); }
  .seg i { font-style: normal; font-size: 0.75rem; padding: 4px 8px; border-radius: 6px; color: var(--tinta-suave); }
  .seg i.on { background: var(--carta); color: var(--tinta); font-weight: 600; }
  .rej { position: relative; display: grid; grid-template-columns: 44px repeat(3, 1fr); grid-template-rows: 28px repeat(4, 76px); column-gap: 6px; }
  .col-h { display: flex; align-items: center; gap: 6px; font-size: 0.75rem; font-weight: 600; }
  .col-h i { width: 8px; height: 8px; border-radius: 50%; background: var(--c); }
  .h { grid-column: 1; font-size: 0.6875rem; color: var(--tinta-suave); padding-top: 2px; border-top: 1px solid var(--border); }
  .cel { border-top: 1px solid var(--border); }
  .cita { margin: 3px 0; padding: 6px 8px; border-radius: 8px; background: var(--carta); box-shadow: inset 3px 0 0 var(--c), 0 1px 2px rgb(var(--ink-rgb) / 0.08); display: grid; align-content: start; gap: 1px; font-size: 0.75rem; overflow: hidden; }
  .cita span { color: var(--tinta-suave); }
  .cita em { font-style: normal; font-size: 0.6875rem; font-weight: 600; color: var(--salvia); }
  .cita.sig { box-shadow: inset 3px 0 0 var(--c), 0 0 0 2px var(--bermellon); }
  .cita.sig em { color: var(--bermellon); }
  .bloqueo { margin: 3px 0; border-radius: 8px; background: repeating-linear-gradient(135deg, transparent 0 6px, rgb(var(--ink-rgb) / 0.06) 6px 7px); display: grid; place-items: center; font-size: 0.6875rem; color: var(--tinta-suave); }
  .ahora { position: absolute; left: 44px; right: 0; top: calc(28px + var(--y) * 76px); height: 2px; background: var(--bermellon); }
  .ahora span { position: absolute; left: -44px; top: -9px; font-size: 0.6875rem; font-weight: 600; color: #fff; background: var(--bermellon); padding: 1px 4px; border-radius: 4px; }

  /* reservas */
  .reservas { display: grid; place-items: center; }
  .cel-tel { width: min(300px, 100%); padding: 16px; border-radius: 22px; background: var(--carta); box-shadow: 0 0 0 1px var(--border); display: grid; gap: 10px; font-size: 0.8125rem; }
  .negocio { margin: 0; font-weight: 700; }
  .serv { display: flex; justify-content: space-between; align-items: center; padding: 10px 12px; border-radius: 12px; background: var(--rubor); }
  .serv div { display: grid; } .serv span { color: var(--tinta-suave); font-size: 0.75rem; }
  .mini { margin: 0; font-size: 0.75rem; color: var(--tinta-suave); }
  .dias { display: grid; grid-template-columns: repeat(5, 1fr); gap: 4px; }
  .dias span { text-align: center; padding: 6px 0; border-radius: 8px; font-size: 0.75rem; background: var(--surface-2); }
  .dias span.on { background: var(--tinta); color: var(--carta); font-weight: 600; }
  .horas { display: grid; grid-template-columns: repeat(3, 1fr); gap: 6px; }
  .horas span { display: grid; padding: 6px 8px; border-radius: 8px; font-weight: 600; background: var(--surface-2); color: var(--tinta-suave); }
  .horas span small { font-weight: 400; font-size: 0.6875rem; }
  .horas span.libre { background: var(--carta); color: var(--tinta); box-shadow: inset 0 0 0 1px var(--border); }
  .horas span.elegida { box-shadow: inset 0 0 0 2px var(--bermellon); }
  .pago { display: flex; justify-content: space-between; padding-top: 8px; border-top: 1px solid var(--border); }
  .confirmar, .cobrar { display: grid; place-items: center; min-height: 40px; border-radius: 10px; background: var(--bermellon); color: #fff; font-weight: 700; font-size: 0.8125rem; }

  /* cobro */
  .cobro { display: grid; place-items: center; }
  .ticket { width: min(360px, 100%); padding: 16px; border-radius: 14px; background: var(--carta); box-shadow: 0 0 0 1px var(--border); display: grid; gap: 10px; font-size: 0.8125rem; }
  .t-fila { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
  .t-fila div { display: grid; } .t-fila div span { color: var(--tinta-suave); font-size: 0.75rem; }
  .t-fila.sutil { color: var(--tinta-suave); }
  .t-total { display: flex; justify-content: space-between; align-items: baseline; padding-top: 10px; border-top: 1px dashed var(--border); }
  .t-total b { font-family: var(--display); font-stretch: var(--ancho); font-size: 1.5rem; }
  .metodos { display: flex; flex-wrap: wrap; gap: 6px; }
  .metodos span { padding: 4px 10px; border-radius: 999px; font-size: 0.75rem; background: var(--surface-2); color: var(--tinta-suave); }
  .metodos span.on { background: var(--tinta); color: var(--carta); font-weight: 600; }
  .cambio { margin: 0; font-size: 0.75rem; color: var(--salvia); font-weight: 600; }

  /* clientes */
  .clientes { display: grid; place-items: center; }
  .ficha { width: min(380px, 100%); display: grid; gap: 12px; font-size: 0.8125rem; }
  .quien { display: flex; align-items: center; gap: 12px; padding: 12px; border-radius: 14px; background: var(--carta); box-shadow: 0 0 0 1px var(--border); }
  .quien div { display: grid; } .quien span:not(.ini) { color: var(--tinta-suave); font-size: 0.75rem; }
  .ini { display: grid; place-items: center; width: 40px; height: 40px; border-radius: 50%; background: var(--rubor); color: var(--bermellon); font-weight: 700; }
  .sellos { padding: 12px; border-radius: 14px; background: var(--carta); box-shadow: 0 0 0 1px var(--border); display: grid; gap: 8px; }
  .sellos .lbl { font-weight: 600; }
  .sellos div { display: grid; grid-template-columns: repeat(10, 1fr); gap: 4px; }
  .sellos i { aspect-ratio: 1; border-radius: 50%; box-shadow: inset 0 0 0 1.5px var(--border); }
  .sellos i.on { background: var(--bermellon); box-shadow: none; }
  .sellos small { color: var(--tinta-suave); }
  .paq { display: flex; justify-content: space-between; padding: 12px; border-radius: 14px; background: var(--rubor); }
  .wa { padding: 12px; border-radius: 14px 14px 14px 4px; background: #e3efe6; display: grid; gap: 6px; }
  .wa-lbl { font-size: 0.6875rem; font-weight: 600; color: var(--salvia); text-transform: uppercase; letter-spacing: 0.04em; }
  .wa p { margin: 0; line-height: 1.45; }

  /* reportes */
  .cifras { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
  .cifras div { padding: 12px; border-radius: 12px; background: var(--carta); box-shadow: 0 0 0 1px var(--border); display: grid; gap: 2px; }
  .cifras span { font-size: 0.75rem; color: var(--tinta-suave); }
  .cifras b { font-family: var(--display); font-stretch: var(--ancho); font-size: 1.25rem; font-variant-numeric: tabular-nums; }
  .cifras small { font-size: 0.6875rem; color: var(--tinta-suave); }
  .cifras small.sube { color: var(--salvia); font-weight: 600; }
  .barras { margin-top: 16px; height: 200px; display: grid; grid-template-columns: repeat(6, 1fr); gap: 10px; align-items: end; padding: 12px; border-radius: 12px; background: var(--carta); box-shadow: 0 0 0 1px var(--border); }
  .b { height: 100%; display: grid; grid-template-rows: auto 1fr auto; justify-items: center; gap: 4px; }
  .b i { width: 100%; max-width: 40px; align-self: end; border-radius: 6px; background: var(--rubor-2); }
  .b.top i { background: var(--bermellon); }
  .b .v { font-size: 0.6875rem; font-weight: 600; color: var(--tinta-suave); }
  .b.top .v { color: var(--bermellon); }
  .b .d { font-size: 0.6875rem; color: var(--tinta-suave); }

  @media (max-width: 1000px) {
    .cuerpo { gap: 24px; }
    .pestanas { flex-wrap: nowrap; max-width: 100%; overflow-x: auto; scrollbar-width: none; }
    .pestanas button { flex: none; }
    .panel { grid-template-columns: 1fr; gap: 24px; }
  }
  @media (max-width: 520px) {
    .m { padding: 10px; min-height: 0; }
    .rej { grid-template-rows: 28px repeat(4, 72px); grid-template-columns: 38px repeat(3, 1fr); column-gap: 4px; }
    .ahora { left: 38px; top: calc(28px + var(--y) * 72px); }
    .ahora span { left: -38px; }
    .cita { padding: 4px 5px; font-size: 0.6875rem; }
    .cifras { grid-template-columns: 1fr; }
    .barras { height: 160px; gap: 6px; }
  }
  @supports (animation-timeline: view()) {
    @media (prefers-reduced-motion: no-preference) {
      .pantalla { animation: acercar linear both; animation-timeline: view(); animation-range: entry 0% cover 45%; }
    }
  }
  @keyframes acercar { from { transform: perspective(1400px) rotateX(10deg) scale(0.92) translateY(40px); opacity: 0.4; } to { transform: none; opacity: 1; } }
  @media (prefers-reduced-motion: reduce) { .panel { animation: none; } }
</style>
