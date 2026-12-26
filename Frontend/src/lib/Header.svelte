<script>
  import Logo from '$lib/Logo.svelte';
  let { children } = $props();
</script>

<header class="sobre-tinta">
  <div class="container bar">
    <Logo />
    <nav aria-label="Principal">
      {@render children?.()}
    </nav>
  </div>
</header>

<style>
  header { --logo: var(--ink-text); background: var(--ink); color: var(--ink-text); }
  header :global(.logo) { color: var(--ink-text); }
  .bar { display: flex; align-items: center; justify-content: space-between; gap: 12px; min-height: 64px; }
  nav { display: flex; align-items: center; gap: 8px; }
</style>
