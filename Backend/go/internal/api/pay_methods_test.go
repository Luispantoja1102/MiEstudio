package api

import (
	"net/http"
	"strings"
	"testing"
)

func (p *posFx) payMethods(t *testing.T, token string) []any {
	t.Helper()
	r := p.a.do(t, "GET", "/api/pay-methods", token, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("leer formas de pago: %d %v", r.Status, r.Body)
	}
	return r.Body["disabled"].([]any)
}

func (p *posFx) setPayMethods(t *testing.T, token string, off ...string) resp {
	t.Helper()
	return p.a.do(t, "PUT", "/api/pay-methods", token, map[string]any{"disabled": off})
}

func TestPayMethodsSettingAndPermissions(t *testing.T) {
	p := newPOS(t)
	if got := p.payMethods(t, p.cashier); len(got) != 0 {
		t.Fatalf("de fábrica todo está encendido: %v", got)
	}
	if r := p.setPayMethods(t, p.cashier, "cash"); r.Status != http.StatusForbidden {
		t.Fatalf("el cajero no cambia ajustes: %d", r.Status)
	}
	if r := p.setPayMethods(t, p.admin, "bitcoin"); r.Status != http.StatusBadRequest {
		t.Fatalf("forma de pago inexistente: %d", r.Status)
	}
	if r := p.setPayMethods(t, p.admin, "cash", "card", "transfer"); r.Status != http.StatusBadRequest {
		t.Fatalf("siempre debe quedar una forma de pago: %d %v", r.Status, r.Body)
	}
	if r := p.setPayMethods(t, p.admin, "cash", "split", "cash"); r.Status != http.StatusNoContent {
		t.Fatalf("guardar: %d %v", r.Status, r.Body)
	}
	got := p.payMethods(t, p.recep)
	if len(got) != 2 || got[0] != "cash" || got[1] != "split" {
		t.Fatalf("sin repetidos y en orden: %v", got)
	}
	if r := p.setPayMethods(t, p.admin); r.Status != http.StatusNoContent || len(p.payMethods(t, p.admin)) != 0 {
		t.Fatalf("volver a encender todo: %d", r.Status)
	}
}

func TestSaleRejectsAMethodThatIsOff(t *testing.T) {
	p := newPOS(t)
	p.openCash(t, p.admin, 0)
	line := func(pay ...map[string]any) map[string]any {
		ps := []any{}
		for _, x := range pay {
			ps = append(ps, x)
		}
		return map[string]any{"lines": []any{svcLine(p.svc, p.marco)}, "payments": ps}
	}
	card := func(n int) map[string]any { return map[string]any{"method": "card", "amount_cents": n} }
	transfer := func(n int) map[string]any { return map[string]any{"method": "transfer", "amount_cents": n} }
	reject := func(label, want string, pay ...map[string]any) {
		t.Helper()
		r := p.sale(t, p.cashier, line(pay...))
		if r.Status != http.StatusBadRequest || !strings.Contains(r.Body["error"].(string), want) {
			t.Fatalf("%s: %d %v", label, r.Status, r.Body)
		}
	}

	p.must(t, p.setPayMethods(t, p.admin, "cash"))
	reject("efectivo apagado", "efectivo", cash(15000))
	p.mustSale(t, p.cashier, line(card(15000))) // las demás siguen

	p.must(t, p.setPayMethods(t, p.admin, "card"))
	reject("tarjeta apagada", "tarjeta", card(15000))
	// la terminal también es tarjeta (se rechaza antes de buscar el cobro)
	reject("terminal con la tarjeta apagada", "tarjeta", map[string]any{"method": "mp_point", "amount_cents": 15000, "mp_charge_id": "X"})
	p.mustSale(t, p.cashier, line(cash(15000)))

	p.must(t, p.setPayMethods(t, p.admin, "transfer"))
	reject("transferencia apagada", "transferencia", transfer(15000))

	p.must(t, p.setPayMethods(t, p.admin, "split"))
	reject("mixto apagado", "mixto", cash(5000), card(10000))
	p.mustSale(t, p.cashier, line(cash(15000))) // cada una por separado sí
	p.mustSale(t, p.cashier, line(card(15000)))

	// con efectivo y tarjeta encendidos y mixto también, el cobro mixto pasa
	p.must(t, p.setPayMethods(t, p.admin))
	p.mustSale(t, p.cashier, line(cash(5000), card(10000)))
}
