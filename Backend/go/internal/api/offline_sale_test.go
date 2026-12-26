package api

import (
	"testing"
	"time"
)

// el reloj fijo que usan las pruebas (agenda_test.go)
var testNow = time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)

// Una venta hecha sin internet se manda después con la hora en que se cobró.
func TestSaleKeepsTheTimeItWasSoldOffline(t *testing.T) {
	p := newPOS(t)
	p.openCash(t, p.cashier, 10000)
	earlier := testNow.Add(-2 * time.Hour)

	s := p.mustSale(t, p.cashier, map[string]any{"lines": []any{svcLine(p.svc, p.marco)}, "payments": []any{cash(15000)}, "sold_at": earlier.Format(time.RFC3339)})
	if !s.CreatedAt.Equal(earlier) {
		t.Fatalf("la venta debe quedar a la hora en que se cobró: %v, quería %v", s.CreatedAt, earlier)
	}
}

// Una hora inventada (futura o de hace semanas) no mueve la venta: queda a la hora del servidor.
func TestSaleIgnoresAnImplausibleTime(t *testing.T) {
	p := newPOS(t)
	p.openCash(t, p.cashier, 10000)
	for _, off := range []time.Duration{3 * time.Hour, -10 * 24 * time.Hour} {
		at := testNow.Add(off).Format(time.RFC3339)
		s := p.mustSale(t, p.cashier, map[string]any{"lines": []any{svcLine(p.svc, p.marco)}, "payments": []any{cash(15000)}, "sold_at": at})
		if d := testNow.Sub(s.CreatedAt); d < 0 || d > time.Minute {
			t.Fatalf("hora %v no debe respetarse: la venta quedó en %v", off, s.CreatedAt)
		}
	}
}
