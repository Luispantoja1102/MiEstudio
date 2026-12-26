<script>
  import { confirmar } from '$lib/avisos.svelte.js';
  import { onMount, onDestroy, tick, untrack } from 'svelte';
  import BranchPicker from '$lib/BranchPicker.svelte';
  import { autoPrints, clearPrintIssue, printInBrowser, printSale, printing, retryPrint } from '$lib/pos/printing.svelte.js';
  import PayPanel from '$lib/pos/PayPanel.svelte';
  import UsdRate from '$lib/pos/UsdRate.svelte';
  import Icon from '$lib/Icon.svelte';
  import EmptyState from '$lib/ui/EmptyState.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import LoadingState from '$lib/ui/LoadingState.svelte';
  import PageHeader from '$lib/ui/PageHeader.svelte';
  import { api } from '$lib/api.js';
  import { money, newToken, toCents, toPesos, plural } from '$lib/format.js';
  import { branches, loadBranches } from '$lib/branch.svelte.js';
  import { fmtTime, todayIn } from '$lib/time.js';
  import { session } from '$lib/session.svelte.js';
  import { cacheGet, cacheSet, enqueueSale, isNetworkError, net } from '$lib/offline.svelte.js';
  import ProductThumb from '$lib/ProductThumb.svelte';
  import { page } from '$app/state';

  const tz = session.me.business.timezone || 'America/Tijuana';

  // ── datos
  let cash = $state(null);
  let ready = $state(false);
  let opening = $state('');
  let openRate = $state(null); // tipo de cambio de hoy (null si no se cobra en dólares)
  let services = $state([]);
  let products = $state([]);
  let packages = $state([]); // catálogo de paquetes
  let clientPkgs = $state([]); // paquetes vigentes del cliente del ticket
  let loyalty = $state(null); // tarjeta de lealtad del cliente del ticket (null si está apagada)
  let loyaltyMsg = $state('');
  let staff = $state([]);
  let appts = $state([]);
  let point = $state({ ok: false, message: '', code: '' });
  let disabledMethods = $state([]); // formas de pago apagadas en Ajustes
  let cats = $state([]); // categorías de servicios
  let catPick = $state('all'); // all | none | id
  let tab = $state('services');
  let q = $state('');
  let hit = $state(0); // resultado resaltado en la búsqueda

  // ── ticket
  let lines = $state([]);
  let client = $state(null);
  let clientQuery = $state('');
  let clientResults = $state([]);
  let appointmentId = $state(null);
  let discount = $state('');
  let tipMode = $state('none'); // none | 10 | 15 | 20 | custom
  let tipCustom = $state('');
  let tipStaffId = $state('');
  let note = $state('');
  let prepaid = $state([]); // lo que ya está pagado: anticipo en línea y sesiones de paquete
  let token = $state(newToken());
  let error = $state('');
  let receipt = $state(null);
  let ticketOpen = $state(false); // celular: el ticket es una hoja que sube desde abajo
  let selKey = $state(null); // renglón seleccionado (F2 lo quita, F3 le cambia la cantidad)
  let payOpen = $state(false); // el ticket pasa a «pagar» en la misma hoja
  let payLocked = $state(false); // cobro en curso: no se cierra ni se sale
  let extra = $state(''); // desc | tip | note: qué se está agregando al ticket
  let clientTimer;
  let searchEl = $state();

  let heldOpen = $state(false);
  let held = $state([]);

  // ── cálculos (todo en centavos)
  const subtotal = $derived(lines.reduce((n, l) => n + l.qty * l.unit, 0));
  const discountCents = $derived(Math.min(Math.max(toCents(discount || '0') || 0, 0), subtotal));
  const total = $derived(subtotal - discountCents);
  const tipCents = $derived(tipMode === 'none' ? 0 : tipMode === 'custom' ? Math.max(toCents(tipCustom || '0') || 0, 0) : Math.round((total * Number(tipMode)) / 100));
  const due = $derived(total + tipCents);
  const prepaidCents = $derived(prepaid.reduce((n, p) => n + (toCents(p.amount || '0') || 0), 0));
  const toPay = $derived(due - prepaidCents);
  const items = $derived(lines.reduce((n, l) => n + l.qty, 0));
  const staffIds = $derived([...new Set(lines.filter((l) => l.kind === 'service' && l.staffId).map((l) => l.staffId))]);
  const receiptPaid = $derived(receipt ? receipt.total_cents + (receipt.tip_cents ?? 0) : 0); // el total no incluye la propina
  const canPay = $derived(lines.length > 0 && toPay >= 0);

  // quiet: refresca sin quitar la pantalla (después de cada venta)
  async function load(quiet = false) {
    if (!quiet) ready = false;
    const branchId = branches.id;
    if (!branchId) return (ready = true);
    const copy = `sales_${session.me.business.id ?? 0}_${branchId}`;
    let c, s, p, a, st, pk, ct, pm;
    try {
      [c, s, p, a, st, pk, ct, pm] = await Promise.all([
        api(`/api/cash/current?branch_id=${branchId}`),
        api('/api/services'),
        api('/api/products'),
        api('/api/agenda?' + new URLSearchParams({ branch_id: branchId, date: todayIn(tz) })),
        api(`/api/payments/point/status?branch_id=${branchId}`),
        api('/api/packages'),
        api('/api/service-categories'),
        api('/api/pay-methods')
      ]);
      cacheSet(copy, { c, s, p, a, pk, ct, pm });
      net.offline = false;
    } catch (e) {
      // sin internet se vende con la última copia: servicios, productos, personal y la caja que ya estaba abierta
      const saved = cacheGet(copy);
      if (!isNetworkError(e) || !saved) {
        if (isNetworkError(e)) throw new Error('Sin conexión y este equipo aún no tiene datos guardados. Conéctalo una vez a internet para poder vender sin red.');
        throw e;
      }
      ({ c, s, p, a, pk, ct, pm } = saved);
      st = { ok: false, message: 'Sin conexión', code: '' };
      net.offline = true;
    }
    disabledMethods = pm.disabled;
    packages = pk;
    cats = ct;
    cash = c.session;
    services = s.filter((x) => x.active);
    products = p.filter((x) => x.active);
    staff = a.staff;
    appts = a.appointments.filter((x) => x.status === 'scheduled' || x.status === 'completed');
    point = st;
    held = loadHeld();
    ready = true;
    // «Cobrar» desde Inicio o la agenda llega con la cita elegida: el ticket ya viene armado
    const wanted = Number(page.url.searchParams.get('cita'));
    if (wanted && !appointmentId && cash) {
      const found = appts.find((x) => x.id === wanted && x.status === 'scheduled');
      if (found) addAppointment(found);
    }
  }

  // al volver la red (o terminar de enviar las ventas guardadas) se actualiza con lo del servidor
  let wasOffline = false;
  $effect(() => {
    const off = net.offline;
    untrack(() => {
      if (wasOffline && !off && ready) load(true).catch(() => {});
      wasOffline = off;
    });
  });

  onMount(async () => {
    window.addEventListener('keydown', onKey);
    try {
      await loadBranches();
      await load();
    } catch (e) {
      error = e.message;
      ready = true;
    }
  });
  onDestroy(() => window.removeEventListener('keydown', onKey));

  async function openCash(e) {
    e.preventDefault();
    error = '';
    const cents = toCents(opening || '0');
    if (Number.isNaN(cents)) return (error = 'Escribe un monto válido, por ejemplo 500');
    if (Number.isNaN(openRate)) return (error = 'Escribe el tipo de cambio de hoy');
    try {
      await api('/api/cash/open', { method: 'POST', body: { branch_id: branches.id, opening_cents: cents, ...(openRate ? { usd_rate_cents: openRate } : {}) } });
      opening = '';
      await load();
    } catch (err) {
      error = err.message;
    }
  }

  // ── armar el ticket
  const newKey = () => crypto.randomUUID?.() ?? String(Math.random());
  function defaultStaff(s) {
    const eligible = s.staff_ids?.length ? staff.filter((x) => s.staff_ids.includes(x.id)) : staff;
    return eligible.length === 1 ? eligible[0].id : '';
  }
  function addService(s) {
    error = '';
    const same = lines.find((l) => l.kind === 'service' && l.id === s.id && !l.fromAppt && l.staffId === defaultStaff(s));
    if (same) {
      if (same.qty < maxQty(same)) same.qty++;
      return (selKey = same.key);
    }
    const line = { key: newKey(), kind: 'service', id: s.id, name: s.name, unit: s.price_cents, qty: 1, staffId: defaultStaff(s) };
    lines.push(line);
    selKey = line.key;
  }
  function addProduct(p) {
    error = '';
    const found = lines.find((l) => l.kind === 'product' && l.id === p.id);
    if (found) {
      if (found.qty < p.stock) found.qty++;
      return (selKey = found.key);
    }
    if (p.stock < 1) return;
    const line = { key: newKey(), kind: 'product', id: p.id, name: p.name, unit: p.price_cents, qty: 1, staffId: '', stock: p.stock };
    lines.push(line);
    selKey = line.key;
  }
  function addPackage(k) {
    if (!client) return (error = 'Para vender un paquete elige primero al cliente.');
    if (lines.some((l) => l.kind === 'package' && l.id === k.id)) return;
    const line = { key: newKey(), kind: 'package', id: k.id, name: k.name, unit: k.price_cents, qty: 1, staffId: '' };
    lines.push(line);
    selKey = line.key;
  }
  async function addAppointment(a) {
    if (appointmentId && appointmentId !== a.id && !(await confirmar({ title: '¿Cambiar la cita del ticket?', text: `Se reemplaza por la de ${a.client_name}.`, action: 'Cambiar' }))) return;
    lines = lines.filter((l) => !l.fromAppt);
    appointmentId = a.id;
    client = { id: a.client_id, name: a.client_name };
    lines.unshift({ key: 'appt-' + a.id, kind: 'service', id: a.service_id, name: a.service_name, unit: a.price_cents, qty: 1, staffId: a.staff_id, fromAppt: true });
    // el anticipo pagado en línea se descuenta solo (y es obligatorio aplicarlo)
    prepaid = prepaid.filter((p) => p.method !== 'deposit');
    if (a.deposit_status === 'paid') {
      prepaid.unshift({ key: 'deposit-' + a.id, method: 'deposit', amount: toPesos(a.deposit_cents) });
    }
  }
  function removeLine(l) {
    lines = lines.filter((x) => x !== l);
    if (l.fromAppt) {
      appointmentId = null;
      prepaid = prepaid.filter((p) => p.method !== 'deposit');
    }
  }
  const maxQty = (l) => (l.kind === 'service' ? 20 : l.kind === 'package' ? 1 : (l.stock ?? 1000));
  function bump(l, d) {
    if (l.qty + d < 1) return removeLine(l);
    l.qty = Math.min(l.qty + d, maxQty(l));
    selKey = l.key;
  }
  async function clearTicket() {
    if (lines.length && !(await confirmar({ title: '¿Vaciar el ticket?', text: 'Se quitan todos los artículos.', action: 'Vaciar', danger: true }))) return;
    resetTicket();
  }

  function searchClient() {
    clearTimeout(clientTimer);
    clientTimer = setTimeout(async () => {
      clientResults = clientQuery.trim() ? (await api('/api/clients?q=' + encodeURIComponent(clientQuery.trim()))).slice(0, 5) : [];
    }, 250);
  }

  // ── paquetes del cliente: cada sesión paga una unidad de un servicio del ticket
  $effect(() => {
    const cid = client?.id;
    if (!cid) {
      clientPkgs = [];
      return;
    }
    api(`/api/clients/${cid}/packages`)
      .then((r) => client?.id === cid && (clientPkgs = r.filter((k) => k.status === 'active')))
      .catch(() => (clientPkgs = []));
  });
  // tarjeta de lealtad del cliente: sellos y, si ya completó, el canje del premio
  $effect(() => {
    const cid = client?.id;
    loyaltyMsg = '';
    if (!cid) {
      loyalty = null;
      return;
    }
    api(`/api/clients/${cid}/loyalty`)
      .then((l) => client?.id === cid && (loyalty = l.enabled ? l : null))
      .catch(() => (loyalty = null));
  });
  async function redeemReward() {
    if (!(await confirmar({ title: `¿Canjear «${loyalty.reward}»?`, text: 'Después aplica el descuento con «Descuento».', action: 'Canjear' }))) return;
    try {
      loyalty = await api(`/api/clients/${client.id}/loyalty/redeem`, { method: 'POST' });
      loyaltyMsg = `Premio canjeado: ${loyalty.reward}. Aplica el descuento al servicio con «Descuento».`;
    } catch (err) {
      error = err.message;
    }
  }
  const unitOf = (serviceId) => lines.find((l) => l.kind === 'service' && l.id === serviceId)?.unit ?? 0;
  const serviceQty = (serviceId) => lines.filter((l) => l.kind === 'service' && l.id === serviceId).reduce((n, l) => n + l.qty, 0);
  const pkgUsed = (k) => prepaid.filter((p) => p.method === 'package' && p.cpId === k.id).length;
  const pkgUsable = (k) => pkgUsed(k) < k.remaining && prepaid.filter((p) => p.method === 'package' && p.serviceId === k.service_id).length < serviceQty(k.service_id);
  // si se quita el servicio o al cliente, los canjes sobrantes salen del ticket
  $effect(() => {
    const seen = {};
    const keep = prepaid.filter((p) => {
      if (p.method !== 'package') return true;
      seen[p.serviceId] = (seen[p.serviceId] ?? 0) + 1;
      return client && seen[p.serviceId] <= serviceQty(p.serviceId);
    });
    if (keep.length !== prepaid.length) prepaid = keep;
  });
  $effect(() => {
    if (!client && lines.some((l) => l.kind === 'package')) lines = lines.filter((l) => l.kind !== 'package');
  });
  function addPackagePayment(k) {
    error = '';
    prepaid.push({ key: newKey(), method: 'package', cpId: k.id, serviceId: k.service_id, name: k.name, amount: toPesos(unitOf(k.service_id)) });
  }

  // ── cobrar
  function startPay() {
    if (!canPay) return;
    error = '';
    ticketOpen = true; // en celular la hoja sube; en escritorio no cambia nada
    payOpen = true;
  }
  function closeTicket() {
    if (payLocked) return;
    payOpen = false;
    ticketOpen = false;
  }
  // el panel de pago entrega lo que se cobra ahora; aquí se le suma lo ya pagado (anticipo, paquetes)
  async function sell(extra) {
    const body = {
      branch_id: branches.id,
      client_id: client?.id ?? null,
      appointment_id: appointmentId,
      client_token: token,
      note,
      discount_cents: discountCents,
      tip_cents: tipCents,
      tip_staff_id: tipCents && tipStaffId ? Number(tipStaffId) : null,
      lines: lines.map((l) => ({ [l.kind + '_id']: l.id, qty: l.qty, staff_id: l.staffId ? Number(l.staffId) : null })),
      payments: [
        ...prepaid.map((p) => ({ method: p.method, amount_cents: toCents(p.amount), client_package_id: p.method === 'package' ? p.cpId : undefined })),
        ...extra
      ]
    };
    try {
      receipt = await api('/api/sales', { method: 'POST', body });
    } catch (err) {
      if (isNetworkError(err)) return saveOffline(body, extra);
      if (err.message.includes('abre la caja')) {
        payOpen = false;
        await load();
      }
      throw err;
    }
    printSale(receipt); // sale sola si este dispositivo tiene térmica o estación; los fallos quedan en printing.issue
    finish();
    load(true).catch(() => {}); // la venta ya quedó: si esto falla, se actualiza en la siguiente
  }

  // sin internet solo se puede cobrar en efectivo: la venta se guarda aquí y se envía sola al volver la red
  function saveOffline(body, extra) {
    if (!cash) throw new Error('Sin conexión no se puede abrir la caja. Ábrela cuando vuelva el internet.');
    if (body.payments.some((p) => p.method !== 'cash') || extra.length === 0)
      throw new Error('Sin conexión solo se puede cobrar en efectivo, y sin anticipos ni paquetes. Cobra en efectivo o espera a que vuelva el internet.');
    const paid = extra.reduce((n, p) => n + p.amount_cents, 0);
    const handed = extra.reduce((n, p) => n + (p.received_cents ?? p.amount_cents), 0);
    enqueueSale({ ...body, sold_at: new Date().toISOString() }, { total_cents: paid, change_cents: Math.max(handed - paid, 0) });
    net.offline = true;
    receipt = { queued: true, id: body.client_token, total_cents: paid, change_cents: Math.max(handed - paid, 0) };
    finish();
  }

  function finish() {
    payOpen = false;
    payLocked = false;
    resetTicket();
    if (matchMedia('(hover: hover) and (pointer: fine)').matches) searchEl?.focus();
  }

  function resetTicket() {
    lines = [];
    prepaid = [];
    client = null;
    appointmentId = null;
    discount = '';
    tipMode = 'none';
    tipCustom = '';
    tipStaffId = '';
    note = '';
    selKey = null;
    extra = '';
    token = newToken();
  }

  // ── tickets en espera (se guardan en este equipo, por negocio y sucursal)
  const heldKey = () => `pos_held_${session.me.business.id ?? 0}_${branches.id}`;
  function loadHeld() {
    try {
      const list = JSON.parse(localStorage.getItem(heldKey()) || '[]');
      return Array.isArray(list) ? list.filter((t) => t && Array.isArray(t.lines)) : [];
    } catch {
      return [];
    }
  }
  function saveHeld() {
    try {
      localStorage.setItem(heldKey(), JSON.stringify(held));
    } catch {
      /* sin almacenamiento: la lista sigue en memoria */
    }
  }
  const snapshot = () => $state.snapshot({ at: Date.now(), lines, client, appointmentId, discount, tipMode, tipCustom, tipStaffId, note, prepaid });
  function holdTicket() {
    if (!lines.length) return openHeld();
    held = [{ id: 'h' + Date.now().toString(36), ...snapshot() }, ...held].slice(0, 20);
    saveHeld();
    resetTicket();
    ticketOpen = false;
  }
  function openHeld() {
    if (held.length) heldOpen = !heldOpen;
  }
  function resumeHeld(id) {
    const t = held.find((x) => x.id === id);
    if (!t) return;
    // lo que había en el ticket pasa a la espera para no perderlo
    const rest = held.filter((x) => x.id !== id);
    held = lines.length ? [{ id: 'h' + Date.now().toString(36), ...snapshot() }, ...rest] : rest;
    saveHeld();
    resetTicket();
    ({ lines, client, appointmentId, discount, tipMode, tipCustom, tipStaffId, note, prepaid } = {
      lines: [], client: null, appointmentId: null, discount: '', tipMode: 'none', tipCustom: '', tipStaffId: '', note: '', prepaid: [], ...t
    });
    receipt = null;
    heldOpen = false;
  }
  async function dropHeld(id) {
    if (!(await confirmar({ title: '¿Descartar este ticket?', text: 'No se registrará ninguna venta.', action: 'Descartar', danger: true }))) return;
    held = held.filter((x) => x.id !== id);
    saveHeld();
  }
  const heldTotal = (t) => t.lines.reduce((n, l) => n + l.qty * l.unit, 0);

  // la confirmación de la venta anterior se va en cuanto empieza otra
  $effect(() => {
    if (lines.length) {
      receipt = null;
      heldOpen = false;
      clearPrintIssue();
    }
  });

  // ── descuento (F9), propina, nota y cantidad (F3): todo se escribe en el mismo ticket
  async function openExtra(what, toggle = true) {
    if (!lines.length) return;
    extra = toggle && extra === what ? '' : what;
    await tick();
    document.querySelector('.extra input')?.focus();
  }
  const selected = $derived(lines.find((l) => l.key === selKey) ?? lines.at(-1));
  function focusQty() {
    if (!selected || selected.kind === 'package') return;
    selKey = selected.key;
    document.getElementById('cant-' + selected.key)?.focus();
  }
  function setQty(l, e) {
    const n = Math.floor(Number(e.currentTarget.value));
    if (Number.isFinite(n) && n >= 1) l.qty = Math.min(n, maxQty(l));
    e.currentTarget.value = l.qty;
  }

  // ── citas de hoy que faltan por cobrar: primero quien ya llegó
  const pending = $derived(appts.filter((a) => a.status === 'scheduled').sort((a, b) => !!b.arrived_at - !!a.arrived_at || a.starts_at.localeCompare(b.starts_at)));
  const day = $derived([...pending, ...appts.filter((a) => a.status !== 'scheduled')]);

  // ── buscador
  const catalog = $derived([
    ...services.map((x) => ({ ...x, kind: 'service' })),
    ...products.map((x) => ({ ...x, kind: 'product' })),
    ...(client ? packages.map((x) => ({ ...x, kind: 'package' })) : [])
  ]);
  const term = $derived(q.trim().toLowerCase());
  const results = $derived(term ? catalog.filter((x) => x.name.toLowerCase().includes(term) || x.barcode?.toLowerCase().includes(term)).slice(0, 30) : []);
  $effect(() => {
    term;
    hit = 0;
  });
  const inCat = (s) => catPick === 'all' || (catPick === 'none' ? s.category_id == null : s.category_id === catPick);
  const qtyIn = (kind, id) => lines.filter((l) => l.kind === kind && l.id === id).reduce((n, l) => n + l.qty, 0);
  const isOut = (x) => x.kind === 'product' && x.stock < 1;
  function add(x) {
    if (x.kind === 'service') addService(x);
    else if (x.kind === 'product') addProduct(x);
    else addPackage(x);
  }
  function pick(x) {
    add(x);
    q = '';
  }
  function onSearchKey(e) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      if (results.length) hit = (hit + (e.key === 'ArrowDown' ? 1 : -1) + results.length) % results.length;
    } else if (e.key === 'Enter') {
      e.preventDefault();
      // un lector de códigos teclea el código y Enter: si coincide exacto, se agrega ese producto
      const scanned = catalog.find((x) => x.barcode && x.barcode.toLowerCase() === term);
      const chosen = scanned ?? results[hit];
      if (!chosen) return;
      if (isOut(chosen)) error = `${chosen.name} está agotado.`;
      else pick(chosen);
    } else if (e.key === 'Escape') {
      q = '';
    }
  }

  // ── atajos de teclado (equipo de escritorio)
  function onKey(e) {
    if (!cash || payOpen || document.querySelector('dialog[open]')) return;
    const typing = ['INPUT', 'TEXTAREA', 'SELECT'].includes(e.target?.tagName);
    const run = (fn) => (e.preventDefault(), fn());
    if (e.key === 'F2') run(() => selected && removeLine(selected));
    else if (e.key === 'F3') run(focusQty);
    else if (e.key === 'F6') run(holdTicket);
    else if (e.key === 'F9') run(() => openExtra('desc', false));
    else if (e.key === 'F12') run(startPay);
    else if (!typing && (e.key === 'Delete' || e.key === 'Backspace') && selected) run(() => removeLine(selected));
  }
</script>

{#snippet fila(x, kind, meta, onclick, o = {})}
  {@const n = qtyIn(kind, x.id)}
  <button type="button" class="fila" class:on={n > 0} class:active={o.active} role={o.role} aria-selected={o.role ? !!o.active : undefined} disabled={o.disabled} {onclick}>
    {#if x.photo_id}<ProductThumb name={x.name} photoId={x.photo_id} size={44} />{/if}
    <span class="que"><b>{x.name}</b><small class:low={o.low}>{meta}</small></span>
    <span class="precio">{money(x.price_cents)}</span>
    <span class="mas" aria-hidden={!n}>{#if n}{n}<span class="sr-only"> en el ticket</span>{:else}<Icon name="plus" size={18} />{/if}</span>
  </button>
{/snippet}

{#if !ready}
  <PageHeader title="Cobrar" />
  <LoadingState />
{:else if !branches.id}
  <PageHeader title="Cobrar" />
  <EmptyState title="No hay sucursales activas" description="Activa o crea una sucursal en Ajustes para poder cobrar." />
{:else if !cash}
  <PageHeader title="Abre la caja" description="Cuenta el efectivo con el que empiezas el día. Con eso el corte cuadra al final.">
    {#snippet actions()}<BranchPicker onchange={load} />{/snippet}
  </PageHeader>
  {#if error}<InlineNotice tone="danger" message={error} />{/if}
  <form class="abrir" onsubmit={openCash}>
    <label class="field">Efectivo inicial <input class="grande" inputmode="decimal" bind:value={opening} placeholder="0.00" /></label>
    <UsdRate bind:cents={openRate} />
    <button type="submit" class="btn lg">Abrir caja y cobrar</button>
  </form>
{:else}
  <div class="pos">
    <section class="catalogo" aria-label="Catálogo" inert={payOpen}>
      <div class="arriba">
        <div>
          <h1>Cobrar</h1>
          <p>Caja abierta: {plural(cash.sales, 'venta', 'ventas')}, {money(cash.expected_cents)} en efectivo</p>
        </div>
        <BranchPicker onchange={load} />
        <div class="buscar">
          <Icon name="search" size={18} />
          <input bind:this={searchEl} type="search" placeholder="Servicio, producto o código" aria-label="Buscar un servicio o producto" autocomplete="off" bind:value={q} onkeydown={onSearchKey} />
          {#if q}<button type="button" class="icon-btn" aria-label="Limpiar búsqueda" onclick={() => (q = '')}><Icon name="x" size={16} /></button>{/if}
        </div>
      </div>

      {#if error && !payOpen}<InlineNotice tone="danger" message={error} />{/if}

      {#if term}
        <p class="nota">{plural(results.length, 'resultado', 'resultados')}{#if results.length}<span class="only-pc">. Enter agrega el marcado</span>{/if}</p>
        <div class="lista" role="listbox" aria-label="Resultados">
          {#each results as x, i (x.kind + x.id)}
            {@render fila(x, x.kind, x.kind === 'service' ? `${x.duration_min} min` : x.kind === 'product' ? (x.stock < 1 ? 'Agotado' : `Quedan ${x.stock}`) : `Paquete de ${x.sessions} sesiones`, () => pick(x), { active: i === hit, role: 'option', disabled: isOut(x), low: isOut(x) })}
          {:else}
            <p class="nota">Nada coincide con «{q.trim()}». Revisa cómo está escrito.</p>
          {/each}
        </div>
      {:else}
        {#if pending.length && tab !== 'appts'}
          <h2 class="siguen">Citas por cobrar</h2>
          <div class="citas">
            {#each pending.slice(0, 3) as a (a.id)}
              <button type="button" class="cita" class:on={appointmentId === a.id} aria-pressed={appointmentId === a.id} onclick={() => addAppointment(a)}>
                <span class="hora">{fmtTime(a.starts_at, tz)}{#if a.arrived_at}<em>Ya llegó</em>{/if}</span>
                <b>{a.client_name}</b>
                <small>{a.service_name}</small>
              </button>
            {/each}
          </div>
        {/if}

        <div class="temas" role="group" aria-label="Qué cobrar">
          {#each [['services', 'Servicios'], ['products', 'Productos'], ['packages', 'Paquetes'], ['appts', 'Citas']] as [v, label] (v)}
            <button type="button" aria-pressed={tab === v} onclick={() => (tab = v)}>{label}</button>
          {/each}
        </div>

        {#if tab === 'services' && cats.length}
          <div class="chips cats">
            {#each [['all', 'Todas'], ...cats.map((c) => [c.id, c.name]), ...(services.some((x) => x.category_id == null) ? [['none', 'Sin categoría']] : [])] as [v, label] (v)}
              <button type="button" class="chip" aria-pressed={catPick === v} onclick={() => (catPick = v)}>{label}</button>
            {/each}
          </div>
        {/if}

        {#if tab === 'appts'}
          <div class="lista una">
            {#each day as a (a.id)}
              <button type="button" class="fila" class:on={appointmentId === a.id} onclick={() => addAppointment(a)}>
                <span class="hr">{fmtTime(a.starts_at, tz)}</span>
                <span class="que"><b>{a.client_name}</b><small>{a.service_name} con {a.staff_name}{a.deposit_status === 'paid' ? `, anticipo de ${money(a.deposit_cents)} pagado` : ''}</small></span>
                {#if a.status === 'completed'}<span class="badge muted">Cobrada</span>{/if}
                <span class="precio">{money(a.price_cents)}</span>
              </button>
            {:else}
              <p class="nota">Hoy no hay citas en esta sucursal.</p>
            {/each}
          </div>
        {:else}
          {#if tab === 'packages' && packages.length && !client}<p class="nota">Elige primero al cliente en el ticket: el paquete se guarda a su nombre.</p>{/if}
          <div class="lista">
            {#if tab === 'services'}
              {#each services.filter(inCat) as s (s.id)}{@render fila(s, 'service', `${s.duration_min} min`, () => addService(s))}{/each}
            {:else if tab === 'products'}
              {#each products as x (x.id)}{@render fila(x, 'product', x.stock < 1 ? 'Agotado' : `Quedan ${x.stock}`, () => addProduct(x), { disabled: x.stock < 1, low: x.stock < 1 })}{/each}
            {:else}
              {#each packages as k (k.id)}{@render fila(k, 'package', `${k.sessions} sesiones${k.valid_days ? `, ${k.valid_days} días` : ''}`, () => addPackage(k), { disabled: !client })}{/each}
            {/if}
          </div>
          {#if !(tab === 'services' ? services : tab === 'products' ? products : packages).length}
            <div class="vacio">
              <p>Aún no tienes {tab === 'services' ? 'servicios' : tab === 'products' ? 'productos' : 'paquetes'}.</p>
              <a class="btn ghost sm" href={tab === 'products' ? '/panel/inventario' : '/panel/servicios'}>Agregar en {tab === 'products' ? 'Inventario' : 'Servicios'}</a>
            </div>
          {/if}
        {/if}
      {/if}
    </section>

    <!-- la hoja: armar, pagar y entregar el cambio pasan aquí mismo -->
    <button type="button" class="scrim" class:open={ticketOpen} aria-label="Cerrar el ticket" tabindex="-1" onclick={closeTicket}></button>
    <aside class="ticket" class:open={ticketOpen} aria-label="Ticket de venta">
      {#if payOpen}
        <PayPanel bind:open={payOpen} bind:locked={payLocked} due={Math.max(toPay, 0)} {items} branchId={branches.id} saleKey={token} {point} disabled={net.offline ? [...disabledMethods, 'card', 'transfer'] : disabledMethods} usdRate={cash?.usd_rate_cents} onpay={sell} />
      {:else}
        {#if receipt && !lines.length}
          <div class="hecho sobre-tinta" role="status">
            <p><Icon name="check" size={18} />{receipt.queued ? 'Venta guardada sin internet' : `Venta #${receipt.folio} registrada`}</p>
            <span>{receipt.change_cents ? 'Entrega de cambio' : 'Total de la venta'}</span>
            <strong>{money(receipt.change_cents || receiptPaid)}</strong>
            {#if receipt.change_cents}<small>de una venta de {money(receiptPaid)}</small>{/if}
          </div>
          <div class="despues">
            {#if receipt.queued}
              <p class="nota">{net.pending.some((p) => p.id === receipt.id) ? 'Se enviará sola al volver la conexión.' : 'Ya quedó registrada en el sistema.'} El ticket se puede imprimir desde el historial.</p>
            {:else if printing.issue}
              <InlineNotice tone="danger"><b>No se imprimió el ticket.</b> {printing.issue} La venta sí quedó registrada.</InlineNotice>
              <button type="button" class="btn ghost" disabled={printing.busy} onclick={retryPrint}>{printing.busy ? 'Imprimiendo…' : 'Reintentar'}</button>
              <button type="button" class="btn ghost" onclick={() => printInBrowser(receipt)}>Imprimir con el navegador</button>
            {:else}
              <button type="button" class="btn ghost" disabled={printing.busy} onclick={() => (autoPrints() ? printSale(receipt) : printInBrowser(receipt))}><Icon name="printer" size={18} />{printing.busy ? 'Imprimiendo…' : autoPrints() ? 'Reimprimir ticket' : 'Imprimir ticket'}</button>
            {/if}
            <button type="button" class="btn m-only" onclick={closeTicket}>Nueva venta</button>
          </div>
        {/if}

        <div class="t-top">
          <header>
            <h2>{client?.name ?? 'Venta nueva'}</h2>
            {#if lines.length}
              <button type="button" class="link" title="Guarda esta venta para atender a alguien más (F6)" onclick={holdTicket}>Dejar en espera</button>
              <button type="button" class="icon-btn" title="Vaciar el ticket" aria-label="Vaciar el ticket" onclick={clearTicket}><Icon name="trash" size={18} /></button>
            {/if}
            <button type="button" class="icon-btn m-only" aria-label="Seguir agregando" onclick={closeTicket}><Icon name="x" size={20} /></button>
          </header>

          {#if !client}
            <input type="search" placeholder="Agregar cliente (opcional)" aria-label="Buscar cliente" bind:value={clientQuery} oninput={searchClient} />
            {#each clientResults as c (c.id)}<button type="button" class="elige" onclick={() => ((client = c), (clientResults = []), (clientQuery = ''))}><b>{c.name}</b><small>{c.phone}</small></button>{/each}
          {:else if !appointmentId}
            <button type="button" class="link" onclick={() => (client = null)}>Quitar cliente</button>
          {/if}

          {#if loyalty}
            <div class="lealtad">
              {#if loyalty.ready}
                <span>Premio listo: <b>{loyalty.reward}</b></span><button type="button" class="btn sm" onclick={redeemReward}>Canjear</button>
              {:else}
                <span>Lleva <b>{loyalty.stamps} de {loyalty.visits_required}</b> visitas para su premio</span>
              {/if}
            </div>
          {/if}
          {#if loyaltyMsg}<p class="nota" role="status">{loyaltyMsg}</p>{/if}
        </div>

        <div class="t-body">
          {#if !lines.length}
            {#if !receipt}<p class="nota">Toca un servicio o una cita y aparece aquí.</p>{/if}
          {:else}
            <ul class="lineas">
              {#each lines as l (l.key)}
                <li class:on={selected?.key === l.key}>
                  <b>{l.name}</b>
                  <span class="precio">{money(l.qty * l.unit)}</span>
                  <div class="abajo">
                    {#if l.kind === 'package'}
                      <small>Se le abona al cliente al cobrar</small>
                      <button type="button" class="icon-btn" aria-label="Quitar {l.name}" onclick={() => removeLine(l)}><Icon name="trash" size={16} /></button>
                    {:else}
                      <div class="cant" role="group" aria-label="Cantidad de {l.name}">
                        <button type="button" title={l.qty === 1 ? 'Quitar (F2)' : undefined} aria-label={l.qty === 1 ? `Quitar ${l.name}` : 'Una menos'} onclick={() => bump(l, -1)}>{#if l.qty === 1}<Icon name="trash" size={16} />{:else}−{/if}</button>
                        <input id="cant-{l.key}" inputmode="numeric" title="Cantidad (F3)" aria-label="Cantidad" value={l.qty} onfocus={(e) => ((selKey = l.key), e.currentTarget.select())} onchange={(e) => setQty(l, e)} onkeydown={(e) => e.key === 'Enter' && e.currentTarget.blur()} />
                        <button type="button" aria-label="Una más" disabled={l.qty >= maxQty(l)} onclick={() => bump(l, 1)}>+</button>
                      </div>
                      {#if l.kind === 'service'}
                        <select bind:value={l.staffId} aria-label="Quién lo realizó" class:falta={!l.staffId}>
                          <option value="">¿Quién atendió?</option>
                          {#each staff as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
                        </select>
                      {/if}
                    {/if}
                  </div>
                </li>
              {/each}
            </ul>

            <div class="chips agregar">
              {#each clientPkgs as k (k.id)}
                <button type="button" class="chip" disabled={!pkgUsable(k)} onclick={() => addPackagePayment(k)}>Usar {k.name} (quedan {k.remaining - pkgUsed(k)})</button>
              {/each}
              <button type="button" class="chip" title="Descuento (F9)" aria-expanded={extra === 'desc'} onclick={() => openExtra('desc')}>Descuento</button>
              <button type="button" class="chip" aria-expanded={extra === 'tip'} onclick={() => openExtra('tip')}>Propina</button>
              <button type="button" class="chip" aria-expanded={extra === 'note'} onclick={() => openExtra('note')}>Nota</button>
            </div>

            {#if extra === 'desc'}
              <div class="extra">
                <label class="field">Descuento en pesos <input inputmode="decimal" bind:value={discount} placeholder="0.00" /></label>
                <div class="chips">{#each [5, 10, 15, 20] as p (p)}<button type="button" class="chip" aria-pressed={discountCents > 0 && discountCents === Math.round((subtotal * p) / 100)} onclick={() => (discount = toPesos(Math.round((subtotal * p) / 100)))}>{p} %</button>{/each}</div>
              </div>
            {:else if extra === 'tip'}
              <div class="extra">
                <div class="chips">{#each [['none', 'Sin propina'], ['10', '10 %'], ['15', '15 %'], ['20', '20 %'], ['custom', 'Otra']] as [v, label] (v)}<button type="button" class="chip" aria-pressed={tipMode === v} onclick={() => (tipMode = v)}>{label}</button>{/each}</div>
                {#if tipMode === 'custom'}<label class="field">Propina en pesos <input inputmode="decimal" placeholder="0.00" bind:value={tipCustom} /></label>{/if}
                {#if tipCents > 0 && staffIds.length > 1}
                  <label class="field">Para quién
                    <select bind:value={tipStaffId}><option value="">Sin asignar</option>{#each staff.filter((s) => staffIds.includes(s.id)) as s (s.id)}<option value={s.id}>{s.name}</option>{/each}</select>
                  </label>
                {/if}
              </div>
            {:else if extra === 'note'}
              <div class="extra"><label class="field">Nota de la venta <input bind:value={note} maxlength="500" /></label></div>
            {/if}

            {#if discountCents || tipCents || prepaid.length || (note && extra !== 'note')}
              <dl>
                <div><dt>Subtotal</dt><dd>{money(subtotal)}</dd></div>
                {#if discountCents}<div><dt>Descuento <button type="button" class="link" onclick={() => (discount = '')}>Quitar</button></dt><dd>−{money(discountCents)}</dd></div>{/if}
                {#if tipCents}<div><dt>Propina</dt><dd>{money(tipCents)}</dd></div>{/if}
                {#each prepaid as p (p.key)}
                  <div><dt>{p.method === 'deposit' ? 'Anticipo ya pagado' : p.name}{#if p.method === 'package'} <button type="button" class="link" onclick={() => (prepaid = prepaid.filter((x) => x !== p))}>Quitar</button>{/if}</dt><dd>−{money(toCents(p.amount))}</dd></div>
                {/each}
                {#if note && extra !== 'note'}<div><dt>Nota: {note}</dt></div>{/if}
              </dl>
            {/if}
            {#if toPay < 0}<p class="error" role="alert">Lo ya pagado supera el total. Quita un paquete o revisa el descuento.</p>{/if}
          {/if}

          {#if held.length}
            <div class="espera">
              <button type="button" class="abre" aria-expanded={heldOpen} title="Ventas en espera (F6)" onclick={openHeld}>{plural(held.length, 'venta', 'ventas')} en espera<Icon name="chevron-down" size={18} /></button>
              {#if heldOpen}
                <ul>
                  {#each held as t (t.id)}
                    <li>
                      <span class="que"><b>{t.client?.name ?? t.lines[0]?.name}</b><small>{fmtTime(new Date(t.at).toISOString(), tz)}, {money(heldTotal(t))}</small></span>
                      <button type="button" class="btn ghost sm" onclick={() => resumeHeld(t.id)}>Retomar</button>
                      <button type="button" class="icon-btn" aria-label="Descartar" onclick={() => dropHeld(t.id)}><Icon name="trash" size={16} /></button>
                    </li>
                  {/each}
                </ul>
              {/if}
            </div>
          {/if}
        </div>

        {#if lines.length}
          <div class="t-foot sobre-tinta">
            <div class="grand"><span>{prepaid.length ? 'Por cobrar' : 'Total'}</span><strong>{money(Math.max(toPay, 0))}</strong></div>
            <button type="button" class="pay-btn" disabled={!canPay} onclick={startPay}>Cobrar<kbd>F12</kbd></button>
          </div>
        {/if}
      {/if}
    </aside>

    <!-- celular: el total siempre a la vista en cuanto hay algo que cobrar -->
    {#if lines.length || held.length}
      <div class="m-pay">
        <button type="button" class="m-ticket" onclick={() => ((ticketOpen = true), (heldOpen = !lines.length))}>
          {#if lines.length}<strong>{money(Math.max(toPay, 0))}</strong><small>{plural(items, 'artículo', 'artículos')}, ver ticket</small>{:else}<strong>{held.length} en espera</strong><small>Toca para retomar</small>{/if}
        </button>
        {#if lines.length}<button type="button" class="m-go" disabled={!canPay} onclick={startPay}>Cobrar</button>{/if}
      </div>
    {/if}
  </div>
{/if}

<style>
  .abrir { display: grid; gap: 20px; max-width: 420px; padding-top: 24px; border-top: 3px solid var(--text); }
  .abrir .field { margin: 0; }
  input.grande { min-height: 64px; font-size: 1.75rem; font-weight: 600; font-variant-numeric: tabular-nums; }

  .pos { display: grid; gap: 32px; align-items: start; }
  .nota { margin: 0; color: var(--muted); font-size: 0.9375rem; line-height: 1.5; }
  .precio { font-weight: 600; font-variant-numeric: tabular-nums lining-nums; white-space: nowrap; }
  .link { min-height: 32px; padding: 0; font: inherit; font-size: 0.875rem; color: var(--accent); background: none; border: 0; text-decoration: underline; text-underline-offset: 3px; cursor: pointer; }
  .only-pc, kbd { display: none; }
  @media (hover: hover) and (pointer: fine) { .only-pc { display: inline; } }

  /* ── catálogo: sobre el lienzo, sin cajas */
  .catalogo { min-width: 0; container-type: inline-size; transition: opacity var(--dur-ui) var(--ease); }
  .catalogo[inert] { opacity: 0.4; }
  .arriba { display: flex; flex-wrap: wrap; align-items: center; gap: 12px 24px; margin-bottom: 28px; }
  .arriba > :first-child { flex: 1 1 auto; }
  h1 { margin: 0; font-size: 1.875rem; font-weight: 800; letter-spacing: -0.03em; line-height: 1.15; }
  .arriba p { margin: 4px 0 0; color: var(--muted); font-size: 0.9375rem; font-variant-numeric: tabular-nums; }
  .buscar { flex: 1 1 260px; max-width: 360px; display: flex; align-items: center; gap: 10px; padding-left: 14px; color: var(--muted); background: var(--surface); border: 1px solid var(--control-border); border-radius: var(--radius-sm); }
  .buscar:focus-within { border-color: var(--accent); outline: 2px solid var(--accent); outline-offset: -1px; }
  .buscar input, .buscar input:hover, .buscar input:focus { flex: 1; min-width: 0; min-height: 46px; margin: 0; padding: 0; border: 0; outline: 0; box-shadow: none; background: transparent; }

  .buscar input::-webkit-search-cancel-button { display: none; }

  /* las citas llevan la línea de la agenda; la elegida se llena, como en la portada */
  .siguen { margin: 0 0 12px; font-size: 1rem; font-weight: 600; letter-spacing: -0.01em; }
  .citas { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; margin-bottom: 20px; }
  .cita { display: grid; align-content: start; gap: 2px; min-width: 0; padding: 14px 12px 14px 0; font: inherit; line-height: 1.35; text-align: left; color: inherit; background: none; border: 0; border-top: 3px solid var(--text); cursor: pointer; transition: background-color var(--dur-ui) var(--ease), padding var(--dur-ui) var(--ease), border-radius var(--dur-ui) var(--ease); }
  .cita .hora { display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 10px; margin-bottom: 4px; font-size: 1.75rem; font-weight: 700; line-height: 1.1; letter-spacing: -0.035em; font-variant-numeric: tabular-nums; }
  .cita em { font-size: 0.875rem; font-style: normal; font-weight: 600; letter-spacing: 0; color: var(--accent); }
  .cita small { color: var(--muted); font-size: 0.875rem; }
  .cita b { font-weight: 600; }
  .cita:hover:not(.on) .hora { color: var(--accent); }
  .cita.on { padding-left: 14px; background: var(--mark); border-color: var(--accent); border-radius: 12px; color: var(--mark-ink); }
  .cita.on :is(small, em) { color: inherit; }

  .temas { display: flex; gap: 24px; overflow-x: auto; scrollbar-width: none; border-bottom: 1px solid var(--border); }
  .temas button { flex: none; min-height: 48px; padding: 0; font: inherit; font-size: 1.0625rem; font-weight: 600; color: var(--muted); background: none; border: 0; border-bottom: 3px solid transparent; cursor: pointer; transition: color var(--dur-ui) var(--ease), border-color var(--dur-ui) var(--ease); }
  .temas button:hover { color: var(--text); }
  .temas button[aria-pressed='true'] { color: var(--text); border-color: var(--accent); }
  .temas button:focus-visible { outline-offset: -3px; }
  .cats { margin: 16px 0 4px; }
  .temas ~ .nota, .vacio { padding: 20px 0; }
  .vacio p { margin: 0 0 12px; }

  /* lista de precios: todo el renglón se toca */
  .lista { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 300px), 1fr)); column-gap: 32px; margin-top: 4px; }
  .lista.una { grid-template-columns: minmax(0, 1fr); }
  .fila { display: flex; align-items: center; gap: 12px; width: 100%; min-height: 68px; padding: 10px 0; font: inherit; text-align: left; color: var(--text); background: none; border: 0; border-bottom: 1px solid var(--border); cursor: pointer; }
  .que { flex: 1 1 auto; min-width: 0; display: grid; gap: 1px; line-height: 1.35; }
  .que b { font-weight: 600; }
  .que small { color: var(--muted); font-size: 0.875rem; }
  .que small.low { color: var(--danger); }
  .hr { flex: none; width: 3.5rem; font-weight: 700; font-variant-numeric: tabular-nums; }
  .mas { flex: none; display: grid; place-items: center; width: 32px; height: 32px; border-radius: 50%; color: var(--accent); background: var(--surface-2); font-size: 0.9375rem; font-weight: 700; font-variant-numeric: tabular-nums; transition: background-color var(--dur-press) var(--ease), color var(--dur-press) var(--ease), transform var(--dur-press) var(--ease); }
  .fila:hover:not(:disabled) .mas, .fila.active .mas { background: var(--accent-soft); }
  .fila:hover:not(:disabled) .que b, .fila.active .que b { color: var(--accent); }
  .fila:active:not(:disabled) .mas { transform: scale(0.88); }
  .fila.on .mas, .fila.on:hover:not(:disabled) .mas { background: var(--mark); color: var(--mark-ink); }
  .fila.active { background: var(--accent-soft); box-shadow: 0 0 0 8px var(--accent-soft); border-color: transparent; border-radius: 4px; }
  .fila:disabled { cursor: not-allowed; opacity: 0.55; }

  /* ── la hoja */
  .ticket { display: flex; flex-direction: column; min-width: 0; overflow: hidden; background: var(--surface); border: 1px solid var(--border); border-radius: 16px; }
  .t-top { flex: none; display: grid; gap: 8px; padding: 16px 20px 12px; }
  .t-top header { display: flex; align-items: center; gap: 2px; min-height: 44px; }
  .t-top h2 { flex: 1; min-width: 0; margin: 0; font-size: 1.25rem; letter-spacing: -0.02em; overflow-wrap: anywhere; }
  .t-top header .icon-btn:last-child { margin-right: -10px; }
  .t-top > input { margin: 0; }
  .t-top header .link { flex: none; min-height: 44px; margin-right: 4px; }
  .t-top > .link { justify-self: start; margin-top: -8px; }
  .elige { display: flex; justify-content: space-between; align-items: center; gap: 12px; min-height: 48px; padding: 0 4px; font: inherit; color: inherit; text-align: left; background: none; border: 0; border-bottom: 1px solid var(--border); cursor: pointer; }
  .elige:hover b { color: var(--accent); }
  .elige b { font-weight: 600; }
  .elige small { color: var(--muted); }
  .lealtad { display: flex; align-items: center; justify-content: space-between; gap: 12px; font-size: 0.9375rem; color: var(--accent); }

  .t-body { flex: 1 1 auto; min-height: 0; overflow-y: auto; padding: 0 20px 20px; }
  .lineas { list-style: none; margin: 0; padding: 0; }
  .lineas li { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 6px 12px; padding: 14px 0 12px; border-top: 1px solid var(--border); }
  .lineas b { font-weight: 600; line-height: 1.35; }
  .abajo { grid-column: 1 / -1; display: flex; align-items: center; gap: 12px; }
  .abajo small { flex: 1; color: var(--muted); font-size: 0.875rem; }
  .cant { flex: none; display: flex; align-items: center; border-radius: 10px; background: var(--surface-2); }
  .cant button { display: grid; place-items: center; width: 40px; height: 40px; padding: 0; font: inherit; font-size: 1.25rem; color: var(--text); background: none; border: 0; border-radius: 10px; cursor: pointer; }
  .cant button:hover:not(:disabled) { color: var(--accent); }
  .cant button:disabled { opacity: 0.35; cursor: not-allowed; }
  .cant input, .cant input:hover { width: 36px; min-height: 40px; margin: 0; padding: 0; text-align: center; font-weight: 600; font-variant-numeric: tabular-nums; background: transparent; border: 0; border-radius: 6px; box-shadow: none; }
  .abajo select { flex: 1 1 0; min-width: 0; min-height: 40px; margin: 0; border-color: transparent; background-color: transparent; }
  .abajo select:hover { border-color: var(--control-border); }
  .abajo select.falta { color: var(--accent); font-weight: 500; }
  @media (pointer: coarse) { .cant button { width: 44px; height: 44px; } .cant input, .abajo select { min-height: 44px; } }

  .agregar { margin: 4px 0 0; padding-top: 16px; border-top: 1px solid var(--border); }
  .agregar .chip[aria-expanded='true'] { border-color: var(--accent); color: var(--accent); font-weight: 600; }
  .extra { display: grid; gap: 12px; padding-top: 16px; }
  .extra .field, .extra .chips { margin: 0; }
  dl { display: grid; gap: 6px; margin: 16px 0 0; font-variant-numeric: tabular-nums lining-nums; }
  dl div { display: flex; justify-content: space-between; gap: 12px; }
  dt { min-width: 0; color: var(--muted); overflow-wrap: anywhere; }
  dt .link { margin-left: 6px; }
  dd { margin: 0; font-weight: 500; }

  .espera { margin-top: 20px; border-top: 1px solid var(--border); }
  .abre { display: flex; align-items: center; justify-content: space-between; width: 100%; min-height: 52px; padding: 0; font: inherit; font-weight: 600; color: inherit; background: none; border: 0; cursor: pointer; }
  .abre[aria-expanded='true'] :global(svg) { transform: rotate(180deg); }
  .espera ul { list-style: none; margin: 0; padding: 0; }
  .espera li { display: flex; align-items: center; gap: 8px; padding: 8px 0; }

  /* total y botón: mismo lugar al armar y al pagar (PayPanel usa estas clases) */
  .ticket :global(.t-foot) { flex: none; display: grid; gap: 12px; padding: 16px 20px calc(20px + env(safe-area-inset-bottom)); background: var(--ink); color: var(--ink-text); }
  .ticket :global(.grand) { display: flex; justify-content: space-between; align-items: baseline; gap: 12px; }
  .ticket :global(.grand span) { font-weight: 600; }
  .ticket :global(.grand strong) { font-weight: 700; font-variant-numeric: tabular-nums lining-nums; font-size: 2.5rem; line-height: 1.1; letter-spacing: -0.04em; }
  .ticket :global(.pay-btn) { display: flex; align-items: center; justify-content: center; gap: 12px; min-height: 60px; padding: 0 20px; font: inherit; font-size: 1.125rem; font-weight: 700; color: var(--btn-ink); background: var(--btn); border: 0; border-radius: 12px; cursor: pointer; transition: background-color var(--dur-ui) var(--ease), transform var(--dur-press) var(--ease); }
  .ticket :global(.pay-btn:hover:not(:disabled)) { background: var(--btn-hover); }
  .ticket :global(.pay-btn:active:not(:disabled)) { transform: translateY(1px); }
  .ticket :global(.pay-btn:disabled) { opacity: 0.6; cursor: not-allowed; }
  @media (hover: hover) and (pointer: fine) { .ticket :global(.pay-btn kbd) { display: inline; padding: 1px 6px; font: inherit; font-size: 0.75rem; font-weight: 600; border: 1px solid currentColor; border-radius: 4px; opacity: 0.7; } }

  /* venta hecha: lo que urge es cuánto cambio entregar */
  .hecho { flex: none; display: grid; gap: 2px; padding: 20px 20px 24px; background: var(--ink); color: var(--ink-text); animation: baja 240ms var(--ease); }
  @keyframes baja { from { clip-path: inset(0 0 100% 0); } to { clip-path: inset(0); } }
  .hecho p { display: flex; align-items: center; gap: 8px; margin: 0 0 20px; font-weight: 600; }
  .hecho span { color: var(--ink-muted); }
  .hecho strong { font-size: 3.25rem; line-height: 1.05; letter-spacing: -0.04em; font-variant-numeric: tabular-nums lining-nums; }
  .hecho small { color: var(--ink-muted); font-size: 0.9375rem; }
  .despues { flex: none; display: grid; gap: 8px; padding: 16px 20px 8px; }

  .m-only { display: none; }
  .scrim, .m-pay { display: none; }
  @media (min-width: 900px) {
    .pos { grid-template-columns: minmax(0, 1fr) clamp(332px, 30vw, 392px); }
    .ticket { position: sticky; top: 84px; height: calc(100dvh - 172px); min-height: 460px; }
  }

  /* celular y tableta vertical: la hoja sube desde abajo */
  @media (max-width: 899px) {
    .pos { padding-bottom: 72px; }
    .buscar { flex-basis: 100%; max-width: none; }
    .arriba { margin-bottom: 24px; }
    .btn.m-only { display: inline-flex; }
    .icon-btn.m-only { display: grid; }
    .m-pay { position: fixed; inset: auto 10px calc(84px + env(safe-area-inset-bottom)); z-index: 35; display: flex; padding: 6px; border-radius: 20px; background: var(--ink); color: var(--ink-text); box-shadow: var(--shadow); }
    .m-pay button { min-height: 52px; font-family: inherit; border: 0; border-radius: 14px; cursor: pointer; }
    .m-ticket { flex: 1; font-size: 0.875rem; display: grid; align-content: center; padding: 0 14px; line-height: 1.25; text-align: left; color: inherit; background: none; }
    .m-ticket strong { font-size: 1.25rem; letter-spacing: -0.02em; font-variant-numeric: tabular-nums lining-nums; }
    .m-ticket small { color: var(--ink-muted); }
    .m-go { padding: 0 28px; font-weight: 700; font-size: 1.0625rem; color: var(--ink-rev-text); background: var(--ink-rev); }
    .m-go:disabled { opacity: 0.6; }
    .scrim { display: block; position: fixed; inset: 0; z-index: 55; border: 0; padding: 0; background: var(--scrim); opacity: 0; pointer-events: none; transition: opacity 200ms var(--ease); }
    .scrim.open { opacity: 1; pointer-events: auto; }
    .ticket { position: fixed; inset: auto 0 0; z-index: 60; max-height: 92dvh; border: 0; border-radius: 20px 20px 0 0; transform: translateY(105%); visibility: hidden; transition: transform 260ms var(--ease), visibility 0s linear 260ms; box-shadow: var(--shadow); }
    .ticket.open { transform: none; visibility: visible; transition: transform 260ms var(--ease); }
    .t-top > input { min-height: 48px; }
  }
  @container (max-width: 480px) {
    .citas { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .cita:nth-child(3) { display: none; }
    .temas { gap: 18px; }
  }
  @media (prefers-reduced-motion: reduce) { .ticket, .ticket.open, .scrim { transition: none; } .hecho { animation: none; } }
</style>
