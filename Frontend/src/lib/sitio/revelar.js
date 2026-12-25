// Acción de Svelte: el elemento entra con un leve ascenso la primera vez que aparece en pantalla.
// Usa IntersectionObserver (nunca un listener de scroll) y respeta «reducir movimiento»: en ese caso se muestra desde el inicio.
export function revelar(node, { retraso = 0 } = {}) {
  if (typeof window === "undefined") return;
  const quieto = matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (quieto || !("IntersectionObserver" in window)) {
    node.classList.add("visto");
    return;
  }
  node.classList.add("por-ver");
  node.style.setProperty("--retraso", `${retraso}ms`);
  const io = new IntersectionObserver(
    ([e]) => {
      if (!e.isIntersecting) return;
      node.classList.add("visto");
      io.disconnect();
    },
    { rootMargin: "0px 0px -12% 0px" },
  );
  io.observe(node);
  return { destroy: () => io.disconnect() };
}
