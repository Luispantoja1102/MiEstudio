<script>
  import { onDestroy, onMount } from 'svelte';
  import Ajuste from '$lib/Ajuste.svelte';
  import InlineNotice from '$lib/ui/InlineNotice.svelte';
  import { api } from '$lib/api.js';
  import { branches, loadBranches } from '$lib/branch.svelte.js';
  import { session } from '$lib/session.svelte.js';
  import { MODE_LABEL, connectPrinter, printTestPage, printer, printerSupport, savePrinterSettings } from '$lib/pos/printer.svelte.js';
  import { printRoute, savePrintRoute, stationState } from '$lib/pos/printing.svelte.js';

  // Cada dispositivo (caja, celular, tableta) decide aquí cómo imprime; se guarda en este navegador.
  const support = printerSupport();
  let msg = $state('');
  let failed = $state(false);
  let station = $state({ online: false, name: '' });
  let timer;

  const say = (text, bad = false) => ((msg = text), (failed = bad));

  const ROUTES = [
    ['local', 'En este dispositivo', 'Con la impresora térmica conectada a él, o con el navegador.'],
    ['remote', 'En la computadora de la caja', 'Para el celular o la tableta: el ticket se manda a la computadora que tiene la impresora.'],
    ['station', 'Esta computadora imprime los tickets de los demás', 'Déjala con Barbella abierto y la impresora lista: recibe y saca los tickets de los otros dispositivos.']
  ];
  const MODES = ['browser', 'usb', 'serial', 'bluetooth'];
  const HINT = { usb: 'Chrome o Edge en computadora, o Chrome en Android con cable OTG.', serial: 'Chrome o Edge en computadora (impresoras que aparecen como puerto COM).', bluetooth: 'Chrome en Android o computadora (impresoras Bluetooth LE).' };

  async function checkStation() {
    if (!branches.id || printRoute.mode !== 'remote') return;
    station = await api(`/api/print/station?branch_id=${branches.id}`).catch(() => ({ online: false, name: '' }));
  }
  onMount(async () => {
    await loadBranches().catch(() => {});
    checkStation();
    timer = setInterval(checkStation, 5000);
  });
  onDestroy(() => clearInterval(timer));

  function chooseRoute(mode) {
    savePrintRoute({ mode });
    msg = '';
    checkStation();
  }
  function chooseMode(mode) {
    savePrinterSettings({ mode, deviceName: mode === printer.mode ? printer.deviceName : '' });
    msg = '';
  }
  async function choosePrinter() {
    try {
      await connectPrinter({ prompt: true });
      say(`Impresora lista: ${printer.deviceName}`);
    } catch (e) {
      say(e.message, true);
    }
  }
  async function testPrint() {
    try {
      await printTestPage({ shop: session.me.business.name, prompt: !printer.connected && !printer.deviceName });
      say('Se mandó la página de prueba.');
    } catch (e) {
      say(e.message, true);
    }
  }
  const stationLine = $derived(
    stationState.error ? stationState.error : stationState.waiting ? 'Esperando tickets…' : stationState.running ? 'Conectando…' : 'Detenida: inicia sesión para recibir tickets.'
  );
  const seg = [['paper', 'Papel', [['80', '80 mm'], ['58', '58 mm']]], ['style', 'Ticket', [['image', 'Con diseño'], ['text', 'Solo texto']]]];
</script>

<Ajuste id="impresora" title="Dónde se imprime" value={printRoute.mode === 'remote' ? `En la computadora de la caja${station.online ? '' : ', sin conexión'}` : printRoute.mode === 'station' ? 'Aquí, junto con los tickets de los demás' : 'En este dispositivo'}>
  <p class="ayuda">Se guarda en este navegador: cada dispositivo decide el suyo.</p>
  {#each ROUTES as [id, label, desc] (id)}
    <label class="opcion"><input type="radio" name="ruta" checked={printRoute.mode === id} onchange={() => chooseRoute(id)} /><span><b>{label}</b><small>{desc}</small></span></label>
  {/each}
  {#if printRoute.mode === 'remote' && !station.online}
    <p class="ayuda">La computadora de la caja no está conectada. Ábrela en esta misma pantalla y elige «Esta computadora imprime los tickets de los demás».</p>
  {:else if printRoute.mode === 'remote'}<p class="ayuda">Conectada: {station.name || 'computadora de la caja'}.</p>
  {:else if printRoute.mode === 'station'}<p class="ayuda">{stationLine}{stationState.printed ? ` Tickets impresos: ${stationState.printed}.` : ''}</p>{/if}
</Ajuste>

{#if printRoute.mode !== 'remote'}
  <Ajuste title="Impresora" value={printer.mode === 'browser' ? 'Con el diálogo del navegador' : `${MODE_LABEL[printer.mode]}${printer.deviceName ? `, ${printer.deviceName}` : ', sin elegir'}`}>
    {#each MODES as m (m)}
      <label class="opcion"><input type="radio" name="modo" checked={printer.mode === m} disabled={m !== 'browser' && !support[m]} onchange={() => chooseMode(m)} />
        <span><b>{MODE_LABEL[m]}</b><small>{m === 'browser' ? 'Abre el ticket y lo imprimes como cualquier página.' : support[m] ? HINT[m] : 'Este navegador no lo permite.'}</small></span></label>
    {/each}
    {#if printer.mode !== 'browser'}
      <div class="form-grid sep">
        {#each seg as [k, label, ops] (k)}
          <label class="field">{label} <select value={printer[k]} onchange={(e) => savePrinterSettings({ [k]: e.currentTarget.value })}>{#each ops as [v, l] (v)}<option value={v}>{l}</option>{/each}</select></label>
        {/each}
        {#if printer.mode === 'serial'}
          <label class="field">Velocidad del puerto <select value={printer.baudRate} onchange={(e) => savePrinterSettings({ baudRate: Number(e.currentTarget.value) })}>{#each [9600, 19200, 38400, 57600, 115200] as b}<option value={b}>{b}</option>{/each}</select></label>
        {/if}
      </div>
      <label class="interruptor"><span><b>Abrir el cajón al cobrar en efectivo</b></span><input type="checkbox" role="switch" checked={printer.drawer} onchange={(e) => savePrinterSettings({ drawer: e.currentTarget.checked })} /></label>
      <div class="form-actions">
        <button class="btn" disabled={printer.busy} onclick={choosePrinter}>{printer.deviceName ? 'Cambiar impresora' : 'Elegir impresora'}</button>
        <button class="btn ghost" disabled={printer.busy} onclick={testPrint}>{printer.busy ? 'Imprimiendo…' : 'Imprimir prueba'}</button>
      </div>
      {#if msg}<div class="sep"><InlineNotice tone={failed ? 'danger' : 'success'} message={msg} /></div>{/if}
    {/if}
  </Ajuste>
{/if}

<style>
  .sep { margin-top: 16px; }
</style>
