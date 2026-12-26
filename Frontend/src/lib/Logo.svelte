<script>
  // Logo de Barbella: el poste de barbería con franjas vino y rosa, sobre un cuadro blanco. Mismo dibujo en
  // static/favicon.svg y static/apple-touch-icon.png.
  // href: a dónde lleva el logo. Dentro de la plataforma debe volver al panel, no a la página de inicio.
  // onDark: solo cambia el color de la palabra; el cuadro blanco se ve igual sobre cualquier fondo.
  import '@fontsource-variable/geist/wght.css';
  let { href = '/', onDark = false } = $props();
</script>

<a class="logo" class:on-dark={onDark} {href} aria-label="Barbella, inicio">
  <span class="mark" aria-hidden="true">
    <svg viewBox="0 0 32 32" width="34" height="34">
      <g transform="translate(16 16) scale(1.12) translate(-16 -16)"><rect x="11.4" y="9.6" width="9.2" height="12.8" fill="#fff"/><path d="M11.4 10.4L20.6 6.8V9.1L11.4 12.7Z" fill="#8b2e3c"/><path d="M11.4 13.9L20.6 10.3V12.6L11.4 16.2Z" fill="#e7a2ad"/><path d="M11.4 17.4L20.6 13.8V16.1L11.4 19.7Z" fill="#8b2e3c"/><path d="M11.4 20.9L20.6 17.3V19.6L11.4 23.2Z" fill="#e7a2ad"/><path d="M11.4 24.4L20.6 20.8V23.1L11.4 26.7Z" fill="#8b2e3c"/><path d="M13.2 10.4v11.2" stroke="#fff" stroke-width="1" stroke-linecap="round" opacity=".9"/><rect x="8" y="2" width="16" height="7.6" fill="#fff"/><rect x="8" y="22.4" width="16" height="8" fill="#fff"/><rect x="11.4" y="9.6" width="9.2" height="12.8" fill="none" stroke="#2a1a1d" stroke-width="1"/><path d="M11.2 7.6a4.8 4.4 0 0 1 9.6 0Z" fill="#2a1a1d"/><circle cx="14.4" cy="5.6" r=".9" fill="#fff" opacity=".85"/><rect x="9.8" y="7.4" width="12.4" height="2.4" rx="1.2" fill="#2a1a1d"/><rect x="9.8" y="22.2" width="12.4" height="2.4" rx="1.2" fill="#2a1a1d"/><path d="M11.2 24.4a4.8 4.4 0 0 0 9.6 0Z" fill="#2a1a1d"/></g>
    </svg>
  </span>
  <span class="word">Barbella</span>
</a>

<style>
  .logo { display: inline-flex; align-items: center; gap: 10px; color: var(--text); text-decoration: none; }
  .mark {
    display: grid;
    place-items: center;
    width: 38px;
    height: 38px;
    border-radius: 10px;
    background: #fff;
    box-shadow: inset 0 0 0 1px rgb(42 26 29 / 0.14), 0 1px 2px rgb(42 26 29 / 0.16);
  }
  .word { font-family: 'Geist Variable', system-ui, sans-serif; font-weight: 600; font-size: 1.3rem; letter-spacing: -0.04em; }
  .on-dark { color: #f8f6f2; }
</style>
