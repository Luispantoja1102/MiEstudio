<script>
  // Logo de Barbella: una «B» cuyo trazo vertical es la hoja de unas tijeras (con su tornillo en rosa) y cuyas curvas
  // son los aros de los dedos. Sirve igual para barbería, salón, uñas o spa. Mismo dibujo en static/favicon.svg.
  // href: a dónde lleva el logo. Dentro de la plataforma debe volver al panel, no a la página de inicio.
  // onDark: solo cambia el color de la palabra; el cuadro vino se ve igual sobre cualquier fondo.
  import '@fontsource-variable/geist/wght.css';
  let { href = '/', onDark = false } = $props();
</script>

<a class="logo" class:on-dark={onDark} {href} aria-label="Barbella, inicio">
  <span class="mark" aria-hidden="true">
    <svg viewBox="0 0 32 32" width="28" height="28" fill="none">
      <path d="M9.8 28.6V8.4c0-2.6.7-4.6 2-6 1.3 1.4 2 3.4 2 6v20.2Z" fill="#fff" />
      <path d="M11.8 10.4h4a3.5 3.5 0 0 1 0 7h-4m0 0h4.9a5.5 5.5 0 0 1 0 11h-4.9" stroke="#fff" stroke-width="3.2" stroke-linejoin="round" />
      <circle cx="11.8" cy="17.4" r="1.8" fill="#e7a2ad" stroke="#8b2e3c" stroke-width="1" />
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
    background: #8b2e3c;
    box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.16), 0 1px 2px rgb(60 12 20 / 0.3);
  }
  .word { font-family: 'Geist Variable', system-ui, sans-serif; font-weight: 600; font-size: 1.3rem; letter-spacing: -0.04em; }
  .on-dark { color: #f8f6f2; }
</style>
