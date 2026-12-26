<script>
  import '@fontsource-variable/geist/wght.css';
  import '../app.css';
  import { onMount } from 'svelte';
  import UpdateBanner from '$lib/UpdateBanner.svelte';
  import LegalModal from '$lib/legal/LegalModal.svelte';
  import Avisos from '$lib/ui/Avisos.svelte';
  import Confirmar from '$lib/ui/Confirmar.svelte';
  import { initTheme } from '$lib/theme.svelte.js';

  let { children } = $props();
  onMount(initTheme);
</script>

{@render children()}
<UpdateBanner />
<LegalModal />
<Avisos />
<Confirmar />
