<script>
  import { revelar } from './revelar.js';
  // Dos filas de fotos que se desplazan en sentidos opuestos mientras se hace scroll.
  // Animación ligada al scroll con CSS (animation-timeline: view()), sin listeners. Si el navegador no la soporta
  // o se pidió reducir movimiento, las filas se quedan quietas.
  const a = [
    ['navaja', 'Barbero afeitando con navaja'],
    ['salon', 'Estilista secando el cabello de una clienta'],
    ['joyas', 'Uñas largas decoradas con pedrería'],
    ['facial', 'Tratamiento facial con mascarilla'],
    ['tijeras', 'Corte con tijeras de entresacar'],
    ['pestanas', 'Extensiones de pestañas']
  ];
  const b = [
    ['maquillaje', 'Maquillista aplicando sombra'],
    ['corte', 'Estilista aplicando tinte'],
    ['masaje', 'Masaje de espalda en cabina'],
    ['frances', 'Uñas con diseño francés'],
    ['interior2', 'Salón con tocadores y espejos'],
    ['unas', 'Manicurista trabajando']
  ];
</script>

<section class="galeria" aria-labelledby="t-galeria">
  <div class="envoltura">
    <header use:revelar>
      <p class="rotulo">Un sistema, muchos oficios</p>
      <h2 id="t-galeria" class="titulo">Corte, color, uñas, pestañas o masaje: cada servicio con su tiempo y su precio.</h2>
    </header>
  </div>
  <div class="filas">
    <ul class="fila ida">
      {#each a as [f, alt]}<li><img src="/img/galeria/{f}.jpg" {alt} width="640" height="854" loading="lazy" decoding="async" /></li>{/each}
    </ul>
    <ul class="fila vuelta">
      {#each b as [f, alt]}<li><img src="/img/galeria/{f}.jpg" {alt} width="640" height="854" loading="lazy" decoding="async" /></li>{/each}
    </ul>
  </div>
</section>

<style>
  .galeria { padding: clamp(64px, 9vw, 120px) 0; overflow: clip; }
  header { max-width: 760px; }
  .filas { margin-top: 48px; display: grid; gap: 16px; }
  .fila { list-style: none; margin: 0; padding: 0; display: flex; gap: 16px; width: max-content; }
  .vuelta { margin-left: -240px; }
  li { flex: none; width: clamp(180px, 22vw, 300px); aspect-ratio: 3 / 4; padding: 6px; border-radius: 20px; background: var(--carta); border: 1px solid var(--linea); box-shadow: var(--sombra); }
  li:nth-child(even) { aspect-ratio: 4 / 4.6; align-self: center; }
  img { display: block; width: 100%; height: 100%; object-fit: cover; border-radius: 14px; }

  @supports (animation-timeline: view()) {
    @media (prefers-reduced-motion: no-preference) {
      .fila { animation: linear both; animation-timeline: view(); animation-range: cover 0% cover 100%; }
      .ida { animation-name: ida; }
      .vuelta { animation-name: vuelta; }
    }
  }
  @keyframes ida { from { transform: translateX(4%); } to { transform: translateX(-22%); } }
  @keyframes vuelta { from { transform: translateX(-18%); } to { transform: translateX(6%); } }
</style>
