package api

import (
	"fmt"
	"net/http"
	"testing"
)

// age envejece un cobro para que entre (o salga) de la lista de cobros sin venta.
func (m *mpFx) age(t *testing.T, id, interval string) {
	t.Helper()
	if _, err := m.a.DB.Exec(t.Context(), `UPDATE mp_charges SET created_at = now() - $2::interval WHERE id = $1`, id, interval); err != nil {
		t.Fatal(err)
	}
}

func (m *mpFx) orphans(t *testing.T, token string) []orphanCharge {
	t.Helper()
	return list[orphanCharge](t, m.a, fmt.Sprintf("/api/payments/point/unconsumed?branch_id=%d", m.branch), token)
}

func (m *mpFx) refundCharge(t *testing.T, token, id string) resp {
	return m.a.do(t, "POST", "/api/payments/point/charges/"+id+"/refund", token, nil)
}

func TestUnconsumedListsChargesWithoutSale(t *testing.T) {
	m := newMP(t, true)

	lost := m.approved(t, 15000) // aprobado y nunca registrado
	m.age(t, lost, "10 minutes")

	late := chargeID(t, m.charge(t, 20000)) // quedó pendiente en el sistema y el cliente pagó después
	m.mp.set(late, "processed", cents(20000))
	m.age(t, late, "9 minutes")

	mismatch := chargeID(t, m.charge(t, 30000)) // la terminal cobró otro monto
	m.mp.set(mismatch, "processed", cents(100))
	m.age(t, mismatch, "8 minutes")

	recent := m.approved(t, 11000) // apenas se está registrando
	sold := m.approved(t, 15000)
	m.must(t, m.saleWithTerminal(t, sold, 15000))
	m.age(t, sold, "10 minutes")
	waiting := chargeID(t, m.charge(t, 12000)) // sigue sin pagarse
	m.age(t, waiting, "10 minutes")
	old := m.approved(t, 13000)
	m.age(t, old, "8 days")

	got := m.orphans(t, m.cashier)
	if len(got) != 3 || got[0].ID != mismatch || got[1].ID != late || got[2].ID != lost {
		t.Fatalf("lista (reciente=%s): %+v", recent, got)
	}
	if got[0].Status != "error" || got[0].Detail == "" || got[1].Status != "approved" || got[2].AmountCents != 15000 {
		t.Fatalf("datos: %+v", got)
	}
	if r := m.a.do(t, "GET", "/api/payments/point/unconsumed", m.cashier, nil); r.Status != 400 {
		t.Fatalf("sin sucursal: %d", r.Status)
	}
}

func TestRefundUnconsumedCharge(t *testing.T) {
	m := newMP(t, true)
	cid := m.approved(t, 15000)
	m.age(t, cid, "10 minutes")

	if r := m.refundCharge(t, m.cashier, cid); r.Status != http.StatusForbidden {
		t.Fatalf("el cajero no reembolsa: %d %v", r.Status, r.Body)
	}
	m.mp.refundFail = "insufficient funds to refund"
	if r := m.refundCharge(t, m.admin, cid); r.Status != 502 || r.Body["code"] != "refund_failed" {
		t.Fatalf("reembolso fallido: %d %v", r.Status, r.Body)
	}
	if len(m.orphans(t, m.admin)) != 1 {
		t.Fatal("si Mercado Pago falla, el cobro sigue en la lista")
	}
	m.mp.refundFail = ""
	if r := m.refundCharge(t, m.admin, cid); r.Status != 204 {
		t.Fatalf("reembolsar: %d %v", r.Status, r.Body)
	}
	if m.mp.orders[cid].refunded != 1 || len(m.orphans(t, m.admin)) != 0 {
		t.Fatalf("reembolsos %d, lista %+v", m.mp.orders[cid].refunded, m.orphans(t, m.admin))
	}
	if r := m.refundCharge(t, m.admin, cid); r.Status != 409 || m.mp.orders[cid].refunded != 1 {
		t.Fatalf("segundo reembolso: %d %v", r.Status, r.Body)
	}

	// un cobro con venta se devuelve cancelando la venta, no por aquí; uno sin pagar no tiene qué devolver
	sold := m.approved(t, 15000)
	m.must(t, m.saleWithTerminal(t, sold, 15000))
	waiting := chargeID(t, m.charge(t, 12000))
	for _, c := range []string{sold, waiting} {
		if r := m.refundCharge(t, m.admin, c); r.Status != 409 || m.mp.orders[c].refunded != 0 {
			t.Fatalf("reembolso de %s: %d %v", c, r.Status, r.Body)
		}
	}
	if r := m.refundCharge(t, m.admin, "NOEXISTE"); r.Status != 404 {
		t.Fatalf("cobro inexistente: %d", r.Status)
	}
}

// chargeID devuelve el id (texto) de un cobro recién creado.
func chargeID(t *testing.T, r resp) string {
	t.Helper()
	if r.Status != http.StatusCreated {
		t.Fatalf("crear cobro: %d %v", r.Status, r.Body)
	}
	return r.Body["id"].(string)
}
