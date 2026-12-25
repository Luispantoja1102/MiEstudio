// Recorte cuadrado de una foto: qué parte de la imagen original se guarda.
// w y h: tamaño de la imagen; zoom: 1 = el lado corto completo; cx y cy: el punto de la imagen que queda al centro del marco.
// Devuelve el cuadrado de origen {sx, sy, size}, siempre dentro de la imagen.
export function cropSquare({ w, h, zoom, cx, cy }) {
  const size = Math.min(w, h) / Math.max(1, zoom);
  const clamp = (v, max) => Math.min(Math.max(v, 0), max);
  return { sx: clamp(cx - size / 2, w - size), sy: clamp(cy - size / 2, h - size), size };
}
