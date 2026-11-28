-- Terminal compartida: una sola terminal de Mercado Pago atiende a todas las sucursales del negocio.
ALTER TABLE businesses ADD COLUMN mp_shared_terminal BOOLEAN NOT NULL DEFAULT false;
