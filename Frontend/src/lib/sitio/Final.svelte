<script>
  import { legalLink } from '$lib/legal/legal.svelte.js';
  import Logo from '$lib/Logo.svelte';
  import { revelar } from './revelar.js';
</script>

<section class="final" aria-labelledby="t-final">
  <div class="envoltura">
  <div class="caja sd-entra">
    <div class="foto" aria-hidden="true"><img src="/img/galeria/interior2.jpg" alt="" width="640" height="854" loading="lazy" decoding="async" /></div>
    <div class="texto">
    <h2 id="t-final" class="titulo">Mañana abres con la agenda llena.</h2>
    <p class="entrada">Crea tu cuenta, da de alta tus servicios y comparte tu enlace hoy mismo. 14 días con todo incluido, sin tarjeta.</p>
    <div class="acciones">
      <a class="btn" href="/registro">Crear mi cuenta gratis</a>
      <a class="link" href="/login">Ya tengo cuenta</a>
    </div>
    </div>
  </div>
  </div>
</section>

<footer class="pie">
  <div class="envoltura cols">
    <div class="marca">
      <Logo />
      <p>Agenda, caja y reservas para barberías, estéticas, salones de uñas, pestañas y spas. Hecho en México.</p>
    </div>
    <nav aria-label="Producto"><h3>Producto</h3><a href="#funciones">Funciones</a><a href="#para-quien">Para quién</a><a href="#precios">Precios</a><a href="#preguntas">Preguntas</a></nav>
    <nav aria-label="Cuenta"><h3>Cuenta</h3><a href="/registro">Crear cuenta</a><a href="/login">Iniciar sesión</a></nav>
    <nav aria-label="Legal"><h3>Legal</h3><a href="/privacidad" onclick={(e) => legalLink(e, 'privacidad')}>Aviso de privacidad</a><a href="/terminos" onclick={(e) => legalLink(e, 'terminos')}>Términos</a></nav>
  </div>
  <div class="envoltura"><p class="copy">© {new Date().getFullYear()} Barbella · Un producto de <a href="https://www.hyperionmkt.com/">Hyperion Software</a></p></div>
</footer>

<style>
  .final { padding: clamp(48px, 8vw, 96px) 0; background: var(--carta); }
  .caja { position: relative; overflow: clip; padding: clamp(40px, 7vw, 96px); border-radius: 28px; background: var(--bermellon); color: #fff; --tinta: #fff; box-shadow: var(--sombra-alta), inset 0 1px 0 rgb(255 255 255 / 0.12); }
    .caja { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 0.7fr); gap: 48px; align-items: center; }
  .foto { position: relative; align-self: stretch; min-height: 360px; margin: calc(-1 * clamp(40px, 7vw, 96px)) calc(-1 * clamp(40px, 7vw, 96px)) calc(-1 * clamp(40px, 7vw, 96px)) 0; overflow: clip; order: 2; }
  .foto img { position: absolute; inset: -12% 0; width: 100%; height: 124%; object-fit: cover; filter: grayscale(1) contrast(1.05); mix-blend-mode: luminosity; opacity: 0.9; }
  @supports (animation-timeline: view()) {
    @media (prefers-reduced-motion: no-preference) {
      .foto img { animation: subir linear both; animation-timeline: view(); animation-range: cover 0% cover 100%; }
    }
  }
  @keyframes subir { from { transform: translateY(-8%); } to { transform: translateY(8%); } }
  @media (max-width: 860px) { .caja { grid-template-columns: 1fr; } .foto { order: -1; min-height: 220px; margin: calc(-1 * clamp(40px, 7vw, 96px)) calc(-1 * clamp(40px, 7vw, 96px)) 0; } }
  .final .caja .titulo { max-width: 14ch; font-size: clamp(2.25rem, 5.5vw, 4rem); color: #fff; }
  .final .caja .entrada { color: rgb(255 255 255 / 0.85); }
  .acciones { margin-top: 40px; display: flex; flex-wrap: wrap; align-items: center; gap: 16px 32px; }
  .final .acciones .btn { background: #fff; color: var(--bermellon); }
  .final .acciones .btn:hover { background: var(--rubor); }
  .final .acciones .link { color: #fff; }
  .final :global(a:focus-visible) { outline-color: #fff; }

  .pie { padding: 64px 0 32px; background: var(--noche); color: #efe6dc; }
  .cols { display: grid; grid-template-columns: minmax(0, 2fr) repeat(3, minmax(0, 1fr)); gap: 40px; }
  .marca p { margin: 16px 0 0; max-width: 36ch; font-size: 0.875rem; line-height: 1.6; color: #b9ada2; }
  .pie :global(.logo) { --logo: #efe6dc; color: #efe6dc; }
  h3 { margin: 0 0 12px; font-size: 0.75rem; font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase; color: #c9a86a; }
  nav { display: grid; align-content: start; gap: 2px; }
  nav a { display: inline-flex; align-items: center; min-height: 36px; color: #efe6dc; text-decoration: none; font-size: 0.875rem; }
  nav a:hover { color: #fff; text-decoration: underline; text-underline-offset: 4px; }
  .copy { margin: 48px 0 0; padding-top: 24px; border-top: 1px solid rgb(239 230 220 / 0.15); font-size: 0.8125rem; color: #b9ada2; }
  .copy a { color: inherit; text-decoration: underline; text-underline-offset: 3px; }
  @media (max-width: 860px) { .cols { grid-template-columns: 1fr 1fr; } .marca { grid-column: 1 / -1; } }
</style>
