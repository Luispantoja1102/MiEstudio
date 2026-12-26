<script>
  import StatusBadge from './StatusBadge.svelte';
  // Una cita en una fila: hora, cliente, servicio y profesional, estado y acciones. Se usa en Inicio y en la lista de la agenda.
  // color: color del profesional (un punto junto a su nombre); compact: fila más baja para listas largas; href: el nombre abre la cita.
  let { client, service, staff = '', color = '', timeLabel, statusLabel = '', tone = 'neutral', compact = false, href = '', actions } = $props();
</script>

<div class="appt" class:compact>
  <span class="time">{timeLabel}</span>
  <div class="who">
    <strong>{#if href}<a {href}>{client}</a>{:else}{client}{/if}</strong>
    <span>{service}{#if staff}<span class="sep" aria-hidden="true">·</span><span class="staff">{#if color}<i style="background: {color}"></i>{/if}{staff}</span>{/if}</span>
  </div>
  {#if statusLabel || actions}
    <div class="side">
      {#if statusLabel}<StatusBadge label={statusLabel} {tone} />{/if}
      {#if actions}<div class="acts">{@render actions()}</div>{/if}
    </div>
  {/if}
</div>

<style>
  .appt { position: relative; display: flex; align-items: center; gap: 8px 16px; padding: 14px 0; border-bottom: 1px solid var(--border); }
  .appt:last-child { border-bottom: 0; }
  .compact { padding: 10px 0; }
  .time { flex: none; min-width: 52px; font-weight: 600; font-variant-numeric: tabular-nums lining-nums; letter-spacing: -0.02em; }
  .who { display: grid; flex: 1 1 180px; min-width: 0; line-height: 1.35; }
  .who > span { color: var(--muted); font-size: 0.875rem; overflow: hidden; text-overflow: ellipsis; }
  .who strong { font-weight: 600; font-size: 0.9375rem; overflow-wrap: anywhere; }
  /* toda la fila abre la cita; los botones quedan por encima */
  .who a { color: inherit; text-decoration: none; }
  .who a::after { content: ''; position: absolute; inset: 0; border-radius: 12px; }
  .who a:focus-visible { outline: none; }
  .who a:focus-visible::after { outline: 2px solid var(--accent); }
  .sep { margin: 0 6px; }
  .staff { display: inline-flex; align-items: center; gap: 6px; }
  i { width: 8px; height: 8px; border-radius: 50%; flex: none; }
  .side { position: relative; display: flex; align-items: center; gap: 8px; margin-left: auto; pointer-events: none; }
  .acts { display: flex; gap: 8px; pointer-events: auto; }
  @media (max-width: 560px) {
    .appt { flex-wrap: wrap; align-items: baseline; gap: 6px 12px; }
    .who { flex-basis: calc(100% - 64px); }
    .side { flex-basis: 100%; margin-left: 64px; justify-content: space-between; align-items: center; }
  }
</style>
