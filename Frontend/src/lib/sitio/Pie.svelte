<script>
  import { legalLink } from '$lib/legal/legal.svelte.js';
  import Logo from '$lib/Logo.svelte';
  // Pie: la marca en grande y los enlaces en columnas con la línea de la agenda, de noche.
  const columnas = [
    ['Producto', [['Funciones', '#funciones'], ['Para quién', '#para-quien'], ['Precios', '#precios'], ['Preguntas', '#preguntas']]],
    ['Tu cuenta', [['Crear cuenta', '/registro'], ['Entrar', '/login'], ['Recuperar contraseña', '/olvide']]],
    ['Legal', [['Aviso de privacidad', '/privacidad', 'privacidad'], ['Términos', '/terminos', 'terminos']]]
  ];
</script>

<footer class="pie sobre-celeste">
  <div class="dentro">
    <div class="firma">
      <Logo />
      <p>Agenda, reservas y caja para barberías, estéticas, uñas, pestañas y spas.</p>
    </div>
    <div class="columnas">
      {#each columnas as [titulo, enlaces]}
        <nav aria-label={titulo}>
          <h3>{titulo}</h3>
          {#each enlaces as [l, h, legal]}<a href={h} onclick={legal ? (e) => legalLink(e, legal) : undefined}>{l}</a>{/each}
        </nav>
      {/each}
    </div>
    <p class="copia"><span>© {new Date().getFullYear()} Barbella. Hecho en México.</span><span>Un producto de <a href="https://www.hyperionmkt.com/">Hyperion Software</a></span></p>
  </div>
</footer>

<style>
  .dentro { max-width: 1800px; margin: 0 auto; padding: clamp(64px, 7vw, 112px) clamp(16px, 3.4vw, 48px) 28px; }
  .firma { display: flex; flex-wrap: wrap; align-items: end; justify-content: space-between; gap: 24px 48px; }
  .firma :global(.logo) { gap: 0.16em; font-size: clamp(3.25rem, 9vw, 8.5rem); line-height: 1; color: var(--tinta); }
  .firma :global(.mark svg) { width: 0.98em; height: 0.98em; }
  .firma :global(.logo .word) { font-size: 1em; letter-spacing: -0.045em; }
  .firma p { margin: 0 0 0.6em; max-width: 30ch; font-size: 1.125rem; line-height: 1.5; color: var(--tinta-suave); text-wrap: balance; }

  .columnas { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 40px 24px; margin-top: clamp(48px, 5.5vw, 88px); }
  nav { display: grid; align-content: start; justify-items: start; padding-top: 20px; border-top: 3px solid var(--activo); }
  h3 { margin: 0 0 8px; font-size: 1rem; font-weight: 600; color: var(--tinta-suave); }
  nav a { display: inline-flex; align-items: center; min-height: 44px; color: var(--tinta); font-size: 1.25rem; font-weight: 700; letter-spacing: -0.015em; text-decoration: none; transition: color 200ms var(--ease); }
  nav a:hover { color: var(--activo); text-decoration: underline; text-decoration-thickness: 2px; text-underline-offset: 6px; }

  .copia { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 6px 32px; margin: clamp(48px, 5vw, 80px) 0 0; font-size: 0.9375rem; color: var(--tinta-suave); }
  .copia a { color: var(--tinta); text-decoration: underline; text-underline-offset: 4px; }
  .copia a:hover { color: var(--activo); }
  @media (max-width: 700px) {
    .columnas { grid-template-columns: 1fr 1fr; gap: 40px 16px; }
    nav:last-child { grid-column: 1 / -1; }
    nav a { font-size: 1.125rem; }
  }
</style>
