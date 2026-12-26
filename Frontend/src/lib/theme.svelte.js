// Claro y oscuro, a elección de cada persona (se recuerda en este navegador). «ivory» y «lino» solo los usan las páginas públicas
// de negocios que los eligieron (forceTheme).
const KEY = 'barbella-tema';
export const THEMES = ['light', 'lino', 'ivory', 'dark'];

export const theme = $state({ name: 'light', forced: false });

const apply = (name) => (document.documentElement.dataset.theme = name);

export function initTheme() {
  try {
    if (localStorage.getItem(KEY) === 'dark') theme.name = 'dark';
  } catch {}
  apply(theme.name);
}

export function toggleTheme() {
  theme.name = theme.name === 'dark' ? 'light' : 'dark';
  apply(theme.name);
  try {
    localStorage.setItem(KEY, theme.name);
  } catch {}
}

// Páginas públicas de un negocio que fijó su tema: se muestra ese sin tocar la elección guardada de quien visita.
// Devuelve la función que lo deshace (al salir de la página vuelve el tema de la persona).
export function forceTheme(name) {
  if (!THEMES.includes(name)) return () => {};
  theme.forced = true;
  apply(name);
  return () => {
    theme.forced = false;
    apply(theme.name);
  };
}
