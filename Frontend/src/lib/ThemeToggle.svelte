<script>
  import Icon from '$lib/Icon.svelte';
  import { theme, toggleTheme } from '$lib/theme.svelte.js';

  const label = $derived(theme.name === 'dark' ? 'Cambiar a tema claro' : 'Cambiar a tema oscuro');
</script>

<button class="icon-btn" onclick={toggleTheme} aria-label={label} title={label}>
  <Icon name={theme.name === 'dark' ? 'sun' : 'moon'} />
</button>
