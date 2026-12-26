<script>
  import { onMount } from 'svelte';
  // El beneficio en una frase grande. Cada palabra pasa de tenue a tinta completa al cruzar la línea media de la pantalla,
  // en orden de lectura (IntersectionObserver por palabra; nunca un listener de scroll). Con «reducir movimiento» se ve completa.
  const frase = 'Tu agenda llena, tu caja cuadrada y tus clientes de regreso. Todo desde el mismo lugar.';
  const palabras = frase.split(' ');
  let raiz;
  onMount(() => {
    const els = [...raiz.querySelectorAll('.p')];
    if (matchMedia('(prefers-reduced-motion: reduce)').matches || !('IntersectionObserver' in window)) {
      els.forEach((e) => e.classList.add('on'));
      return;
    }
    const io = new IntersectionObserver(
      (entradas) => entradas.forEach((e) => {
        if (e.isIntersecting) { e.target.classList.add('on'); io.unobserve(e.target); }
      }),
      { rootMargin: '0px 0px -42% 0px' }
    );
    els.forEach((e) => io.observe(e));
    return () => io.disconnect();
  });
</script>

<section class="lema" aria-label="Lo que cambia con Barbella">
  <div class="envoltura">
    <p class="frase sd-der" bind:this={raiz}>
      <span class="sr">{frase}</span>
      <span aria-hidden="true">{#each palabras as w}<span class="p">{w}</span>{' '}{/each}</span>
    </p>
  </div>
</section>

<style>
  .lema { padding: clamp(80px, 12vw, 160px) 0; overflow-x: clip; }
  .frase { margin: 0; max-width: 18ch; font-family: var(--display); font-stretch: var(--ancho); font-weight: 700; font-size: clamp(2.25rem, 6vw, 4.5rem); line-height: 1.05; letter-spacing: -0.03em; text-wrap: balance; }
  .p { color: rgb(var(--ink-rgb) / 0.22); transition: color 900ms var(--ease); }
  :global(.p.on) { color: var(--tinta); }
</style>
