// node --test src/lib/pos/chargeMemory.test.js
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createChargeMemory } from './chargeMemory.js';

const statusIs = (s) => async () => s;

test('sin cobro previo no hay nada que reutilizar', async () => {
  const memory = createChargeMemory();
  assert.equal(await memory.reusable('venta1|1|15000', statusIs({ status: 'approved' })), null);
});

test('reutiliza el cobro aprobado o pendiente de la misma venta', async () => {
  for (const status of ['approved', 'open']) {
    const memory = createChargeMemory();
    memory.remember('venta1|1|15000', 'ORD1');
    assert.equal(await memory.reusable('venta1|1|15000', statusIs({ status })), 'ORD1', status);
  }
});

test('no lo reutiliza en otra venta, sucursal o monto', async () => {
  const memory = createChargeMemory();
  memory.remember('venta1|1|15000', 'ORD1');
  for (const key of ['venta2|1|15000', 'venta1|2|15000', 'venta1|1|20000']) {
    assert.equal(await memory.reusable(key, statusIs({ status: 'approved' })), null, key);
  }
  // y sigue disponible si vuelve al monto original
  assert.equal(await memory.reusable('venta1|1|15000', statusIs({ status: 'approved' })), 'ORD1');
});

test('un cobro cancelado, con error o reembolsado no se reutiliza', async () => {
  for (const result of [{ status: 'canceled' }, { status: 'error' }, { status: 'approved', refunded: true }]) {
    const memory = createChargeMemory();
    memory.remember('k', 'ORD1');
    assert.equal(await memory.reusable('k', statusIs(result)), null, JSON.stringify(result));
  }
});

test('si no se puede consultar el estado, falla en lugar de permitir otro cobro', async () => {
  const memory = createChargeMemory();
  memory.remember('k', 'ORD1');
  const offline = async () => {
    throw new Error('sin conexión');
  };
  await assert.rejects(memory.reusable('k', offline), /sin conexión/);
  assert.equal(await memory.reusable('k', statusIs({ status: 'approved' })), 'ORD1');
});

test('recuerda cobros de varias ventas (tickets en espera)', async () => {
  const memory = createChargeMemory();
  memory.remember('a', 'ORD1');
  memory.remember('b', 'ORD2');
  assert.equal(await memory.reusable('a', statusIs({ status: 'approved' })), 'ORD1');
});
