-- Formas de pago que el negocio apagó para que no se ofrezcan al cobrar (cash, card, transfer, split).
-- Se guarda lo apagado: una forma de pago nueva en el futuro nace encendida.
ALTER TABLE businesses ADD COLUMN disabled_pay_methods TEXT[] NOT NULL DEFAULT '{}';
