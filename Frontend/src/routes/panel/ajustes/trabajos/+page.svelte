<script>
  import Ajuste from '$lib/Ajuste.svelte';
  import WorkPhotos from '$lib/WorkPhotos.svelte';
</script>

<Ajuste id="trabajos" title="Fotos de mis trabajos" value="Hasta 5, para la página del negocio">
  <p class="ayuda">Sube solo fotos en las que la persona te haya dado permiso de publicarlas.</p>
  <WorkPhotos />
</Ajuste>
