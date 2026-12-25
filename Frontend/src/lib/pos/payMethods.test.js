// node --test src/lib/pos/payMethods.test.js
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { PAY_METHODS, payMethodOn, visibleMethods, defaultMethod } from './payMethods.js';

const ids = (list) => list.map((m) => m.id);

test('de fábrica se ofrece todo', () => {
  assert.deepEqual(ids(visibleMethods(PAY_METHODS, [])), ['cash', 'card', 'transfer', 'split']);
  assert.equal(defaultMethod(PAY_METHODS, []), 'cash');
});

test('lo apagado no se ofrece', () => {
  assert.deepEqual(ids(visibleMethods(PAY_METHODS, ['transfer'])), ['cash', 'card', 'split']);
  assert.equal(payMethodOn('transfer', ['transfer']), false);
});

test('el mixto necesita efectivo y tarjeta encendidos', () => {
  assert.equal(payMethodOn('split', []), true);
  assert.equal(payMethodOn('split', ['cash']), false);
  assert.equal(payMethodOn('split', ['card']), false);
  assert.deepEqual(ids(visibleMethods(PAY_METHODS, ['cash'])), ['card', 'transfer']);
});

test('la que se elige al abrir es efectivo si está encendido; si no, la primera encendida', () => {
  assert.equal(defaultMethod(PAY_METHODS, ['cash']), 'card');
  assert.equal(defaultMethod(PAY_METHODS, ['cash', 'card']), 'transfer');
});

test('con una lista rara nunca se queda sin formas de pago', () => {
  assert.deepEqual(ids(visibleMethods(PAY_METHODS, ['cash', 'card', 'transfer', 'split'])), ['cash', 'card', 'transfer', 'split']);
  assert.equal(defaultMethod(PAY_METHODS, ['cash', 'card', 'transfer', 'split']), 'cash');
  assert.deepEqual(ids(visibleMethods(PAY_METHODS, undefined)), ['cash', 'card', 'transfer', 'split']);
});
