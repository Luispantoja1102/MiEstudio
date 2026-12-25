<script>
  import { revelar } from './revelar.js';
  // Para quién es: cada oficio con lo que de verdad le cambia. Lista editorial, no tarjetas iguales.
  const giros = [
    { nombre: 'Barberías', texto: 'Citas cortas, una tras otra, y una fila de barberos. Cada quien con su agenda y su comisión calculada sola.', usa: ['Agenda por barbero', 'Comisiones', 'Venta de productos'] },
    { nombre: 'Estéticas y salones', texto: 'Tintes, cortes y tratamientos de duración distinta, con varias personas atendiendo a la vez sin empalmarse.', usa: ['Servicios por duración', 'Equipo completo', 'Caja y propinas'] },
    { nombre: 'Uñas', texto: 'Servicios de dos o tres horas que no pueden perderse por un no show: se apartan con anticipo.', usa: ['Anticipo al reservar', 'Recordatorio por WhatsApp', 'Tarjeta de sellos'] },
    { nombre: 'Pestañas y cejas', texto: 'Retoques que vuelven cada pocas semanas. Barbella le recuerda a tu clienta cuándo regresar.', usa: ['Paquetes de sesiones', 'Reactivación', 'Ficha con notas'] },
    { nombre: 'Spas y masajes', texto: 'Cabinas, terapeutas y paquetes de varias sesiones, con el saldo de cada cliente siempre a la vista.', usa: ['Paquetes y membresías', 'Varias sucursales', 'Encuesta después de la cita'] }
  ];
</script>

<section id="para-quien" class="giros" aria-labelledby="t-giros">
  <div class="envoltura">
    <header use:revelar>
      <p class="rotulo">Para quién es</p>
      <h2 id="t-giros" class="titulo">Hecho para quien vive del oficio de la belleza.</h2>
    </header>

    <ol>
      {#each giros as g, i}
        <li use:revelar={{ retraso: i * 60 }}>
          <span class="n">0{i + 1}</span>
          <h3>{g.nombre}</h3>
          <p>{g.texto}</p>
          <ul aria-label="Lo que más usa">{#each g.usa as u}<li>{u}</li>{/each}</ul>
        </li>
      {/each}
    </ol>
  </div>
</section>

<style>
  .giros { padding: clamp(64px, 9vw, 120px) 0; background: var(--noche); color: #f4ede4; --tinta-suave: #b9ada2; --ink-rgb: 244 237 228; }
  .giros header :global(.rotulo) { color: #e7a2ad; }
  header { max-width: 680px; }
  ol { list-style: none; margin: 48px 0 0; padding: 0; border-top: 1px solid rgb(var(--ink-rgb) / 0.2); }
  ol > li { display: grid; grid-template-columns: 56px minmax(0, 4fr) minmax(0, 5fr) minmax(0, 4fr); gap: 24px; align-items: baseline; padding: 32px 0; border-bottom: 1px solid rgb(var(--ink-rgb) / 0.2); }
  .n { font-family: var(--rotulo); font-stretch: 80%; font-size: 0.875rem; color: #c9a86a; font-variant-numeric: tabular-nums; }
  h3 { margin: 0; font-family: var(--display); font-stretch: var(--ancho); font-weight: 700; font-size: clamp(1.5rem, 2.6vw, 2.25rem); line-height: 1.1; letter-spacing: -0.02em; }
  p { margin: 0; line-height: 1.6; color: var(--tinta-suave); text-wrap: pretty; }
  ul { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: 8px; justify-content: flex-end; }
  ul li { padding: 4px 12px; border-radius: 999px; font-size: 0.8125rem; font-weight: 500; box-shadow: inset 0 0 0 1px rgb(var(--ink-rgb) / 0.28); }
  @media (max-width: 960px) {
    ol > li { grid-template-columns: 40px 1fr; row-gap: 12px; }
    p, ul { grid-column: 2; }
    ul { justify-content: flex-start; }
  }
</style>
