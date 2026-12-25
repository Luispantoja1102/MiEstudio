// node --test src/lib/photoCrop.test.js
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { cropSquare } from './photoCrop.js';

test('sin zoom se toma el lado corto completo, centrado', () => {
  assert.deepEqual(cropSquare({ w: 1000, h: 600, zoom: 1, cx: 500, cy: 300 }), { sx: 200, sy: 0, size: 600 });
  assert.deepEqual(cropSquare({ w: 600, h: 1000, zoom: 1, cx: 300, cy: 500 }), { sx: 0, sy: 200, size: 600 });
});

test('con zoom se toma una parte más chica alrededor del centro', () => {
  assert.deepEqual(cropSquare({ w: 800, h: 800, zoom: 2, cx: 400, cy: 400 }), { sx: 200, sy: 200, size: 400 });
});

test('al arrastrar, el recorte nunca se sale de la imagen', () => {
  assert.deepEqual(cropSquare({ w: 800, h: 800, zoom: 2, cx: 0, cy: 0 }), { sx: 0, sy: 0, size: 400 });
  assert.deepEqual(cropSquare({ w: 800, h: 800, zoom: 2, cx: 9999, cy: 9999 }), { sx: 400, sy: 400, size: 400 });
  assert.deepEqual(cropSquare({ w: 1000, h: 600, zoom: 1, cx: 0, cy: 300 }), { sx: 0, sy: 0, size: 600 });
});

test('un zoom menor que 1 se trata como 1', () => {
  assert.deepEqual(cropSquare({ w: 800, h: 800, zoom: 0.2, cx: 400, cy: 400 }), { sx: 0, sy: 0, size: 800 });
});
