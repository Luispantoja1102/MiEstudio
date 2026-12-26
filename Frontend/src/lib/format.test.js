// node --test src/lib/format.test.js
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { usd, usdToPesos } from './format.js';

test('dólares a pesos igual que el servidor (redondea al centavo)', () => {
  assert.equal(usdToPesos(1000, 1850), 18500); // US$10 a $18.50
  assert.equal(usdToPesos(500, 1850), 9250);
  assert.equal(usdToPesos(1, 1850), 19); // 18.5 centavos -> 19
  assert.equal(usdToPesos(0, 1850), 0);
});

test('los dólares se muestran con US$', () => {
  assert.equal(usd(1050), 'US$10.50');
});
