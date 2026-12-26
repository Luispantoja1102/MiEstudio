package api

import (
	"net/http"
	"testing"
)

func (p *posFx) setUSD(t *testing.T, token string, enabled bool, rate int) resp {
	t.Helper()
	return p.a.do(t, "PUT", "/api/usd", token, map[string]any{"enabled": enabled, "rate_cents": rate})
}

// openCashUSD abre la caja con un tipo de cambio (0 = no lo manda).
func (p *posFx) openCashUSD(t *testing.T, opening, rate int) resp {
	t.Helper()
	body := map[string]any{"branch_id": p.branch, "opening_cents": opening}
	if rate != 0 {
		body["usd_rate_cents"] = rate
	}
	return p.a.do(t, "POST", "/api/cash/open", p.admin, body)
}

func usdCash(amount, received, usd int) map[string]any {
	return map[string]any{"method": "cash", "amount_cents": amount, "received_cents": received, "usd_cents": usd}
}

func TestUSDSettings(t *testing.T) {
	p := newPOS(t)
	r := p.a.do(t, "GET", "/api/usd", p.cashier, nil)
	if r.Status != http.StatusOK || r.Body["enabled"] != false || r.Body["rate_cents"] != float64(0) {
		t.Fatalf("de fábrica: %d %v", r.Status, r.Body)
	}
	if r := p.setUSD(t, p.cashier, true, 1850); r.Status != http.StatusForbidden {
		t.Fatalf("el cajero no cambia ajustes: %d", r.Status)
	}
	for name, rate := range map[string]int{"sin tipo de cambio": 0, "demasiado alto": 50001, "negativo": -5} {
		if r := p.setUSD(t, p.admin, true, rate); r.Status != http.StatusBadRequest {
			t.Fatalf("%s: %d", name, r.Status)
		}
	}
	if r := p.setUSD(t, p.admin, true, 1850); r.Status != http.StatusNoContent {
		t.Fatalf("guardar: %d %v", r.Status, r.Body)
	}
	if r := p.a.do(t, "GET", "/api/usd", p.cashier, nil); r.Body["enabled"] != true || r.Body["rate_cents"] != float64(1850) {
		t.Fatalf("lo guardado: %v", r.Body)
	}
	// apagado conserva el tipo de cambio de referencia
	p.must(t, p.setUSD(t, p.admin, false, 1850))
	if r := p.a.do(t, "GET", "/api/usd", p.admin, nil); r.Body["enabled"] != false || r.Body["rate_cents"] != float64(1850) {
		t.Fatalf("apagado: %v", r.Body)
	}
}

func TestOpeningCashStoresTheDollarRate(t *testing.T) {
	p := newPOS(t)
	// con los dólares apagados no se guarda tipo de cambio
	p.must(t, p.openCashUSD(t, 0, 1900))
	if s := p.cashSummary(t); s.UsdRateCents != nil {
		t.Fatalf("sin dólares no hay tipo de cambio: %v", *s.UsdRateCents)
	}
	p.must(t, p.a.do(t, "POST", "/api/cash/close", p.admin, map[string]any{"branch_id": p.branch, "counted_cents": 0}))

	p.must(t, p.setUSD(t, p.admin, true, 1850))
	p.must(t, p.openCashUSD(t, 0, 1900)) // el del día manda
	if s := p.cashSummary(t); s.UsdRateCents == nil || *s.UsdRateCents != 1900 {
		t.Fatalf("tipo de cambio del día: %v", s.UsdRateCents)
	}
	p.must(t, p.a.do(t, "POST", "/api/cash/close", p.admin, map[string]any{"branch_id": p.branch, "counted_cents": 0}))
	p.must(t, p.openCashUSD(t, 0, 0)) // sin mandarlo usa el de referencia
	if s := p.cashSummary(t); s.UsdRateCents == nil || *s.UsdRateCents != 1850 {
		t.Fatalf("usa el de referencia: %v", s.UsdRateCents)
	}
	p.must(t, p.a.do(t, "POST", "/api/cash/close", p.admin, map[string]any{"branch_id": p.branch, "counted_cents": 0}))
	if r := p.openCashUSD(t, 0, 9); r.Status != http.StatusBadRequest {
		t.Fatalf("tipo de cambio absurdo: %d", r.Status)
	}
	if r := p.openCashUSD(t, 0, 50001); r.Status != http.StatusBadRequest {
		t.Fatalf("tipo de cambio muy alto: %d", r.Status)
	}
}

func TestSaleWithDollars(t *testing.T) {
	p := newPOS(t)
	p.must(t, p.setUSD(t, p.admin, true, 1850))
	p.must(t, p.openCashUSD(t, 10000, 1850))
	sale := func(pay ...map[string]any) resp {
		ps := []any{}
		for _, x := range pay {
			ps = append(ps, x)
		}
		return p.sale(t, p.cashier, map[string]any{"lines": []any{svcLine(p.svc, p.marco)}, "payments": ps})
	}

	// $150: paga con US$10 (= $185.00) y se le dan $35 de cambio en pesos
	r := sale(usdCash(15000, 18500, 1000))
	if r.Status != http.StatusCreated {
		t.Fatalf("venta en dólares: %d %v", r.Status, r.Body)
	}
	pay := r.Body["payments"].([]any)[0].(map[string]any)
	if pay["usd_cents"] != float64(1000) || pay["usd_rate_cents"] != float64(1850) || pay["change_cents"] != float64(3500) {
		t.Fatalf("pago guardado: %v", pay)
	}
	s := p.cashSummary(t)
	// vendió $150 en efectivo, pero en el cajón entraron US$10 y salieron $35 de cambio
	if s.CashInCents != 15000 || s.UsdInCents != 1000 || s.UsdPesosCents != 18500 || s.ExpectedCents != 6500 || s.ExpectedUsdCents != 1000 {
		t.Fatalf("caja tras la venta: %v", s)
	}

	// mixto: US$5 ($92.50) más $60 en pesos para $150, con $2.50 de cambio
	if r := sale(usdCash(15000, 15250, 500)); r.Status != http.StatusCreated {
		t.Fatalf("dólares y pesos: %d %v", r.Status, r.Body)
	}
	s = p.cashSummary(t)
	if s.ExpectedCents != 6500+15000-9250 || s.ExpectedUsdCents != 1500 {
		t.Fatalf("segunda venta: %v", s)
	}

	for name, pays := range map[string][]map[string]any{
		"dólares en una tarjeta":     {{"method": "card", "amount_cents": 15000, "usd_cents": 1000}},
		"sin lo recibido":            {{"method": "cash", "amount_cents": 15000, "usd_cents": 1000}},
		"dólares valen más que todo": {usdCash(15000, 15000, 1000)},
		"dólares negativos":          {usdCash(15000, 15000, -1)},
		"dólares sin límite":         {usdCash(15000, 99999999, 100000000)},
	} {
		if r := sale(pays...); r.Status != http.StatusBadRequest {
			t.Fatalf("%s: %d %v", name, r.Status, r.Body)
		}
	}
	// apagados, no se aceptan aunque la caja tenga tipo de cambio
	p.must(t, p.setUSD(t, p.admin, false, 1850))
	if r := sale(usdCash(15000, 18500, 1000)); r.Status != http.StatusBadRequest {
		t.Fatalf("dólares apagados: %d", r.Status)
	}
}

func TestDollarsNeedARateOnTheCash(t *testing.T) {
	p := newPOS(t)
	p.openCash(t, p.admin, 0) // se abrió sin dólares
	p.must(t, p.setUSD(t, p.admin, true, 1850))
	r := p.sale(t, p.cashier, map[string]any{"lines": []any{svcLine(p.svc, p.marco)}, "payments": []any{usdCash(15000, 18500, 1000)}})
	if r.Status != http.StatusBadRequest {
		t.Fatalf("caja sin tipo de cambio: %d %v", r.Status, r.Body)
	}
}

func TestClosingCashCountsDollarsApart(t *testing.T) {
	p := newPOS(t)
	p.must(t, p.setUSD(t, p.admin, true, 1850))
	p.must(t, p.openCashUSD(t, 10000, 1850))
	p.mustSale(t, p.cashier, map[string]any{"lines": []any{svcLine(p.svc, p.marco)}, "payments": []any{usdCash(15000, 18500, 1000)}})
	closeIt := func(body map[string]any) resp {
		body["branch_id"] = p.branch
		return p.a.do(t, "POST", "/api/cash/close", p.admin, body)
	}
	if r := closeIt(map[string]any{"counted_cents": 6500}); r.Status != http.StatusBadRequest {
		t.Fatalf("hay dólares: hay que contarlos: %d %v", r.Status, r.Body)
	}
	r := closeIt(map[string]any{"counted_cents": 6000, "counted_usd_cents": 900})
	if r.Status != http.StatusOK {
		t.Fatalf("cerrar: %d %v", r.Status, r.Body)
	}
	if r.Body["expected_cents"] != float64(6500) || r.Body["diff_cents"] != float64(-500) ||
		r.Body["expected_usd_cents"] != float64(1000) || r.Body["counted_usd_cents"] != float64(900) || r.Body["diff_usd_cents"] != float64(-100) {
		t.Fatalf("corte: %v", r.Body)
	}
	// una caja sin dólares sigue cerrándose como siempre
	p.must(t, p.openCashUSD(t, 0, 1850))
	if r := closeIt(map[string]any{"counted_cents": 0}); r.Status != http.StatusOK || r.Body["diff_usd_cents"] != nil {
		t.Fatalf("sin dólares: %d %v", r.Status, r.Body)
	}
}

func TestVoidingADollarSaleRestoresTheCash(t *testing.T) {
	p := newPOS(t)
	p.must(t, p.setUSD(t, p.admin, true, 1850))
	p.must(t, p.openCashUSD(t, 10000, 1850))
	s := p.mustSale(t, p.cashier, map[string]any{"lines": []any{svcLine(p.svc, p.marco)}, "payments": []any{usdCash(15000, 18500, 1000)}})
	if r := p.a.do(t, "POST", path("/api/sales/", s.ID, "/void"), p.admin, map[string]any{"reason": "Cliente se arrepintió"}); r.Status != http.StatusOK {
		t.Fatalf("cancelar: %d %v", r.Status, r.Body)
	}
	if c := p.cashSummary(t); c.ExpectedCents != 10000 || c.ExpectedUsdCents != 0 {
		t.Fatalf("la caja vuelve a como estaba: %v", c)
	}
}
