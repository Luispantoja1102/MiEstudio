<script>
  // Sección de formulario: título y explicación a la izquierda, campos a la derecha. Se apila cuando el ESPACIO DISPONIBLE es angosto
  // (consulta de contenedor, no de pantalla): dentro del menú de Ajustes el contenido es mucho más estrecho que la ventana.
  let { title, description = '', children, actions } = $props();
</script>

<section class="fs">
  <div class="form-section">
    <div class="intro">
      <h2>{title}</h2>
      {#if description}<p>{description}</p>{/if}
    </div>
    <div class="body">
      {@render children?.()}
      {#if actions}<div class="acts">{@render actions()}</div>{/if}
    </div>
  </div>
</section>

<style>
  /* suelta en una página es una tarjeta; dentro de una Surface, solo un bloque separado por un filete */
  .fs { container-type: inline-size; margin-bottom: 16px; padding: 0 24px; background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius); box-shadow: var(--card-shadow); }
  :global(.surface) .fs { margin: 0; padding: 0; background: none; border: 0; border-top: 1px solid var(--border); border-radius: 0; box-shadow: none; }
  :global(.surface) .fs:first-of-type { border-top: 0; }
  .form-section { display: grid; gap: 16px 40px; padding: 24px 0; }
  :global(.surface) .fs:first-of-type .form-section { padding-top: 0; }
  h2 { margin: 0; font-size: 1.0625rem; letter-spacing: -0.02em; }
  p { margin: 4px 0 0; color: var(--muted); font-size: 0.875rem; }
  .body { min-width: 0; }
  .body > :global(.field:last-child) { margin-bottom: 0; }
  .acts { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 16px; }
  @container (min-width: 720px) { .form-section { grid-template-columns: minmax(200px, 1fr) minmax(0, 2fr); } }
  @media (max-width: 560px) { .fs { padding: 0 16px; } }
</style>
