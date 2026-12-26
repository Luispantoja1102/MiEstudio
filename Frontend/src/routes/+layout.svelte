<script>
  import '@fontsource-variable/figtree/wght.css';
  import '@fontsource/molle/400-italic.css';
  import '../app.css';
  import UpdateBanner from '$lib/UpdateBanner.svelte';
  import LegalModal from '$lib/legal/LegalModal.svelte';
  import Avisos from '$lib/ui/Avisos.svelte';
  import Confirmar from '$lib/ui/Confirmar.svelte';
  import { initTheme } from '$lib/theme.svelte.js';

  let { children } = $props();
  if (typeof document !== 'undefined') initTheme(); // antes de pintar, para que no parpadee
</script>

{@render children()}
<UpdateBanner />
<LegalModal />
<Avisos />
<Confirmar />
