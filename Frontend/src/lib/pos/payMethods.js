// Formas de pago que el negocio puede apagar en Ajustes. Se guarda lo apagado: una forma de pago nueva nace encendida.
// Las mismas reglas las valida el servidor (pay_methods.go).
export const PAY_METHODS = [
  { id: 'cash', label: 'Efectivo', hint: 'Dinero en la mano; calcula el cambio.' },
  { id: 'card', label: 'Tarjeta', hint: 'Terminal de Mercado Pago o tu propia terminal.' },
  { id: 'transfer', label: 'Transferencia', hint: 'SPEI, con folio opcional.' },
  { id: 'split', label: 'Mixto', hint: 'Parte en efectivo y parte con tarjeta. Necesita Efectivo y Tarjeta encendidos.' }
];

/** ¿Se ofrece esta forma de pago? Mixto solo existe si Efectivo y Tarjeta están encendidos. */
export function payMethodOn(id, disabled) {
  const off = new Set(disabled ?? []);
  if (off.has(id)) return false;
  if (id === 'split') return !off.has('cash') && !off.has('card');
  return true;
}

/** Solo las encendidas; si por error no queda ninguna, devuelve la lista completa. */
export function visibleMethods(methods, disabled) {
  const shown = methods.filter((m) => payMethodOn(m.id, disabled));
  return shown.length ? shown : methods;
}

/** La que se elige al abrir el cobro: Efectivo si está encendido, y si no, la primera encendida. */
export function defaultMethod(methods, disabled) {
  const shown = visibleMethods(methods, disabled);
  return (shown.find((m) => m.id === 'cash') ?? shown[0])?.id ?? 'cash';
}
