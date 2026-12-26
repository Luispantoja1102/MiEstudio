<script>
  import { legalLink } from '$lib/legal/legal.svelte.js';
  import Logo from '$lib/Logo.svelte';
</script>

<section class="final" aria-labelledby="t-final">
  <h2 id="t-final" class="letra"><span>Empieza</span> <span>hoy</span></h2>
  <p>Crea tu cuenta, registra tus servicios y comparte tu enlace. 14 días con todo incluido, sin tarjeta.</p>
  <div class="acciones"><a class="btn" href="/registro">Crear mi cuenta gratis</a><a class="link" href="/login">Ya tengo cuenta</a></div>
</section>

<footer class="pie sobre-noche">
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
  .final { padding: clamp(112px, 14vw, 208px) 16px clamp(96px, 11vw, 160px); text-align: center; }
  .final .letra.letra { line-height: 0.98; font-size: clamp(6rem, 15vw, 14rem); margin-bottom: clamp(40px, 5vw, 72px); }
  @media (min-width: 700px) { .final .letra.letra { white-space: nowrap; } .final .letra.letra span { display: inline; } }
  .final p { margin: 0 auto 28px; max-width: 44ch; font-size: 1.25rem; font-weight: 600; line-height: 1.45; text-wrap: balance; }
  .acciones { display: flex; flex-wrap: wrap; justify-content: center; align-items: center; gap: 16px 32px; }

  .pie { padding: 64px 0 32px; }
  .cols { display: grid; grid-template-columns: minmax(0, 2fr) repeat(3, minmax(0, 1fr)); gap: 40px; }
  .marca p { margin: 16px 0 0; max-width: 36ch; font-size: 0.875rem; line-height: 1.6; color: var(--tinta-suave); }
  .pie :global(.logo) { color: var(--tinta); }
  h3 { margin: 0 0 12px; font-size: 0.875rem; font-weight: 500; color: var(--tinta-suave); }
  nav { display: grid; align-content: start; gap: 2px; }
  nav a { display: inline-flex; align-items: center; min-height: 36px; color: var(--tinta); text-decoration: none; font-size: 0.875rem; }
  nav a:hover { color: var(--activo); text-decoration: underline; text-underline-offset: 4px; }
  .copy { margin: 48px 0 0; padding-top: 24px; border-top: 1px solid var(--linea); font-size: 0.8125rem; color: var(--tinta-suave); }
  .copy a { color: inherit; text-decoration: underline; text-underline-offset: 3px; }
  @media (max-width: 860px) { .cols { grid-template-columns: 1fr 1fr; } .marca { grid-column: 1 / -1; } }
</style>
