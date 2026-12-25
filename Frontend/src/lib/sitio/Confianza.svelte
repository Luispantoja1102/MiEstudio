<script>
  // Franja inmediatamente después del video: hechos verificables del producto (no logos ni cifras inventadas).
  const hechos = [
    ['Reservas sin descargar nada', 'M7 3h10a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2Zm4 15h2'],
    ['Anticipo con Mercado Pago', 'M3 7h18v10H3zM3 11h18M7 15h3'],
    ['Recordatorios por WhatsApp y correo', 'M4 5h16v11H8l-4 4V5Z'],
    ['Aviso de privacidad y ARCO', 'M12 3 4 6v6c0 4.4 3.4 7.6 8 9 4.6-1.4 8-4.6 8-9V6l-8-3Z'],
    ['Prueba 14 días, sin tarjeta', 'M5 12l4 4L19 6']
  ];
</script>

<section class="confianza" aria-label="Lo que incluye Barbella">
  <ul class="envoltura">
    {#each hechos as [texto, d]}
      <li>
        <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true"><path {d} /></svg>
        {texto}
      </li>
    {/each}
  </ul>
</section>

<style>
  .confianza { border-bottom: 1px solid var(--border); background: var(--carta); }
  ul { list-style: none; margin: 0 auto; display: grid; grid-template-columns: repeat(5, auto); justify-content: space-between; gap: 12px 24px; padding-top: 24px; padding-bottom: 24px; }
  li { display: flex; align-items: center; gap: 8px; font-size: 0.875rem; font-weight: 500; color: var(--tinta); }
  svg { flex: none; fill: none; stroke: var(--bermellon); stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; }
  @media (max-width: 1100px) {
    ul { grid-template-columns: 1fr 1fr 1fr; justify-content: stretch; }
  }
  @media (max-width: 720px) {
    ul { grid-template-columns: 1fr 1fr; gap: 16px 24px; }
    li { align-items: flex-start; line-height: 1.4; }
  }
  @media (max-width: 420px) { ul { grid-template-columns: 1fr; } }
</style>
