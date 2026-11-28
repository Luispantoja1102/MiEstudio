package api

import "testing"

// Un cobro reembolsado no puede volver a pagar una venta.
func TestRefundedChargeCannotPayASale(t *testing.T) {
	m := newMP(t, true)
	cid := m.approved(t, 15000)
	if _, err := m.a.DB.Exec(t.Context(), `UPDATE mp_charges SET refunded_at = now() WHERE id = $1`, cid); err != nil {
		t.Fatal(err)
	}
	if r := m.a.do(t, "GET", "/api/payments/point/charges/"+cid, m.cashier, nil); r.Body["refunded"] != true {
		t.Fatalf("el estado debe decir que está reembolsado: %d %v", r.Status, r.Body)
	}
	if r := m.saleWithTerminal(t, cid, 15000); r.Status != 409 {
		t.Fatalf("venta con un cobro reembolsado: %d %v", r.Status, r.Body)
	}
}
