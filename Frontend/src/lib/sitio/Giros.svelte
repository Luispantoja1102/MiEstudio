<script>
  // Para quién es: cinco fotos altas en fila; la que se toca (o recorre con el teclado) se abre y cuenta qué le resuelve a ese oficio.
  // En celular son una tira que se desliza con el dedo, todas abiertas.
  const giros = [
    { id: 'barberia', nombre: 'Barberías', texto: 'Citas de 30 a 45 minutos, una tras otra. Cada barbero ve su agenda y su comisión sale sola.', foto: 'Barberos atendiendo a sus clientes en una barbería' },
    { id: 'salon', nombre: 'Estéticas', texto: 'Tintes y tratamientos de duración distinta, con varias personas atendiendo a la vez sin empalmarse.', foto: 'Estilista secando el cabello de una clienta' },
    { id: 'unas', nombre: 'Uñas', texto: 'Dos o tres horas por clienta no se regalan: el lugar se aparta con anticipo.', foto: 'Manicurista trabajando en las uñas de una clienta' },
    { id: 'pestanas', nombre: 'Pestañas', texto: 'Las fórmulas y alergias quedan en su ficha, y un mensaje la invita a volver si deja de ir.', foto: 'Aplicación de extensiones de pestañas con pinzas' },
    { id: 'spa', nombre: 'Spas', texto: 'Paquetes de varias sesiones con el saldo de cada cliente siempre a la vista.', foto: 'Cabina de masaje lista para la siguiente sesión' }
  ];
  let abierto = $state(0);
</script>

<section id="para-quien" class="giros" aria-labelledby="t-giros">
  <div class="envoltura"><h2 id="t-giros" class="titulo">Hecho para quien vive de poner guapa a la gente.</h2></div>
  <ul>
    {#each giros as g, i (g.id)}
      <li class:on={abierto === i}>
        <button type="button" aria-expanded={abierto === i} onclick={() => (abierto = i)} onpointerenter={(e) => e.pointerType === 'mouse' && (abierto = i)} onfocus={() => (abierto = i)}>
          <img src="/img/giros/{g.id}.jpg" alt={g.foto} width="1200" height="806" loading="lazy" decoding="async" />
          <span class="pie"><b>{g.nombre}</b><span class="t"><span>{g.texto}</span></span></span>
        </button>
      </li>
    {/each}
  </ul>
</section>

<style>
  .giros { padding: clamp(80px, 11vw, 160px) 0 0; background: var(--carta); }
  .titulo { max-width: 16ch; }
  ul { list-style: none; display: flex; gap: 8px; margin: 56px 0 0; padding: 0 8px; }
  li { flex: 1 1 0; min-width: 0; transition: flex-grow 700ms var(--ease); }
  li.on { flex-grow: 4.2; }
  button { position: relative; display: flex; flex-direction: column; width: 100%; height: clamp(440px, 46vw, 640px); padding: 0; overflow: clip; border: 0; border-radius: 16px; background: var(--noche); color: #fff; font: inherit; text-align: left; cursor: pointer; }
  img { flex: 1; min-height: 0; width: 100%; object-fit: cover; filter: grayscale(1) brightness(0.8); transition: filter 700ms var(--ease); }
  .on img { filter: none; }
  .pie { flex: none; display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: baseline; gap: 4px 32px; min-height: 104px; padding: 20px 24px; transition: background-color 500ms var(--ease); }
  .on .pie { background: var(--bermellon); }
  b { font-size: clamp(1.125rem, 1.7vw, 1.75rem); font-weight: 600; letter-spacing: -0.03em; white-space: nowrap; }
  .t { overflow: hidden; opacity: 0; transition: opacity 200ms var(--ease); }
  .t span { display: block; width: min(46ch, 34vw); line-height: 1.5; color: rgb(255 255 255 / 0.9); }
  .on .t { opacity: 1; transition: opacity 400ms var(--ease) 300ms; }
  button:focus-visible { outline: 3px solid var(--bermellon); outline-offset: 3px; }
  @media (max-width: 860px) {
    ul { gap: 12px; margin-top: 40px; padding: 0 16px; overflow-x: auto; scroll-snap-type: x mandatory; scrollbar-width: none; }
    li, li.on { flex: 0 0 82%; scroll-snap-align: center; }
    button { height: 460px; }
    img { filter: none; }
    .pie { grid-template-columns: minmax(0, 1fr); align-content: start; min-height: 148px; background: var(--bermellon); }
    .t, .on .t { opacity: 1; }
    .t span { width: auto; }
    b { font-size: 1.375rem; }
  }
</style>
