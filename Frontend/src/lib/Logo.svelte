<script>
  // Logo de Barbella: una hoja de agenda; adentro, dos pétalos que forman un bigote (barbería y belleza) y una gota de aceite (spa).
  // Los pétalos y la gota son huecos: dejan ver el fondo. Mismo dibujo en
  // static/favicon.svg y static/apple-touch-icon.png.
  // href: a dónde lleva el logo. Dentro de la plataforma debe volver al panel, no a la página de inicio.
  // onDark: símbolo y palabra en claro. Otra opción es definir --logo en el contenedor (así lo hacen la barra y el pie).
  import '@fontsource-variable/figtree/wght.css';
  let { href = '/', onDark = false } = $props();
</script>

<a class="logo" class:on-dark={onDark} {href} aria-label="Barbella, inicio">
  <span class="mark" aria-hidden="true">
    <svg viewBox="0 0 32 32" width="34" height="34" fill="none">
      <path fill="currentColor" fill-rule="evenodd" d="M10 5.5h12a6.5 6.5 0 0 1 6.5 6.5v10a6.5 6.5 0 0 1-6.5 6.5H10A6.5 6.5 0 0 1 3.5 22V12A6.5 6.5 0 0 1 10 5.5ZM16 20.4c-1.92 -2.88 -5.76 -3.84 -10.08 -1.44 0.48 4.8 5.76 6.72 10.08 2.88 4.32 3.84 9.6 1.92 10.08 -2.88 -4.32 -2.4 -8.16 -1.44 -10.08 1.44ZM16 10.2C16.86 11.9 18.45 12.72 18.45 14.55A2.45 2.45 0 0 1 13.55 14.55C13.55 12.72 15.14 11.9 16 10.2Z" />
      <path stroke="currentColor" stroke-width="3.3" stroke-linecap="round" d="M10.65 4.15v4M21.35 4.15v4" />
    </svg>
  </span>
  <span class="word">Barbella</span>
</a>

<style>
  .logo { display: inline-flex; align-items: center; gap: 10px; color: var(--text); text-decoration: none; }
  .mark { display: grid; place-items: center; color: var(--logo, #0d4f36); }
  .word { font-family: 'Figtree Variable', system-ui, sans-serif; font-weight: 800; font-size: 1.3rem; letter-spacing: -0.03em; }
  .on-dark { --logo: #f8f6f2; color: #f8f6f2; }
</style>
