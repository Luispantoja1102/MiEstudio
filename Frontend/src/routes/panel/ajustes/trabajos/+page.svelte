<script>
  import WorkPhotos from '$lib/WorkPhotos.svelte';
  import PageHeader from '$lib/ui/PageHeader.svelte';
  import Surface from '$lib/ui/Surface.svelte';
</script>

<PageHeader title="Mis trabajos" description="Hasta 5 fotos de tu trabajo para mostrar en la página pública." />

<div class="stack">
  <Surface>
    <WorkPhotos />
  </Surface>
  <p class="meta">Se muestran en la página pública de tu negocio cuando el administrador enciende «Mostrar al equipo y sus trabajos» en Ajustes → Página pública. Sube solo fotos en las que la persona que aparece te haya dado permiso de publicarlas.</p>
</div>

<style>
  .stack { display: grid; gap: 16px; max-width: 680px; }
  .meta { margin: 0; color: var(--muted); font-size: 0.9rem; line-height: 1.5; }
</style>
