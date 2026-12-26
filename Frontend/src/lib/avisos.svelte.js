// Avisos breves («Guardado», «Cita agendada») y confirmaciones, disponibles desde cualquier pantalla.
// Uso: avisar('Cambios guardados') · avisar('No se pudo guardar', 'danger') · if (await confirmar({ title, text, action })) …
export const avisos = $state({ list: [] });
let n = 0;

// tone: 'success' | 'danger' | 'info'. action (opcional): { label, run } agrega un botón, por ejemplo «Ver».
export function avisar(text, tone = 'success', action = null) {
  const id = ++n;
  avisos.list = [...avisos.list.slice(-2), { id, text, tone, action }];
  setTimeout(() => cerrarAviso(id), tone === 'danger' || action ? 7000 : 3500);
}
export const cerrarAviso = (id) => (avisos.list = avisos.list.filter((a) => a.id !== id));

export const dialogo = $state({ open: false, title: '', text: '', action: 'Continuar', cancel: 'Cancelar', danger: false, input: null, value: '' });
let resolver = null;

// Sustituye a confirm() del navegador. Devuelve true o false; con input: 'Etiqueta' devuelve el texto escrito o null (sustituye a prompt()).
export function confirmar(o) {
  resolver?.(o.input ? null : false);
  Object.assign(dialogo, { title: '', text: '', action: 'Continuar', cancel: 'Cancelar', danger: false, input: null, value: '' }, typeof o === 'string' ? { title: o } : o, { open: true });
  return new Promise((r) => (resolver = r));
}
export function responder(ok) {
  const r = resolver, v = dialogo.input ? (ok ? dialogo.value.trim() : null) : ok;
  resolver = null;
  dialogo.open = false;
  r?.(v);
}
