<script>
  import { page } from '$app/state';
  import PublicLayout from '$lib/PublicLayout.svelte';
  const missing = $derived(page.status === 404);
</script>

<PublicLayout title={missing ? 'No encontramos esta página' : 'Algo falló de nuestro lado'} subtitle={missing ? 'Puede que el enlace esté incompleto o que la página ya no exista.' : 'Vuelve a intentarlo en un momento. Tu información está a salvo.'}>
  <div class="acts">
    {#if !missing}<button class="btn" onclick={() => location.reload()}>Reintentar</button>{/if}
    <a class="btn" class:ghost={!missing} href="/panel">Ir a mi panel</a>
    <a class="btn ghost" href="/">Ir al inicio</a>
  </div>
</PublicLayout>

<style>
  .acts { display: flex; flex-wrap: wrap; gap: 8px; }
</style>
