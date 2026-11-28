package api

import (
	"net/http"
	"testing"
)

// Una cancelación que se va a rechazar no debe devolver dinero en la terminal.

func TestVoidRejectedForUsedPackageDoesNotRefund(t *testing.T) {
	m := newMP(t, true)
	pkg := id(m.a.do(t, "POST", "/api/packages", m.admin, map[string]any{"name": "5 cortes", "service_id": m.svc, "sessions": 5, "price_cents": 60000, "valid_days": 90}))
	cid := m.approved(t, 60000)
	bought := m.mustSale(t, m.cashier, map[string]any{
		"client_id": m.cl, "lines": []any{pkgLine(pkg)},
		"payments": []any{map[string]any{"method": "mp_point", "amount_cents": 60000, "mp_charge_id": cid}},
	})
	var cp int64
	if err := m.a.DB.QueryRow(t.Context(), `SELECT id FROM client_packages WHERE sale_id = $1`, bought.ID).Scan(&cp); err != nil {
		t.Fatal(err)
	}
	m.mustSale(t, m.admin, map[string]any{"client_id": m.cl, "lines": []any{svcLine(m.svc, m.marco)}, "payments": []any{pkgPay(15000, cp)}})

	r := m.a.do(t, "POST", path("/api/sales/", bought.ID, "/void"), m.admin, map[string]any{"reason": "error de captura"})
	if r.Status != http.StatusConflict {
		t.Fatalf("cancelar con sesiones usadas: %d %v", r.Status, r.Body)
	}
	if n := m.mp.orders[cid].refunded; n != 0 {
		t.Fatalf("no debía devolver dinero, reembolsos: %d", n)
	}
}

func TestVoidRejectedForClosedCashDoesNotRefund(t *testing.T) {
	m := newMP(t, true)
	cid := m.approved(t, 10000)
	s := m.mustSale(t, m.cashier, map[string]any{
		"lines":    []any{svcLine(m.svc, m.marco)},
		"payments": []any{cash(5000), map[string]any{"method": "mp_point", "amount_cents": 10000, "mp_charge_id": cid}},
	})
	m.must(t, m.a.do(t, "POST", "/api/cash/close", m.admin, map[string]any{"branch_id": m.branch, "counted_cents": 5000}))

	r := m.a.do(t, "POST", path("/api/sales/", s.ID, "/void"), m.admin, map[string]any{"reason": "Devolución al cliente"})
	if r.Status != http.StatusConflict {
		t.Fatalf("cancelar sin caja abierta: %d %v", r.Status, r.Body)
	}
	if n := m.mp.orders[cid].refunded; n != 0 {
		t.Fatalf("no debía devolver dinero, reembolsos: %d", n)
	}
}
