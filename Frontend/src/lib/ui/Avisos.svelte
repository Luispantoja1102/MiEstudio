<script>
  import Icon from '$lib/Icon.svelte';
  import { avisos, cerrarAviso } from '$lib/avisos.svelte.js';
</script>

<div class="avisos" role="status" aria-live="polite">
  {#each avisos.list as a (a.id)}
    <div class="aviso">
      <span class="ico {a.tone}"><Icon name={a.tone === 'danger' ? 'alert' : a.tone === 'info' ? 'bell' : 'check'} size={14} /></span>
      <span class="txt">{a.text}</span>
      {#if a.action}<button class="do" onclick={() => (cerrarAviso(a.id), a.action.run())}>{a.action.label}</button>{/if}
      <button class="x" aria-label="Cerrar aviso" onclick={() => cerrarAviso(a.id)}><Icon name="x" size={14} /></button>
    </div>
  {/each}
</div>

<style>
  .avisos { position: fixed; z-index: 90; left: 50%; bottom: calc(24px + env(safe-area-inset-bottom)); transform: translateX(-50%); display: grid; justify-items: center; gap: 8px; width: max-content; max-width: calc(100vw - 32px); pointer-events: none; }
  .aviso { pointer-events: auto; display: flex; align-items: center; gap: 10px; min-height: 48px; padding: 6px 8px 6px 12px; border-radius: 14px; background: #00312c; color: #fff; font-size: 0.9rem; font-weight: 500; box-shadow: var(--shadow); animation: sube 360ms var(--ease); }
  @keyframes sube { from { opacity: 0; transform: translateY(16px) scale(0.96); } }
  .ico { flex: none; display: grid; place-items: center; width: 22px; height: 22px; border-radius: 50%; background: #12bfae; color: #00312c; }
  .ico :global(svg) { stroke-width: 3; }
  .ico.danger { background: #c0392f; }
  .ico.info { background: #9cc8f5; color: #00312c; }
  .do { min-height: 36px; padding: 0 12px; font: inherit; font-weight: 600; color: #fff; background: rgb(255 255 255 / 0.12); border: 0; border-radius: 8px; cursor: pointer; }
  .do:hover { background: rgb(255 255 255 / 0.2); }
  .x { flex: none; display: grid; place-items: center; width: 36px; height: 36px; color: #a5cfc9; background: transparent; border: 0; border-radius: 8px; cursor: pointer; }
  .x:hover { color: #fff; }
  button:focus-visible { outline-color: #fff; outline-offset: -2px; }
  @media (max-width: 899px) { .avisos { bottom: calc(88px + env(safe-area-inset-bottom)); } }
</style>
