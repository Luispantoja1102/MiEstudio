<script>
  // Estado en etiqueta. El texto lo decide cada pantalla («Pagada», «Agendada»…); el tono solo pone el color.
  // tone: neutral | success | warning | danger | info | accent
  let { label, tone = 'neutral' } = $props();
</script>

<span class="badge {tone}">{label}</span>

<style>
  .badge { display: inline-flex; align-items: center; gap: 6px; min-height: 24px; padding: 0 10px 0 8px; border-radius: 999px; font-size: 0.78rem; font-weight: 600; letter-spacing: 0; white-space: nowrap; background: var(--surface-2); color: var(--muted); }
  .badge::before { content: ''; width: 6px; height: 6px; border-radius: 50%; background: currentColor; }
  .success { background: var(--success-soft); color: var(--success); }
  .warning { background: var(--warn-soft); color: var(--warn); }
  .danger { background: var(--danger-soft); color: var(--danger); }
  .info { background: var(--info-soft); color: var(--info); }
  .accent { background: var(--accent-soft); color: var(--accent); }
</style>
