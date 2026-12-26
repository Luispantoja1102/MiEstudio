<script>
  import { revelar } from './revelar.js';
  // Para quién es: una tarjeta por oficio, cada una con su color y lo que de verdad le cambia.
  const giros = [
    { id: 'barberia', foto: 'Barberos atendiendo a sus clientes en una barbería', nombre: 'Barberías', dato: 'Citas de 30 a 45 min', texto: 'Una fila de barberos, citas una tras otra. Cada quien con su agenda y su comisión calculada sola.', usa: ['Agenda por barbero', 'Comisiones', 'Venta de productos'] },
    { id: 'salon', foto: 'Estilista secando el cabello de una clienta', nombre: 'Estéticas y salones', dato: 'Servicios de duración variable', texto: 'Tintes, cortes y tratamientos con varias personas atendiendo a la vez, sin empalmarse.', usa: ['Servicios por duración', 'Equipo completo', 'Caja y propinas'] },
    { id: 'unas', foto: 'Manicurista trabajando en las uñas de una clienta', nombre: 'Uñas', dato: 'Citas de 2 a 3 horas', texto: 'Servicios largos que no pueden perderse por un no show: se apartan con anticipo.', usa: ['Anticipo al reservar', 'Recordatorio por WhatsApp', 'Tarjeta de sellos'] },
    { id: 'pestanas', foto: 'Aplicación de extensiones de pestañas con pinzas', nombre: 'Pestañas y cejas', dato: 'Retoques cada 2 a 3 semanas', texto: 'Barbella le recuerda a tu clienta cuándo le toca regresar.', usa: ['Paquetes de sesiones', 'Reactivación', 'Ficha con notas'] },
    { id: 'spa', foto: 'Cabina de masaje lista para la siguiente sesión', nombre: 'Spas y masajes', dato: 'Cabinas y paquetes', texto: 'Terapeutas, cabinas y paquetes de varias sesiones con el saldo siempre a la vista.', usa: ['Paquetes y membresías', 'Varias sucursales', 'Encuesta después de la cita'] }
  ];
</script>

<section id="para-quien" class="giros" aria-labelledby="t-giros">
  <div class="envoltura">
    <header use:revelar>
      <p class="rotulo">Para quién es</p>
      <h2 id="t-giros" class="titulo">Hecho para quien vive del oficio de la belleza.</h2>
    </header>

    <ul class="rejilla">
      {#each giros as g, i}
        <li class="g {g.id} {i < 2 ? 'sd-izq' : 'sd-der'}" use:revelar={{ retraso: i * 70 }}>
          <div class="foto">
            <img src="/img/giros/{g.id}.jpg" alt={g.foto} width="1200" height="806" loading="lazy" decoding="async" />
            <span class="dato">{g.dato}</span>
          </div>
          <div class="cuerpo">
          <h3>{g.nombre}</h3>
          <p>{g.texto}</p>
          <ul class="usa" aria-label="Lo que más usa">{#each g.usa as u}<li>{u}</li>{/each}</ul>
          </div>
        </li>
      {/each}
    </ul>
  </div>
</section>

<style>
  .giros { padding: clamp(64px, 9vw, 120px) 0; overflow-x: clip; }
  header { max-width: 680px; }
  .rejilla { list-style: none; margin: 48px 0 0; padding: 0; display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 16px; }
  .g { grid-column: span 2; display: flex; flex-direction: column; padding: 8px; border-radius: 20px; border: 1px solid rgb(17 17 20 / 0.06); box-shadow: var(--sombra); transition: transform 500ms var(--ease), box-shadow 500ms var(--ease); }
  .g:nth-child(-n + 2) { grid-column: span 3; }
  .g:hover { transform: translateY(-4px); box-shadow: var(--sombra-alta); }
  .barberia { background: #17171a; color: #f4f4f5; --suave: #a1a1aa; --chip: rgb(255 255 255 / 0.1); --chip-borde: rgb(255 255 255 / 0.14); }
  .salon { background: #fbeef0; --suave: #6b4b52; --chip: rgb(255 255 255 / 0.7); --chip-borde: rgb(139 46 60 / 0.15); }
  .unas { background: #8b2e3c; color: #fff; --suave: rgb(255 255 255 / 0.78); --chip: rgb(255 255 255 / 0.14); --chip-borde: rgb(255 255 255 / 0.2); }
  .pestanas { background: #eeecf8; --suave: #55506e; --chip: rgb(255 255 255 / 0.75); --chip-borde: rgb(60 50 120 / 0.14); }
  .spa { background: #e6f1eb; --suave: #46604f; --chip: rgb(255 255 255 / 0.75); --chip-borde: rgb(47 122 91 / 0.16); }
  .foto { position: relative; overflow: clip; border-radius: 12px; aspect-ratio: 4 / 3; background: rgb(17 17 20 / 0.08); }
  .g:nth-child(-n + 2) .foto { aspect-ratio: 16 / 9; }
  .foto img { display: block; width: 100%; height: 100%; object-fit: cover; transition: transform 900ms var(--ease); }
  .g:hover .foto img { transform: scale(1.05); }
  .foto .dato { position: absolute; left: 12px; top: 12px; background: rgb(255 255 255 / 0.9); color: #111114; box-shadow: 0 2px 8px rgb(0 0 0 / 0.15); -webkit-backdrop-filter: blur(8px); backdrop-filter: blur(8px); }
  .cuerpo { display: flex; flex-direction: column; gap: 12px; flex: 1; padding: 16px 16px 16px; }
  .dato { align-self: flex-start; padding: 4px 10px; border-radius: 999px; font-size: 0.75rem; font-weight: 500; background: var(--chip); box-shadow: inset 0 0 0 1px var(--chip-borde); }
  h3 { margin: 0; font-size: clamp(1.5rem, 2.4vw, 1.875rem); font-weight: 600; line-height: 1.15; letter-spacing: -0.03em; }
  p { margin: 0; line-height: 1.55; color: var(--suave); text-wrap: pretty; }
  .usa { list-style: none; margin: auto 0 0; padding: 4px 0 0; display: flex; flex-wrap: wrap; gap: 6px; }
  .usa li { padding: 4px 10px; border-radius: 8px; font-size: 0.8125rem; font-weight: 500; background: var(--chip); box-shadow: inset 0 0 0 1px var(--chip-borde); }
  @supports (animation-timeline: view()) {
    @media (prefers-reduced-motion: no-preference) {
      .foto img { scale: 1.18; animation: deriva linear both; animation-timeline: view(); animation-range: cover 0% cover 100%; }
    }
  }
  @keyframes deriva { from { translate: 0 -7%; } to { translate: 0 7%; } }
  @media (max-width: 960px) { .rejilla { grid-template-columns: 1fr 1fr; } .g, .g:nth-child(-n + 2) { grid-column: span 1; } .g:last-child { grid-column: 1 / -1; } }
  @media (max-width: 600px) { .rejilla { grid-template-columns: 1fr; } .g:nth-child(n) .foto { aspect-ratio: 16 / 10; } }
  @media (prefers-reduced-motion: reduce) { .g:hover, .g:hover .foto img { transform: none; } }
</style>
