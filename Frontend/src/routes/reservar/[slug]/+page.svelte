<script>
  import Avatar from '$lib/Avatar.svelte';
  import Icon from '$lib/Icon.svelte';
  import { onDestroy, onMount } from 'svelte';
  import { page } from '$app/state';
  import PublicLayout from '$lib/PublicLayout.svelte';
  import { money, plural } from '$lib/format.js';
  import BookingCalendar from '$lib/BookingCalendar.svelte';
  import { addDays, fmtTime, longDate } from '$lib/time.js';

  const slug = page.params.slug;
  const call = async (path, body) => {
    const res = await fetch(path, body ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : undefined);
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw Object.assign(new Error(data.error || 'Error inesperado'), { status: res.status });
    return data;
  };

  let info = $state(null);
  let missing = $state(false);
  let error = $state('');
  let step = $state(1); // 1 servicio · 2 lugar y persona · 3 fecha y hora · 4 tus datos
  let service = $state(null);
  let branchId = $state('');
  let staffId = $state('');
  let date = $state('');
  let slots = $state([]);
  let loadingSlots = $state(false);
  let picked = $state(null);
  let busy = $state(false);
  let form = $state({ name: '', phone: '', email: '', notes: '', accept_privacy: false, consent_reminders: false, consent_marketing: false, consent_whatsapp: false });
  let done = $state(null);
  // calendario mensual: los días con horario libre se marcan con una sola consulta por mes
  let monthKey = $state('');
  let available = $state(null);
  let monthSeq = 0;
  $effect(() => {
    const ym = monthKey;
    if (step !== 3 || !service || !branchId || !ym) return;
    const mine = ++monthSeq;
    available = null;
    const q = new URLSearchParams({ service_id: service.id, branch_id: branchId, month: ym, holder });
    if (staffId) q.set('staff_id', staffId);
    call(`/api/public/${slug}/month?${q}`).then(
      (r) => {
        if (mine !== monthSeq) return;
        available = r.days;
        // si el día mostrado no tiene lugar, se salta al primero que sí lo tiene (en el mismo mes)
        if (!r.days.includes(date) && r.days.length && date.slice(0, 7) === ym) {
          date = r.days[0];
          loadSlots();
        }
      },
      () => mine === monthSeq && (available = [])
    );
  });
  let payMethod = $state(''); // mp | transfer: cómo se paga el anticipo cuando hay más de una forma
  // el horario elegido se aparta unos minutos para esta visita: otra persona no lo ve libre mientras se llenan los datos
  const holder = crypto.randomUUID();
  let holdLeft = $state(0); // segundos que le quedan al apartado
  let holdTimer;
  onDestroy(() => clearInterval(holdTimer));
  let seq = 0;
  let joined = $state(false);
  let joining = $state(false);
  let wait = $state(false); // formulario de lista de espera abierto
  let waitForm = $state({ name: '', phone: '', email: '', accept_privacy: false, from: '', to: '' });

  const tz = $derived(info?.business.timezone ?? 'America/Mexico_City');
  const lastDay = $derived(info ? addDays(info.today, info.max_days_ahead) : '');

  onMount(async () => {
    try {
      info = await call(`/api/public/${slug}`);
      date = info.today;
      if (info.branches.length === 1) branchId = String(info.branches[0].id);
      // el correo de lista de espera trae el servicio, la sucursal y el día
      const q = page.url.searchParams;
      // el catálogo público llega con la persona elegida (?persona=)
      if (info.staff.some((p) => String(p.id) === q.get('persona'))) staffId = q.get('persona');
      const svc = info.services.find((s) => String(s.id) === q.get('service'));
      if (svc && info.branches.some((b) => String(b.id) === q.get('branch'))) {
        service = svc;
        branchId = q.get('branch');
        if (/^\d{4}-\d{2}-\d{2}$/.test(q.get('date') ?? '') && q.get('date') >= info.today) date = q.get('date');
        step = 3;
        await loadSlots();
      }
    } catch (e) {
      if (e.status === 404) missing = true;
      else error = e.message;
    }
  });

  function chooseService(s) {
    service = s;
    picked = null;
    step = 2;
  }

  async function loadSlots() {
    picked = null;
    if (!service || !branchId || !date) return;
    const mine = ++seq;
    loadingSlots = true;
    error = '';
    try {
      const q = new URLSearchParams({ service_id: service.id, branch_id: branchId, date, holder });
      if (staffId) q.set('staff_id', staffId);
      const r = await call(`/api/public/${slug}/slots?${q}`);
      if (mine === seq) slots = r.staff;
    } catch (e) {
      if (mine === seq) {
        slots = [];
        error = e.message;
      }
    } finally {
      if (mine === seq) loadingSlots = false;
    }
  }

  // con «cualquiera», un horario puede ofrecerlo más de una persona: se muestra una sola vez
  const merged = $derived.by(() => {
    if (staffId) return slots.flatMap((s) => s.starts.map((iso) => ({ iso, staffId: s.staff_id, who: s.staff_name })));
    const seen = new Map();
    for (const s of slots) for (const iso of s.starts) if (!seen.has(iso)) seen.set(iso, { iso, staffId: 0, who: 'Cualquier profesional' });
    return [...seen.values()].sort((a, b) => a.iso.localeCompare(b.iso));
  });

  // todos los horarios del día en orden: los libres se eligen; los ocupados solo dicen «Ocupado» (sin por quién ni para qué)
  const timeGrid = $derived.by(() => {
    const free = merged.map((m) => ({ ...m, busy: false }));
    const freeIso = new Set(free.map((m) => m.iso));
    const busy = new Set();
    for (const s of slots) if (!staffId || String(s.staff_id) === String(staffId)) for (const iso of s.taken ?? []) if (!freeIso.has(iso)) busy.add(iso);
    return [...free, ...[...busy].map((iso) => ({ iso, staffId: 0, who: '', busy: true }))].sort((a, b) => a.iso.localeCompare(b.iso));
  });

  const canSubmit = $derived(
    !busy && picked && !(service?.deposit_cents && info?.deposit_methods?.length > 1 && !payMethod) && form.name.trim().length >= 2 && form.phone.replace(/\D/g, '').length >= 10 && form.accept_privacy &&
      ((!form.consent_reminders && !form.consent_marketing) || form.email.trim())
  );

  async function pick(m) {
    picked = m;
    holdLeft = 0;
    clearInterval(holdTimer);
    try {
      const r = await call(`/api/public/${slug}/holds`, { service_id: service.id, branch_id: Number(branchId), staff_id: m.staffId, starts_at: m.iso, holder });
      holdLeft = r.seconds;
      holdTimer = setInterval(() => {
        holdLeft -= 1;
        if (holdLeft <= 0) {
          clearInterval(holdTimer);
          expired();
        }
      }, 1000);
    } catch (e) {
      // alguien se les adelantó: se actualizan los horarios
      if (e.status === 409) {
        picked = null;
        await loadSlots();
        error = 'Ese horario acaba de ocuparse. Elige otro.';
      }
    }
  }

  async function expired() {
    picked = null;
    step = 3;
    await loadSlots();
    error = 'El tiempo para apartar tu horario terminó. Elige uno de nuevo.';
  }

  const clock = (n) => `${Math.floor(n / 60)}:${String(n % 60).padStart(2, '0')}`;

  async function submit(e) {
    e.preventDefault();
    if (!canSubmit) return;
    busy = true;
    error = '';
    try {
      const r = await call(`/api/public/${slug}/bookings`, {
        service_id: service.id, branch_id: Number(branchId), staff_id: picked.staffId, starts_at: picked.iso,
        ...form, holder, payment_method: payMethod || (info.deposit_methods?.length === 1 ? info.deposit_methods[0] : '')
      });
      if (r.pay_method === 'transfer') {
        // el anticipo se paga por transferencia: la página de la cita muestra los datos y recibe el comprobante
        location.href = r.manage_path;
        done = r;
        return;
      }
      if (r.pay_url) {
        // la cita queda apartada unos minutos; el pago se hace en Mercado Pago y se regresa al enlace de la cita
        done = r;
        location.href = r.pay_url;
        return;
      }
      done = r;
    } catch (err) {
      error = err.message;
      if (err.status === 409) {
        picked = null;
        await loadSlots();
        step = 3;
      }
    } finally {
      busy = false;
    }
  }

  async function joinWaitlist(e) {
    e.preventDefault();
    joining = true;
    error = '';
    try {
      await call(`/api/public/${slug}/waitlist`, {
        service_id: service.id, branch_id: Number(branchId), staff_id: staffId ? Number(staffId) : 0, date,
        from: waitForm.from, to: waitForm.to, name: waitForm.name, phone: waitForm.phone, email: waitForm.email, accept_privacy: waitForm.accept_privacy
      });
      joined = true;
    } catch (err) {
      error = err.message;
    } finally {
      joining = false;
    }
  }

  const staffName = $derived(staffId ? info?.staff.find((p) => String(p.id) === String(staffId))?.name : 'Cualquier profesional');
</script>

<PublicLayout title={missing ? 'Página no disponible' : (info?.business.name ?? '')} subtitle={info?.business.welcome_text ?? ''} brand={!missing && !!info} businessTheme={info?.theme}>
  {#if missing}
    <div class="card"><p>Esta página de reservas no existe o no está disponible por ahora. Revisa el enlace que te compartió el negocio.</p></div>
  {:else if !info}
    {#if error}<p class="error" role="alert">{error}</p>{:else}<p class="meta">Cargando…</p>{/if}
  {:else if done}
    <div class="card done" role="status">
      {#if done.pay_url}
        <h2>Te llevamos a pagar el anticipo</h2>
        <p>Tu horario está apartado unos minutos. Si no se abre Mercado Pago, <a href={done.pay_url}>entra aquí</a>.</p>
        <p class="meta">Al terminar volverás a tu cita, donde verás la confirmación.</p>
      {:else}
        <h2>Tu cita está agendada</h2>
        <p class="hora">{fmtTime(picked.iso, tz)}</p>
        <p>{service.name}<br />{longDate(picked.iso.slice(0, 10)).replace(/^./, (c) => c.toUpperCase())}</p>
        {#if form.email}<p class="meta">Te enviamos la confirmación a {form.email}.</p>{/if}
      {/if}
      <a class="btn" href={done.manage_path}>Ver o cancelar mi cita</a>
      <p class="meta" style="margin-top: 1rem">Guarda ese enlace: es la única forma de ver o cancelar tu cita sin crear una cuenta.</p>
    </div>
  {:else}
    <ol class="steps" aria-label="Pasos">
      {#each ['Servicio', 'Lugar', 'Horario', 'Tus datos'] as label, i}
        <li aria-current={step === i + 1 ? 'step' : undefined} class:on={step >= i + 1}>
          {#if i + 1 < step}<button type="button" onclick={() => (step = i + 1)}><i>{i + 1}</i>{label}</button>{:else}<span><i>{i + 1}</i>{label}</span>{/if}
        </li>
      {/each}
    </ol>
    {#if error}<p class="error" role="alert">{error}</p>{/if}

    {#if step === 1}
      <div class="svc">
        {#each info.services as s (s.id)}
          <button class="pick" onclick={() => chooseService(s)}>
            <span class="grow"><span class="title">{s.name}</span><span class="meta">{s.duration_min} min{#if s.deposit_cents}{' '}· anticipo {money(s.deposit_cents)}{/if}</span></span>
            {#if s.price_cents !== undefined}<b>{money(s.price_cents)}</b>{/if}
          </button>
        {:else}
          <p class="empty">Por ahora no hay servicios disponibles para reservar en línea.</p>
        {/each}
      </div>
    {:else if step === 2}
      <div class="card">
        <p><b>{service.name}</b> · {service.duration_min} min</p>
        {#if info.branches.length > 1}
          <label class="field">Sucursal
            <select bind:value={branchId}>
              <option value="" disabled>Elige una sucursal</option>
              {#each info.branches as b}<option value={String(b.id)}>{b.name}{b.address ? ` · ${b.address}` : ''}</option>{/each}
            </select>
          </label>
        {:else}
          <p class="meta">{info.branches[0].name}{info.branches[0].address ? ` · ${info.branches[0].address}` : ''}</p>
        {/if}
        <fieldset class="who">
          <legend>¿Con quién?</legend>
          <label class:on={staffId === ''}><input type="radio" name="staff" value="" bind:group={staffId} /><span class="any" aria-hidden="true"><Icon name="users" size={18} /></span><b>Quien esté disponible</b></label>
          {#each info.staff as p (p.id)}<label class:on={staffId === String(p.id)}><input type="radio" name="staff" value={String(p.id)} bind:group={staffId} /><Avatar name={p.name} size="2.4rem" /><b>{p.name}</b></label>{/each}
        </fieldset>
        <div class="form-actions">
          <button class="btn ghost" onclick={() => (step = 1)}>Atrás</button>
          <button class="btn" disabled={!branchId} onclick={() => ((step = 3), loadSlots())}>Continuar</button>
        </div>
      </div>
    {:else if step === 3}
      <div class="card">
        <BookingCalendar value={date} min={info.today} max={lastDay} {available} onmonth={(m) => (monthKey = m)} onpick={(d) => ((date = d), loadSlots())} />
        <p class="meta daymeta">{longDate(date).charAt(0).toUpperCase() + longDate(date).slice(1)} · horario de {tz}</p>
        <div aria-live="polite">
          {#if loadingSlots}
            <p class="meta">Buscando horarios…</p>
          {:else if merged.length === 0}
            <p class="meta">No hay horarios ese día. Prueba con otra fecha{info.staff.length > 1 ? ' o con otra persona' : ''}.</p>
            {#if info.waitlist}
              {#if joined}
                <p class="ok" role="status">Listo. Si se libera un lugar ese día, te avisamos por correo.</p>
              {:else if !wait}
                <button class="btn ghost" onclick={() => (wait = true)}>Avisarme si se libera un lugar</button>
              {:else}
                <form class="wait" onsubmit={joinWaitlist}>
                  <p class="meta">Te escribimos si se libera un horario de {service.name} el {longDate(date)}. El primero que lo reserva, se lo queda.</p>
                  <label class="field">Nombre <input bind:value={waitForm.name} autocomplete="name" required maxlength="120" /></label>
                  <label class="field">Teléfono <input type="tel" bind:value={waitForm.phone} autocomplete="tel" inputmode="tel" required maxlength="30" placeholder="10 dígitos" /></label>
                  <label class="field">Correo <input type="email" bind:value={waitForm.email} autocomplete="email" required maxlength="200" /></label>
                  <div class="row2">
                    <label class="field">Desde (opcional) <input type="time" bind:value={waitForm.from} /></label>
                    <label class="field">Hasta <input type="time" bind:value={waitForm.to} /></label>
                  </div>
                  <label class="check"><input type="checkbox" bind:checked={waitForm.accept_privacy} required /> <span>Acepto el <a href="/aviso/{slug}" target="_blank" rel="noopener">aviso de privacidad</a></span></label>
                  <div class="form-actions">
                    <button type="button" class="btn ghost" onclick={() => (wait = false)}>Cancelar</button>
                    <button class="btn" disabled={joining || !waitForm.accept_privacy}>{joining ? 'Guardando…' : 'Avisarme'}</button>
                  </div>
                </form>
              {/if}
            {/if}
          {:else}
            <div class="times" role="group" aria-label="Horarios del día">
              {#each timeGrid as m (m.iso + m.staffId)}
                {#if m.busy}
                  <span class="time busy" title="Ocupado" aria-label="{fmtTime(m.iso, tz)}, ocupado">{fmtTime(m.iso, tz)}<small>Ocupado</small></span>
                {:else}
                  <button class="time" aria-pressed={picked?.iso === m.iso && picked?.staffId === m.staffId} onclick={() => pick(m)}>
                    {fmtTime(m.iso, tz)}
                  </button>
                {/if}
              {/each}
            </div>
          {/if}
        </div>
        <div class="form-actions">
          <button class="btn ghost" onclick={() => (step = 2)}>Atrás</button>
          <button class="btn" disabled={!picked} onclick={() => (step = 4)}>Continuar</button>
        </div>
      </div>
    {:else}
      <form class="card" onsubmit={submit}>
        {#if holdLeft > 0}<p class="holdnote" role="status">Tu horario está apartado por <b>{clock(holdLeft)}</b> mientras llenas tus datos.</p>{/if}
        <div class="summary">
          <b>{service.name}</b>
          <span>{longDate(picked.iso.slice(0, 10))} · {fmtTime(picked.iso, tz)}</span>
          <span>{picked.staffId ? picked.who : staffName}</span>
          {#if service.deposit_cents}<span class="dep">Anticipo para apartarla: <b>{money(service.deposit_cents)}</b><small>Se descuenta de tu cuenta.</small></span>{/if}
        </div>
        {#if service.deposit_cents && info.deposit_methods?.length > 1}
          <fieldset class="paymeth">
            <legend>¿Cómo pagas el anticipo?</legend>
            <label class="check"><input type="radio" name="paym" value="mp" bind:group={payMethod} /> Tarjeta o Mercado Pago</label>
            <label class="check"><input type="radio" name="paym" value="transfer" bind:group={payMethod} /> Transferencia (subes tu comprobante)</label>
          </fieldset>
        {:else if service.deposit_cents && info.deposit_methods?.[0] === 'transfer'}
          <p class="meta" style="margin: 0 0 1rem">El anticipo se paga por transferencia: al reservar verás los datos y podrás subir tu comprobante.</p>
        {/if}
        <label class="field">Nombre <input bind:value={form.name} autocomplete="name" required maxlength="120" /></label>
        <label class="field">Teléfono <input type="tel" bind:value={form.phone} autocomplete="tel" inputmode="tel" required maxlength="30" placeholder="10 dígitos" /></label>
        <label class="field">Correo (opcional)
          <input type="email" bind:value={form.email} autocomplete="email" maxlength="200" />
          <span class="hint">Te enviamos la confirmación y el enlace para cancelar.</span>
        </label>
        <label class="field">Notas (opcional) <input bind:value={form.notes} maxlength="300" /></label>
        <label class="check"><input type="checkbox" bind:checked={form.consent_reminders} /> Quiero recibir un recordatorio por correo antes de mi cita</label>
        {#if info.whatsapp}<label class="check"><input type="checkbox" bind:checked={form.consent_whatsapp} /> Quiero recibir también el recordatorio por WhatsApp (respondes «BAJA» para dejar de recibirlo)</label>{/if}
        <label class="check"><input type="checkbox" bind:checked={form.consent_marketing} /> Quiero recibir promociones y una felicitación en mi cumpleaños</label>
        {#if (form.consent_reminders || form.consent_marketing) && !form.email.trim()}<p class="meta">Escribe tu correo para recibir los mensajes.</p>{/if}
        <label class="check" style="margin-top: 0.5rem"><input type="checkbox" bind:checked={form.accept_privacy} required /> <span>He leído y acepto el <a href="/aviso/{slug}" target="_blank" rel="noopener">aviso de privacidad</a></span></label>
        <details class="privacy">
          <summary>Aviso de privacidad</summary>
          <p>
            {info.business.name} usará tu nombre, teléfono y correo únicamente para gestionar tu cita: confirmarla, avisarte si cambia y,
            solo si lo aceptas arriba, enviarte un recordatorio (por correo o por WhatsApp), promociones o una felicitación de cumpleaños. Cada correo trae un enlace para darte de baja. No se comparten con terceros, salvo el procesador de pagos cuando se pide anticipo.
            Puedes cancelar tu cita y dejar de recibir recordatorios desde el enlace de tu cita, o pedir que borren tus datos al negocio.
          </p>
        </details>
        <div class="form-actions">
          <button type="button" class="btn ghost" onclick={() => (step = 3)}>Atrás</button>
          <button class="btn" disabled={!canSubmit}>{busy ? 'Reservando…' : service.deposit_cents ? (payMethod === 'transfer' || (!payMethod && info.deposit_methods?.[0] === 'transfer') ? `Reservar y pagar ${money(service.deposit_cents)} por transferencia` : `Reservar y pagar ${money(service.deposit_cents)}`) : 'Confirmar reserva'}</button>
        </div>
      </form>
    {/if}
    <p class="meta foot"><a class="flink" href="/aviso/{slug}">Aviso de privacidad</a> · <a class="flink" href="/arco/{slug}">Ejercer mis derechos</a><br />Reserva hasta {plural(info.max_days_ahead, 'día', 'días')} adelante · cancela hasta {plural(info.cancel_min_hours, 'hora', 'horas')} antes.</p>
  {/if}
</PublicLayout>

<style>
  .steps { display: grid; grid-template-columns: repeat(4, 1fr); gap: 6px; list-style: none; padding: 0; margin: 0 0 1.25rem; font-size: 0.8rem; color: var(--muted); }
  .steps li { border-top: 4px solid var(--border); min-width: 0; }
  .steps li.on { border-top-color: var(--accent); color: var(--text); }
  .steps li > span, .steps li > button { display: inline-flex; align-items: flex-start; gap: 5px; max-width: 100%; min-height: 44px; padding-top: 8px !important; font: inherit; color: inherit; background: transparent; border: 0; padding: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .steps li > button { cursor: pointer; }
  .steps li[aria-current='step'] { font-weight: 700; }
  .steps i { font-style: normal; font-variant-numeric: tabular-nums; }
  .steps i::after { content: '·'; margin-left: 5px; }
  .svc { background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius); overflow: hidden; }
  .pick { display: flex; align-items: center; gap: 12px; width: 100%; min-height: 72px; padding: 14px 20px; text-align: left; font: inherit; color: inherit; background: transparent; border: 0; border-bottom: 1px solid var(--border); cursor: pointer; }
  .pick:last-child { border-bottom: 0; }
  .pick:hover { background: var(--surface-2); }
  .pick .grow { flex: 1; min-width: 0; }
  .pick .title { display: block; font-weight: 700; font-size: 1.0625rem; }
  .pick .meta { display: block; }
  .pick b { font-size: 1.125rem; font-variant-numeric: tabular-nums lining-nums; white-space: nowrap; }
  .summary { display: grid; gap: 2px; margin-bottom: 1.1rem; padding: 14px 16px; background: var(--surface-2); border-radius: var(--radius-sm); font-size: 0.95rem; }
  .summary .dep { margin-top: 8px; padding-top: 8px; border-top: 1px solid var(--border); }
  .summary .dep small { display: block; color: var(--muted); font-size: 0.82rem; }
  .privacy { margin: 0.5rem 0 1rem; font-size: 0.85rem; color: var(--muted); }
  .privacy summary { cursor: pointer; }
  .who { margin: 0 0 1rem; padding: 0; border: 0; display: grid; gap: 8px; grid-template-columns: repeat(auto-fill, minmax(230px, 1fr)); }
  .who legend { margin-bottom: 8px; padding: 0; font-weight: 700; }
  .who label { position: relative; display: flex; align-items: center; gap: 12px; min-height: 60px; padding: 8px 14px 8px 10px; border: 1px solid var(--border); border-radius: 12px; cursor: pointer; transition: background-color var(--dur-ui) var(--ease), border-color var(--dur-ui) var(--ease); }
  .who label:hover { border-color: var(--control-border); }
  .who label.on { background: var(--mark); border-color: var(--accent); color: var(--mark-ink); }
  .who label:focus-within { outline: 2px solid var(--accent); outline-offset: 2px; }
  .who input { position: absolute; opacity: 0; }
  .who b { font-size: 0.9375rem; font-weight: 600; line-height: 1.3; }
  .any { display: grid; place-items: center; width: 2.4rem; height: 2.4rem; border-radius: 50%; background: var(--surface-2); color: var(--text); }
  .done { display: grid; gap: 0.5rem; justify-items: start; }
  .hora { margin: 0; font-size: 4rem; font-weight: 800; line-height: 1; letter-spacing: -0.04em; font-variant-numeric: tabular-nums; }
  .done h2 { margin-bottom: 0; }
  .foot { text-align: center; margin-top: 1.5rem; }
  .flink { display: inline-block; padding: 8px 2px; }
  .wait { margin-top: 0.75rem; padding-top: 0.75rem; border-top: 1px solid var(--border); }
  .row2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
  .ok { color: var(--accent); font-weight: 600; }
  .meta { color: var(--muted); font-size: 0.88rem; }
  .holdnote { margin: 0 0 1rem; padding: 0.7rem 0.9rem; border-radius: var(--radius-sm); background: var(--accent-soft); color: var(--text); font-size: 0.9rem; }
  .holdnote b { font-variant-numeric: tabular-nums; }
  .paymeth { margin: 0 0 1rem; padding: 0.8rem 1rem; border: 1px solid var(--border); border-radius: var(--radius-sm); display: grid; gap: 6px; }
  .paymeth legend { padding: 0 6px; font-size: 0.9rem; font-weight: 500; }
  .daymeta { margin: 1rem 0 0.6rem; font-weight: 500; }
  .times { display: grid; grid-template-columns: repeat(auto-fill, minmax(92px, 1fr)); gap: 8px; }
  .time { display: grid; gap: 1px; place-items: center; min-height: 52px; padding: 4px 6px; font: inherit; font-size: 1rem; font-weight: 600; font-variant-numeric: tabular-nums lining-nums; color: var(--text); background: var(--surface); border: 1px solid var(--control-border, var(--border)); border-radius: var(--radius-sm); cursor: pointer; transition: border-color 0.18s var(--ease), background-color 0.18s var(--ease), transform 0.12s var(--ease); }
  .time small { font-size: 0.68rem; font-weight: 500; color: var(--muted); }
  .time:hover:not(.busy) { border-color: var(--accent); background: var(--accent-soft); }
  .time:active:not(.busy) { transform: scale(0.96); }
  .time[aria-pressed='true'] { color: var(--mark-ink); background: var(--mark); border-color: var(--accent); }
  .time[aria-pressed='true'] small { color: inherit; opacity: 0.85; }
  .time.busy { color: var(--muted); background: var(--surface-2); border-color: transparent; cursor: not-allowed; }
  .time.busy { text-decoration: none; }
</style>
