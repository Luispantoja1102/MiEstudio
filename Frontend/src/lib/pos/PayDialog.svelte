<script>
  import { onDestroy, untrack } from 'svelte';
  import Modal from '$lib/Modal.svelte';
  import Icon from '$lib/Icon.svelte';
  import { api } from '$lib/api.js';
  import { money, toCents, toPesos, usd, usdToPesos } from '$lib/format.js';
  import { PAY_METHODS, defaultMethod, visibleMethods } from './payMethods.js';

  // «Cobrar venta»: elige cómo paga el cliente lo que falta (due) y arma los pagos para /api/sales.
  // El anticipo y las sesiones de paquete ya vienen descontados en `due`; aquí solo se cobra el resto.
  // saleKey identifica la venta del ticket: el servidor la usa para retomar el cobro que ya mandó en lugar de mandar otro.
  let { open = $bindable(false), due = 0, items = 0, branchId, saleKey, point, disabled = [], usdRate = null, onpay } = $props();

  // solo las formas de pago que el negocio dejó encendidas en Ajustes
  const ICONS = { cash: 'wallet', card: 'card', transfer: 'receipt', split: 'percent' };
  const methods = $derived(visibleMethods(PAY_METHODS, disabled));

  let method = $state('cash');
  let received = $state('');
  let usdIn = $state(''); // dólares recibidos (solo si la caja se abrió con tipo de cambio)
  let cardPart = $state('');
  let reference = $state('');
  let manual = $state(false); // cobrar la tarjeta sin la terminal
  let error = $state('');
  let busy = $state(false);
  let phase = $state('idle'); // idle | waiting
  let notice = $state('');
  let hint = $state(''); // qué hacer si la terminal tarda o no muestra el cobro
  let chargeId = $state(''); // el cobro ya enviado a la terminal (vacío mientras se envía)
  // cada intento de cobro tiene su número: al cancelar o cerrar el número cambia y el intento viejo se retira solo
  let run = 0;
  let abort = null;

  const TERMINAL_WAIT_MS = 4 * 60 * 1000; // lo que se espera a que el cliente pague en la terminal
  const ON_TERMINAL_WAIT_MS = 90 * 1000; // más tiempo si el cobro ya se ve en la terminal y no se puede cancelar desde aquí
  const NO_SHOW_HINT =
    'La terminal todavía no muestra el cobro. Enciende su pantalla y, en «Inicia la operación desde el sistema de punto de venta», toca «Actualizar». Si está en otra pantalla (Servicios, Ajustes o una confirmación anterior), regrésala al inicio.';
  const ON_TERMINAL_HINT = 'La terminal ya muestra el cobro: si quieres cancelarlo, hazlo desde la terminal. No repitas el cobro hasta que se resuelva.';
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
  // las peticiones del navegador no tienen tiempo límite: sin esto una conexión colgada deja el cobro esperando para siempre
  const within = (promise, ms, message) => {
    let timer;
    return Promise.race([promise, new Promise((_, rej) => (timer = setTimeout(() => rej(new Error(message)), ms)))]).finally(() => clearTimeout(timer));
  };

  const none = $derived(due <= 0);
  const cardCents = $derived(none ? 0 : method === 'card' ? due : method === 'split' ? Math.min(Math.max(toCents(cardPart || '0') || 0, 0), due) : 0);
  const cashCents = $derived(none ? 0 : method === 'cash' ? due : method === 'split' ? due - cardCents : 0);
  const receivedCents = $derived(toCents(received || '0') || 0);
  const usdCents = $derived(usdRate ? toCents(usdIn || '0') || 0 : 0);
  const usdValue = $derived(usdCents > 0 ? usdToPesos(usdCents, usdRate) : 0); // lo que valen los dólares en pesos
  const handed = $derived(receivedCents + usdValue); // todo lo que entregó el cliente, en pesos
  const change = $derived(cashCents > 0 && handed > 0 ? Math.max(handed - cashCents, 0) : 0);
  const short = $derived(cashCents > 0 && handed > 0 ? Math.max(cashCents - handed, 0) : 0);
  const usesTerminal = $derived(cardCents >= 100 && point?.ok && !manual);
  const locked = $derived(busy || phase !== 'idle');
  // Exacto + los billetes que probablemente entregue el cliente
  const bills = $derived.by(() => {
    if (cashCents <= 0) return [];
    const out = [cashCents];
    for (const step of [1000, 2000, 5000, 10000, 20000, 50000, 100000]) {
      const v = Math.ceil(cashCents / step) * step;
      if (v > cashCents && !out.includes(v)) out.push(v);
    }
    return out.slice(0, 5);
  });
  const billLabel = (v, i) => (i === 0 ? 'Exacto' : money(v).replace(/\.00$/, ''));

  // cada vez que se abre, empieza limpio
  let wasOpen = false;
  $effect(() => {
    if (open && !wasOpen) untrack(reset);
    wasOpen = open;
  });
  function reset() {
    method = defaultMethod(PAY_METHODS, disabled);
    received = '';
    usdIn = '';
    cardPart = '';
    reference = '';
    manual = false;
    error = '';
    notice = '';
    hint = '';
    busy = false;
    phase = 'idle';
    chargeId = '';
    run += 1;
  }
  onDestroy(() => (run += 1));
  function pick(id) {
    if (locked) return;
    method = id;
    error = '';
    received = '';
    usdIn = '';
  }

  // Cobro en la terminal: se envía, se espera la aprobación y recién entonces se registra la venta.
  // Si algo no responde (la terminal, la conexión) se corta con un mensaje en lugar de quedarse esperando.
  async function chargeTerminal(mine) {
    phase = 'waiting';
    chargeId = '';
    hint = '';
    // el servidor retoma el cobro de esta venta si ya existe (reintento, recarga) y avisa si la terminal sigue ocupada
    const c = await within(
      api('/api/payments/point/charges', { method: 'POST', body: { branch_id: branchId, amount_cents: cardCents, sale_key: saleKey } }),
      25000,
      'La terminal no respondió. Revisa que esté prendida y con internet, y vuelve a intentar.'
    );
    chargeId = c.id;
    if (mine !== run) {
      // se canceló mientras se enviaba: el cobro ya quedó en la terminal, hay que quitarlo
      cancelRemote(c.id);
      throw new Error('cancelado');
    }
    if (c.status === 'approved') return c.id; // ya estaba aprobado: no se vuelve a cobrar
    const started = Date.now();
    let deadline = started + TERMINAL_WAIT_MS;
    let extended = false;
    let fails = 0;
    while (mine === run) {
      await sleep(2000);
      if (mine !== run) break;
      if (Date.now() > deadline) {
        // se acabó el tiempo: se intenta cancelar. Si el cliente alcanzó a pagar, la venta SÍ se registra.
        let res = null;
        try {
          res = await within(api(`/api/payments/point/charges/${c.id}/cancel`, { method: 'POST' }), 15000, 'sin respuesta');
        } catch {
          /* Mercado Pago no lo deja cancelar desde aquí: la terminal ya lo muestra */
        }
        if (res?.status === 'approved') return c.id;
        if (res && res.status !== 'open') throw new Error('Pasaron 4 minutos sin que se pagara en la terminal. Se canceló el cobro; vuelve a intentar.');
        if (!extended) {
          // la terminal ya muestra el cobro y desde aquí no se puede cancelar: se espera un poco más por si el cliente termina de pagar
          extended = true;
          deadline = Date.now() + ON_TERMINAL_WAIT_MS;
          hint = ON_TERMINAL_HINT;
          continue;
        }
        throw new Error('La terminal sigue mostrando el cobro. Cancélalo desde la terminal. Si el cliente ya pagó, aparecerá en Caja, en «Cobros con tarjeta sin venta»; no repitas el cobro sin revisarlo.');
      }
      let s;
      try {
        s = await within(api(`/api/payments/point/charges/${c.id}`), 10000, 'sin respuesta');
        fails = 0;
      } catch {
        if (++fails >= 5) throw new Error('Se perdió la conexión mientras se esperaba la terminal. Revisa en la terminal si el cobro se aprobó antes de volver a intentar.');
        continue;
      }
      if (s.status === 'approved') return c.id;
      if (s.status !== 'open') throw new Error(s.detail || 'El cobro no se completó en la terminal.');
      if (s.mp_status === 'created' && Date.now() - started > 12000) hint = NO_SHOW_HINT;
      else if (s.mp_status === 'at_terminal') hint = extended ? ON_TERMINAL_HINT : '';
    }
    throw new Error('cancelado');
  }
  const cancelRemote = (id) => api(`/api/payments/point/charges/${id}/cancel`, { method: 'POST' }).catch(() => {});

  // «Cancelar cobro»: libera el diálogo al instante y quita el cobro de la terminal.
  async function cancelTerminal() {
    const id = chargeId;
    run += 1;
    abort?.(new Error('cancelado'));
    busy = false;
    phase = 'idle';
    chargeId = '';
    notice = 'Cobro cancelado. Puedes elegir otra forma de pago.';
    hint = '';
    if (!id) return;
    try {
      await within(api(`/api/payments/point/charges/${id}/cancel`, { method: 'POST' }), 15000, 'sin respuesta');
    } catch {
      notice = '';
      error = 'No pude cancelar el cobro en la terminal. Cancélalo desde la terminal antes de volver a cobrar.';
    }
  }

  async function confirm(e) {
    e?.preventDefault();
    if (locked) return;
    error = '';
    notice = '';
    if (!none) {
      if (cashCents > 0 && handed > 0 && short > 0) return (error = `Efectivo insuficiente. Faltan ${money(short)}`);
      if (method === 'split' && (cardCents <= 0 || cardCents >= due)) return (error = 'Escribe cuánto pagan con tarjeta, menos del total.');
      if (cardCents > 0 && cardCents < 100 && point?.ok && !manual) return (error = 'La terminal cobra desde $1.00.');
    }
    busy = true;
    const mine = ++run;
    try {
      const payments = [];
      if (cashCents > 0) payments.push({ method: 'cash', amount_cents: cashCents, received_cents: handed >= cashCents ? handed : null, ...(usdCents > 0 ? { usd_cents: usdCents } : {}) });
      if (cardCents > 0) {
        if (usesTerminal) {
          const cancelled = new Promise((_, rej) => (abort = rej));
          payments.push({ method: 'mp_point', amount_cents: cardCents, mp_charge_id: await Promise.race([chargeTerminal(mine), cancelled]) });
        }
        else payments.push({ method: 'card', amount_cents: cardCents });
      }
      if (method === 'transfer' && !none) payments.push({ method: 'transfer', amount_cents: due, reference: reference.trim() });
      // registrar la venta repite sin riesgo (lleva su propio identificador), así que se puede reintentar
      await within(onpay(payments), 45000, 'El servidor tardó demasiado. Revisa tu conexión; si la venta ya quedó registrada aparecerá en el historial.');
      open = false;
    } catch (err) {
      if (err.message !== 'cancelado') error = err.message;
    } finally {
      if (mine === run) {
        busy = false;
        phase = 'idle';
      }
      abort = null;
    }
  }

  function keys(e) {
    if (open && e.key === 'F12') {
      e.preventDefault();
      confirm();
    }
  }
</script>

<svelte:window onkeydown={keys} />

<Modal bind:open title="Cobrar venta" {locked}>
  <form class="pay" onsubmit={confirm}>
    <div class="total">
      <span>{none ? 'Ya está cubierto' : 'Total a pagar'}</span>
      <strong>{money(due)}</strong>
      <small>{items} {items === 1 ? 'artículo' : 'artículos'}</small>
    </div>

    {#if none}
      <p class="note">El anticipo o el paquete cubren la venta completa. Confirma para registrarla.</p>
    {:else}
      <div class="methods" role="radiogroup" aria-label="Forma de pago">
        {#each methods as m (m.id)}
          <button type="button" role="radio" aria-checked={method === m.id} class="method" class:on={method === m.id} disabled={locked} onclick={() => pick(m.id)}>
            <Icon name={ICONS[m.id]} size={20} />
            <span>{m.label}</span>
          </button>
        {/each}
      </div>

      {#if method === 'split'}
        <label class="field">Parte con tarjeta
          <input inputmode="decimal" bind:value={cardPart} placeholder="0.00" disabled={locked} />
        </label>
        <p class="note">Resto en efectivo: <b>{money(cashCents)}</b></p>
      {/if}

      {#if cardCents > 0 && point}
        <div class="point" class:ok={point.ok && !manual} class:bad={!point.ok && !manual} role="status" aria-live="polite">
          {#if phase !== 'idle'}
            <strong>{chargeId ? 'Pasa o inserta la tarjeta en la terminal' : 'Enviando el cobro a la terminal…'}</strong>
            <span>Cobrando {money(cardCents)}. Puedes cancelar si el cliente ya no paga.</span>
            {#if hint}<span class="hint">{hint}</span>{/if}
            <button type="button" class="btn ghost sm" onclick={cancelTerminal}>Cancelar cobro</button>
          {:else if manual}
            <span>Cobra <b>{money(cardCents)}</b> en tu terminal y confirma cuando salga aprobado.</span>
            {#if point.ok}<button type="button" class="btn ghost sm" onclick={() => (manual = false)}>Usar la terminal conectada</button>{/if}
          {:else if point.ok}
            <strong>Terminal lista</strong>
            <span>Al confirmar se envía el cobro de {money(cardCents)} a la terminal.</span>
            <button type="button" class="btn ghost sm" onclick={() => (manual = true)}>Cobrar manual</button>
          {:else}
            <strong>Terminal no disponible</strong>
            <span>{point.message || 'Cobra con tu terminal y confirma cuando salga aprobado.'}</span>
          {/if}
        </div>
      {:else if cardCents > 0}
        <p class="note">Cobra <b>{money(cardCents)}</b> en tu terminal y confirma cuando salga aprobado.</p>
      {/if}

      {#if cashCents > 0}
        <label class="field">{usdRate ? 'Pesos recibidos' : 'Efectivo recibido'}
          <input class="big" inputmode="decimal" bind:value={received} placeholder={usdRate && usdCents > 0 ? '0.00' : toPesos(cashCents)} disabled={locked} onfocus={(e) => e.currentTarget.select()} />
        </label>
        <div class="bills">
          {#each bills as v, i (v)}
            <button type="button" class="bill" class:on={receivedCents === v} disabled={locked} onclick={() => (received = toPesos(v))}>{billLabel(v, i)}</button>
          {/each}
        </div>
        {#if usdRate}
          <label class="field">Dólares recibidos (USD)
            <input inputmode="decimal" bind:value={usdIn} placeholder="0.00" disabled={locked} onfocus={(e) => e.currentTarget.select()} />
            {#if usdCents > 0}<small class="usdnote">{usd(usdCents)} = {money(usdValue)} al tipo de cambio de {money(usdRate)}</small>{/if}
          </label>
        {/if}
        <div class="change" class:short={short > 0} class:zero={!short && !change}>
          <span>{short > 0 ? 'Faltan' : 'Cambio'}</span>
          <strong>{money(short > 0 ? short : change)}</strong>
        </div>
      {/if}

      {#if method === 'transfer'}
        <p class="note">Confirma que la transferencia de <b>{money(due)}</b> ya llegó a la cuenta.</p>
        <label class="field">Folio SPEI o últimos dígitos (opcional)
          <input bind:value={reference} maxlength="100" placeholder="Ej. 4821 o clave de rastreo" disabled={locked} />
        </label>
      {/if}
    {/if}

    {#if notice}<p class="note" role="status">{notice}</p>{/if}
    {#if error}<p class="error" role="alert">{error}</p>{/if}

    <div class="acts">
      <button type="button" class="btn ghost" disabled={locked} onclick={() => (open = false)}>Cancelar</button>
      <button class="btn lg" disabled={locked}>
        {busy ? (phase === 'waiting' ? 'Esperando terminal…' : 'Cobrando…') : usesTerminal ? 'Cobrar en terminal' : 'Confirmar cobro'}
        <kbd>F12</kbd>
      </button>
    </div>
  </form>
</Modal>

<style>
  .pay { display: grid; gap: 0.9rem; }
  .pay .field { margin: 0; }
  .total { display: grid; justify-items: center; gap: 2px; padding: 1rem; border-radius: var(--radius-sm); background: var(--accent-soft); color: var(--accent); }
  .total span { font-size: 0.85rem; font-weight: 600; }
  .total strong { font-family: var(--font-num, inherit); font-size: 2.4rem; line-height: 1.1; font-variant-numeric: tabular-nums; }
  .total small { color: var(--muted); }

  .methods { display: grid; grid-template-columns: repeat(auto-fit, minmax(110px, 1fr)); gap: 8px; }
  .method {
    display: grid; justify-items: center; gap: 4px; min-height: 64px; padding: 0.6rem 0.4rem; font: inherit; font-weight: 600; color: var(--text);
    background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-sm); cursor: pointer;
    transition: border-color var(--dur-ui, 0.2s) var(--ease), background-color var(--dur-ui, 0.2s) var(--ease), transform var(--dur-press, 0.15s) var(--ease);
  }
  .method:hover:not(:disabled) { border-color: var(--muted); }
  .method:active:not(:disabled) { transform: scale(0.97); }
  .method.on { background: var(--accent); border-color: var(--accent); color: var(--accent-contrast); }
  .method:disabled { opacity: 0.6; cursor: not-allowed; }

  .big { min-height: 56px; font-size: 1.4rem; font-variant-numeric: tabular-nums; }
  .bills { display: flex; flex-wrap: wrap; gap: 8px; }
  .bill { min-height: 44px; padding: 0 1rem; font: inherit; font-weight: 600; font-variant-numeric: tabular-nums; color: var(--text); background: var(--surface-2); border: 1px solid var(--border); border-radius: var(--radius-sm); cursor: pointer; }
  .bill.on { background: var(--accent); border-color: var(--accent); color: var(--accent-contrast); }
  .change { display: flex; justify-content: space-between; align-items: baseline; padding: 0.7rem 1rem; border-radius: var(--radius-sm); background: var(--ok-soft); color: var(--ok); font-weight: 600; }
  .change strong { font-size: 1.5rem; font-variant-numeric: tabular-nums; }
  .change.short { background: var(--danger-soft); color: var(--danger); }
  .usdnote { color: var(--muted); font-size: 0.85rem; font-weight: 400; }
  .change.zero { background: var(--surface-2); color: var(--muted); }

  .point { display: grid; gap: 4px; justify-items: start; padding: 0.75rem 1rem; border: 1px solid var(--border); border-radius: var(--radius-sm); background: var(--surface-2); font-size: 0.92rem; }
  .point.ok { border-color: var(--ok); background: var(--ok-soft); }
  .point.bad { border-color: var(--danger); background: var(--danger-soft); }
  .hint { color: var(--muted); font-size: 0.85rem; }
  .note { margin: 0; color: var(--muted); font-size: 0.92rem; }
  .note b { color: var(--text); }

  .acts { display: flex; justify-content: flex-end; gap: 10px; flex-wrap: wrap; }
  .acts .btn.lg { flex: 1; min-width: 200px; gap: 10px; }
  kbd { padding: 1px 6px; font: inherit; font-size: 0.75rem; border: 1px solid currentColor; border-radius: 4px; opacity: 0.7; }
  @media (pointer: coarse) { kbd { display: none; } }
</style>
