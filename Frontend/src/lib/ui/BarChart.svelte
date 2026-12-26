<script>
  // Barras simples con datos reales. items: [{ id, label, value, formattedValue }]; orientation: 'vertical' | 'horizontal'.
  // La barra seleccionada (selectedId) va en el acento; las demás, en un tono suave. En vertical, el valor se lee en la seleccionada
  // y en las demás al pasar el cursor o enfocarlas (values: siempre a la vista). No dibuja nada si no hay datos.
  let { label, items, orientation = 'vertical', selectedId = null, values = false } = $props();
  const max = $derived(Math.max(1, ...items.map((i) => i.value)));
</script>

{#if items.length}
  <ul class="chart {orientation}" class:values aria-label={label}>
    {#each items as it, i (it.id)}
      <li class:sel={it.id === selectedId} style="--v: {Math.max(1.5, (it.value / max) * 100)}%; --i: {i}">
        <span class="val">{it.formattedValue ?? it.value}</span>
        <span class="track" aria-hidden="true"><span class="bar"></span></span>
        <span class="lbl">{it.label}</span>
      </li>
    {/each}
  </ul>
{/if}

<style>
  .chart { list-style: none; margin: 0; padding: 0; display: flex; font-variant-numeric: tabular-nums lining-nums; }
  li { position: relative; display: grid; min-width: 0; font-size: 0.8125rem; }
  .bar { display: block; background: color-mix(in srgb, var(--accent) 22%, var(--surface)); transition: background-color var(--dur-ui) var(--ease); }
  li:hover .bar { background: color-mix(in srgb, var(--accent) 45%, var(--surface)); }
  .sel .bar, .sel:hover .bar { background: var(--accent); }
  .val { font-weight: 600; white-space: nowrap; }
  .lbl { color: var(--muted); }
  .sel .lbl { color: var(--text); font-weight: 600; }

  .vertical { align-items: end; gap: 8px; height: 220px; }
  .vertical li { flex: 1; grid-template-columns: minmax(0, 1fr); grid-template-rows: auto 1fr auto; justify-items: center; gap: 6px; height: 100%; }
  .vertical .track { display: flex; align-items: end; justify-content: center; width: 100%; height: 100%; }
  .vertical .bar { width: 100%; max-width: 52px; height: var(--v); min-height: 4px; border-radius: 8px; transform-origin: bottom; animation: crece 700ms var(--ease) calc(var(--i) * 45ms) both; }
  .vertical .val { font-size: 0.8rem; opacity: 0; transition: opacity var(--dur-ui) var(--ease); }
  .vertical .sel .val, .vertical li:hover .val, .values .val { opacity: 1; }
  .vertical:has(li:hover) .sel:not(:hover) .val { opacity: 0; }
  .values:has(li:hover) .sel:not(:hover) .val { opacity: 1; }
  @keyframes crece { from { transform: scaleY(0); } }

  .horizontal { flex-direction: column; gap: 14px; }
  .horizontal li { grid-template-columns: 1fr auto; gap: 6px 12px; font-size: 0.9rem; }
  .horizontal .lbl { order: 1; color: var(--text); font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .horizontal .val { order: 2; }
  .horizontal .track { order: 3; grid-column: 1 / -1; height: 8px; border-radius: 4px; background: var(--surface-2); }
  .horizontal .bar { width: var(--v); height: 100%; border-radius: 4px; background: color-mix(in srgb, var(--accent) 62%, var(--surface)); transform-origin: left; animation: crece-x 700ms var(--ease) calc(var(--i) * 45ms) both; }
  .horizontal li:first-child .bar { background: var(--accent); }
  @keyframes crece-x { from { transform: scaleX(0); } }
</style>
