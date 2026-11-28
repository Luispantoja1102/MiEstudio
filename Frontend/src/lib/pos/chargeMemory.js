// Recuerda el cobro enviado a la terminal para cada venta (clave: venta, sucursal y monto), para que reintentar
// no le cobre dos veces al cliente.
export function createChargeMemory() {
  const sent = new Map();
  return {
    remember: (key, id) => sent.set(key, id),
    // Devuelve el id si ese cobro sigue sirviendo (aprobado o pendiente). Si no se puede consultar su estado,
    // el error sube: sin saber qué pasó no se manda otro cobro.
    async reusable(key, getCharge) {
      const id = sent.get(key);
      if (!id) return null;
      const c = await getCharge(id);
      if ((c.status === 'approved' || c.status === 'open') && !c.refunded) return id;
      sent.delete(key);
      return null;
    }
  };
}
