<script>
  // Logo de Barbella: una hoja de agenda con bigote (el bigote es un hueco, deja ver el fondo). Mismo dibujo en
  // static/favicon.svg y static/apple-touch-icon.png.
  // href: a dónde lleva el logo. Dentro de la plataforma debe volver al panel, no a la página de inicio.
  // onDark: símbolo y palabra en claro. Otra opción es definir --logo en el contenedor (así lo hacen la barra y el pie).
  import '@fontsource-variable/figtree/wght.css';
  let { href = '/', onDark = false } = $props();
</script>

<a class="logo" class:on-dark={onDark} {href} aria-label="Barbella, inicio">
  <span class="mark" aria-hidden="true">
    <svg viewBox="0 0 32 32" width="34" height="34" fill="none">
      <path fill="currentColor" fill-rule="evenodd" d="M10 5.5h12a6.5 6.5 0 0 1 6.5 6.5v10a6.5 6.5 0 0 1-6.5 6.5H10A6.5 6.5 0 0 1 3.5 22V12A6.5 6.5 0 0 1 10 5.5ZM16 16.18C16.84 14.64 18.38 14.07 19.85 14.71C21.67 15.47 22.51 17.44 24.05 17.44C25.03 17.44 25.66 16.8 25.87 15.76C26.36 18.55 24.4 21 21.25 21C18.8 21 16.91 20.02 16 18.62C15.09 20.02 13.2 21 10.75 21C7.6 21 5.64 18.55 6.13 15.76C6.34 16.8 6.97 17.44 7.95 17.44C9.49 17.44 10.33 15.47 12.15 14.71C13.62 14.07 15.16 14.64 16 16.18Z" />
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
