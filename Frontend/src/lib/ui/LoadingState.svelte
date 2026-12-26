<script>
  // Mientras llegan los datos: siluetas de lo que va a aparecer, no un círculo girando. rows: cuántas filas simular.
  let { label = 'Cargando…', compact = false, rows = 4 } = $props();
</script>

<div class="loading" class:compact role="status">
  <span class="sr-only">{label}</span>
  {#each Array(compact ? 1 : rows) as _, i}
    <div class="r" aria-hidden="true" style="--i: {i}"><i class="a"></i><span><i class="b"></i><i class="c"></i></span></div>
  {/each}
</div>

<style>
  .loading { display: grid; gap: 4px; padding: 16px; }
  .compact { padding: 8px 0; }
  .r { display: flex; align-items: center; gap: 14px; padding: 12px 0; }
  .r span { flex: 1; display: grid; gap: 8px; }
  i { display: block; border-radius: 6px; background: color-mix(in srgb, var(--text) 8%, transparent); animation: late 1.4s ease-in-out calc(var(--i) * 120ms) infinite; }
  .a { flex: none; width: 40px; height: 40px; border-radius: 12px; }
  .b { width: 38%; height: 12px; }
  .c { width: 62%; height: 10px; }
  @keyframes late { 50% { opacity: 0.45; } }
</style>
