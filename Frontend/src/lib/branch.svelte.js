import { api } from '$lib/api.js';
import { cacheGet, cacheSet, isNetworkError } from '$lib/offline.svelte.js';

// Sucursal activa para ventas, caja y reportes. Se recuerda en este navegador.
const KEY = 'miestudio-branch';
export const branches = $state({ list: [], id: null });

export async function loadBranches() {
  let all;
  try {
    all = await api('/api/branches');
    cacheSet('branches', all);
  } catch (e) {
    all = cacheGet('branches');
    if (!isNetworkError(e) || !all) throw e;
  }
  branches.list = all.filter((b) => b.active);
  let saved = null;
  try {
    saved = Number(localStorage.getItem(KEY));
  } catch {}
  branches.id = branches.list.find((b) => b.id === saved)?.id ?? branches.list[0]?.id ?? null;
}

export function pickBranch(id) {
  branches.id = Number(id);
  try {
    localStorage.setItem(KEY, String(id));
  } catch {}
}
