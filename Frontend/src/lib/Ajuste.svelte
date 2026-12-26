<script>
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { avisar } from '$lib/avisos.svelte.js';
  import Icon from '$lib/Icon.svelte';

  // Un ajuste = un renglón: su nombre y cómo está hoy. Se abre ahí mismo para cambiarlo (uno a la vez) y al guardar se cierra con el valor nuevo.
  // · con children se abre · con onswitch es un interruptor directo · con control lleva botones a la derecha · sin nada, solo informa.
  // onsave: async; si falla lanza el error y se muestra junto al botón. onreset: se cerró sin guardar.
  // nuevo: el renglón agrega algo (un más en lugar de flecha).
  // id: /panel/ajustes?s=id llega con este renglón abierto.
  let { title, value = '', id = '', lead, control, onsave, onreset, action = 'Guardar', done = 'Cambios guardados', checked = false, disabled = false, onswitch, ancho = false, nuevo = false, open = $bindable(false), children } = $props();

  let el = $state(), busy = $state(false), error = $state('');
  // svelte-ignore state_referenced_locally
  const pedido = !!id && page.url.searchParams.get('s') === id;
  if (pedido) open = true;
  onMount(() => pedido && el?.scrollIntoView({ block: 'nearest' }));

  async function guardar(e) {
    e.preventDefault();
    error = '';
    busy = true;
    try {
      await onsave();
      open = false;
      el?.querySelector('summary')?.focus();
      if (done) avisar(done);
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }
  const alCambiar = () => {
    if (!open) (error = ''), onreset?.();
  };
</script>

{#snippet texto()}
  <span class="t">{@render lead?.()}<b>{title}</b></span>
  <span class="v" class:con={lead}>{value}</span>
{/snippet}

{#if children}
  <details class="ajuste" name="ajustes" bind:this={el} bind:open ontoggle={alCambiar}>
    <summary>{@render texto()}<span class="ch" class:nuevo><Icon name={nuevo ? 'plus' : 'chevron-down'} size={nuevo ? 20 : 18} /></span></summary>
    {#if open}
      <div class="dentro" class:ancho>
        {#if onsave}
          <form onsubmit={guardar}>
            {@render children()}
            {#if error}<p class="error" role="alert">{error}</p>{/if}
            <button class="btn" disabled={busy}>{busy ? 'Guardando…' : action}</button>
          </form>
        {:else}{@render children()}{/if}
      </div>
    {/if}
  </details>
{:else if onswitch}
  <label class="ajuste fila">{@render texto()}<input type="checkbox" role="switch" aria-label={title} {checked} {disabled} onchange={(e) => onswitch(e.currentTarget.checked)} /></label>
{:else}
  <div class="ajuste fila">{@render texto()}{#if control}<span class="c">{@render control()}</span>{/if}</div>
{/if}

<style>
  .ajuste { display: block; border-bottom: 1px solid var(--border); }
  summary, .fila { display: grid; grid-template-columns: 15rem minmax(0, 1fr) auto; align-items: center; gap: 2px 24px; min-height: 68px; padding: 12px 16px; }
  summary { list-style: none; cursor: pointer; transition: background-color var(--dur-ui) var(--ease); }
  label.fila { cursor: pointer; }
  summary::-webkit-details-marker { display: none; }
  summary:hover { background: color-mix(in srgb, var(--surface) 60%, transparent); }
  summary:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; border-radius: var(--radius-sm); }
  .t { display: flex; align-items: center; gap: 12px; min-width: 0; }
  b { font-size: 1rem; font-weight: 600; letter-spacing: -0.01em; overflow-wrap: anywhere; }
  .v { min-width: 0; color: var(--muted); font-size: 0.9375rem; line-height: 1.45; overflow-wrap: anywhere; }
  .ch { display: grid; color: var(--muted); transition: transform var(--dur-ui) var(--ease); }
  .ch.nuevo { color: var(--accent); }
  details[open] .ch.nuevo { transform: rotate(45deg); }
  .c { display: flex; gap: 8px; }
  /* abierto: el renglón se vuelve hoja blanca y el valor deja su lugar al formulario */
  details[open] { background: var(--surface); border-radius: var(--radius); border-color: transparent; }
  details[open] summary:hover { background: none; }
  details[open] .v { visibility: hidden; }
  details[open] .ch { transform: rotate(180deg); }
  .dentro { max-width: 34rem; margin-left: calc(15rem + 40px); padding: 4px 0 24px; }
  /* en pantalla ancha el formulario empieza a la altura del nombre, donde estaba el valor */
  @media (min-width: 761px) { .dentro:not(.ancho) { position: relative; margin-top: -48px; } }
  .dentro.ancho { max-width: none; margin-left: 0; padding-inline: 16px; }
  @media (max-width: 760px) {
    summary, .fila { grid-template-columns: minmax(0, 1fr) auto; padding: 12px 4px; }
    .t { grid-column: 1; } .v { grid-column: 1; grid-row: 2; } .v.con { margin-top: -8px; padding-left: 52px; }
    .ch, .fila > input, .c { grid-column: 2; grid-row: 1 / span 2; }
    details[open] { margin-inline: -12px; } details[open] summary { padding-inline: 16px; } details[open] .v { display: none; }
    .dentro, .dentro.ancho { max-width: none; margin-left: 0; padding: 4px 16px 20px; }
  }
</style>
