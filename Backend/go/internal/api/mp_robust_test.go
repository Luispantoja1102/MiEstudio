package api

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func (m *mpFx) chargeKey(t *testing.T, key string, amount int) resp {
	t.Helper()
	return m.a.do(t, "POST", "/api/payments/point/charges", m.cashier, map[string]any{"branch_id": m.branch, "amount_cents": amount, "sale_key": key})
}

func (m *mpFx) orderCount() int {
	m.mp.mu.Lock()
	defer m.mp.mu.Unlock()
	return len(m.mp.orders)
}

// clockAfter adelanta el reloj de la API.
func (m *mpFx) clockAfter(d time.Duration) {
	at := m.a.now().Add(d)
	m.a.Now = func() time.Time { return at }
}

func TestChargeIsReusedForTheSameSale(t *testing.T) {
	m := newMP(t, true)
	first := m.chargeKey(t, "venta-1", 15000)
	if first.Status != http.StatusCreated {
		t.Fatalf("crear: %d %v", first.Status, first.Body)
	}
	id := first.Body["id"].(string)

	// doble clic o reintento: el mismo cobro, sin otra orden en la terminal
	again := m.chargeKey(t, "venta-1", 15000)
	if again.Status != http.StatusOK || again.Body["id"] != id || m.orderCount() != 1 {
		t.Fatalf("reintento pendiente: %d %v, órdenes %d", again.Status, again.Body, m.orderCount())
	}
	// aprobado y sin usar: también se retoma
	m.mp.set(id, "processed", cents(15000))
	if got := m.status(t, id); got != "approved" {
		t.Fatalf("estado: %s", got)
	}
	if r := m.chargeKey(t, "venta-1", 15000); r.Status != http.StatusOK || r.Body["id"] != id || r.Body["status"] != "approved" || m.orderCount() != 1 {
		t.Fatalf("reintento aprobado: %d %v", r.Status, r.Body)
	}
	// la venta se guardó pero la respuesta no llegó: el reintento retoma el mismo cobro (la venta se devuelve por su token)
	m.must(t, m.saleWithTerminal(t, id, 15000))
	if r := m.chargeKey(t, "venta-1", 15000); r.Status != http.StatusOK || r.Body["id"] != id || r.Body["used"] != true || m.orderCount() != 1 {
		t.Fatalf("reintento con la venta ya guardada: %d %v, órdenes %d", r.Status, r.Body, m.orderCount())
	}
	// una venta distinta es otro cobro
	if r := m.chargeKey(t, "venta-2", 15000); r.Status != http.StatusCreated || r.Body["id"] == id {
		t.Fatalf("otra venta: %d %v", r.Status, r.Body)
	}
}

func TestChargeNewAttemptAfterCancelOrChangedAmount(t *testing.T) {
	m := newMP(t, true)
	id1 := chargeID(t, m.chargeKey(t, "venta-1", 15000))
	m.must(t, m.a.do(t, "POST", "/api/payments/point/charges/"+id1+"/cancel", m.cashier, nil))
	key1 := m.mp.lastIdem

	id2 := chargeID(t, m.chargeKey(t, "venta-1", 15000)) // cancelado: se manda uno nuevo
	if id2 == id1 || m.mp.lastIdem == key1 {
		t.Fatalf("un intento nuevo necesita otra orden y otra clave: %s %s", id1, id2)
	}
	m.must(t, m.a.do(t, "POST", "/api/payments/point/charges/"+id2+"/cancel", m.cashier, nil))
	id3 := chargeID(t, m.chargeKey(t, "venta-1", 18000)) // cambió el monto
	if id3 == id2 {
		t.Fatal("otro monto es otro cobro")
	}
}

func TestChargeKeyIsStableWhenTheOrderWasNotSaved(t *testing.T) {
	m := newMP(t, true)
	id := chargeID(t, m.chargeKey(t, "venta-1", 15000))
	// la orden quedó en Mercado Pago pero la app no alcanzó a guardarla
	if _, err := m.a.DB.Exec(context.Background(), `DELETE FROM mp_charges WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	again := m.chargeKey(t, "venta-1", 15000)
	if again.Status != http.StatusCreated || again.Body["id"] != id || m.orderCount() != 1 {
		t.Fatalf("debe recuperar la misma orden: %d %v, órdenes %d", again.Status, again.Body, m.orderCount())
	}
}

func TestChargeWaitsWhileTheTerminalHasAPreviousCharge(t *testing.T) {
	m := newMP(t, true)
	old := chargeID(t, m.chargeKey(t, "venta-1", 15000))

	r := m.chargeKey(t, "venta-2", 9000)
	if r.Status != http.StatusConflict || r.Body["code"] != "terminal_busy" || !strings.Contains(r.Body["error"].(string), "$150.00") {
		t.Fatalf("terminal con un cobro vigente: %d %v", r.Status, r.Body)
	}
	if m.orderCount() != 1 {
		t.Fatal("no debe mandar otro cobro a la terminal")
	}
	// el cobro anterior ya se pagó: se resuelve y deja cobrar
	m.mp.set(old, "processed", cents(15000))
	if r := m.chargeKey(t, "venta-2", 9000); r.Status != http.StatusCreated {
		t.Fatalf("anterior ya aprobado: %d %v", r.Status, r.Body)
	}
	if got := m.status(t, old); got != "approved" {
		t.Fatalf("el anterior debe quedar aprobado: %s", got)
	}
}

func TestChargeCancelsAbandonedPreviousCharge(t *testing.T) {
	m := newMP(t, true)
	old := chargeID(t, m.chargeKey(t, "venta-1", 15000))
	m.age(t, old, "6 minutes")
	r := m.chargeKey(t, "venta-2", 9000)
	if r.Status != http.StatusCreated {
		t.Fatalf("el abandonado se cancela solo: %d %v", r.Status, r.Body)
	}
	if got := m.status(t, old); got != "canceled" {
		t.Fatalf("el anterior debe quedar cancelado: %s", got)
	}
	// si Mercado Pago no deja cancelarlo, se avisa y no se manda otro
	other := chargeID(t, r)
	m.age(t, other, "6 minutes")
	m.mp.cancelFail = true
	if r := m.chargeKey(t, "venta-3", 5000); r.Status != http.StatusConflict || r.Body["code"] != "terminal_busy" {
		t.Fatalf("no se pudo cancelar: %d %v", r.Status, r.Body)
	}
}

func TestChargeNeedingConfirmationGoesToReview(t *testing.T) {
	m := newMP(t, true)
	id := chargeID(t, m.charge(t, 15000))
	m.mp.set(id, "action_required", "")
	r := m.a.do(t, "GET", "/api/payments/point/charges/"+id, m.cashier, nil)
	if r.Body["status"] != "review" || !strings.Contains(r.Body["detail"].(string), "confirmar") {
		t.Fatalf("debe pasar a revisión: %v", r.Body)
	}
	if r := m.saleWithTerminal(t, id, 15000); r.Status != http.StatusConflict {
		t.Fatalf("una venta no puede usarlo: %d %v", r.Status, r.Body)
	}
	m.age(t, id, "10 minutes")
	got := m.orphans(t, m.cashier)
	if len(got) != 1 || got[0].ID != id || got[0].Status != "review" {
		t.Fatalf("debe verse en Caja: %+v", got)
	}
	if r := m.refundCharge(t, m.admin, id); r.Status != http.StatusNoContent {
		t.Fatalf("el administrador puede devolverlo: %d %v", r.Status, r.Body)
	}
}

func TestPaymentApprovedBeforeTheOrderClosesNeedsASecondLook(t *testing.T) {
	m := newMP(t, true)
	id := chargeID(t, m.charge(t, 15000))
	m.mp.setPay(id, "at_terminal", cents(15000), "approved")

	if got := m.status(t, id); got != "open" {
		t.Fatalf("la primera vez solo se anota: %s", got)
	}
	m.clockAfter(2 * time.Second)
	if got := m.status(t, id); got != "open" {
		t.Fatalf("antes de 5 s no se acepta: %s", got)
	}
	m.clockAfter(6 * time.Second)
	if got := m.status(t, id); got != "approved" {
		t.Fatalf("pasados 5 s sigue aprobado: %s", got)
	}

	// un aprobado que no se sostiene se descarta
	id2 := chargeID(t, m.charge(t, 9000))
	m.mp.setPay(id2, "at_terminal", cents(9000), "approved")
	m.status(t, id2)
	m.mp.setPay(id2, "at_terminal", "", "")
	m.clockAfter(20 * time.Second)
	if got := m.status(t, id2); got != "open" {
		t.Fatalf("ya no está aprobado: %s", got)
	}
	m.mp.set(id2, "canceled", "") // la terminal atiende un cobro a la vez
	m.status(t, id2)
	// un monto distinto nunca se acepta por esta vía
	id3 := chargeID(t, m.charge(t, 7000))
	m.mp.setPay(id3, "at_terminal", cents(100), "approved")
	m.status(t, id3)
	m.clockAfter(20 * time.Second)
	if got := m.status(t, id3); got != "open" {
		t.Fatalf("monto distinto: %s", got)
	}
}

func TestChargeStatusShowsWhereItIsInTheTerminal(t *testing.T) {
	m := newMP(t, true)
	id := chargeID(t, m.charge(t, 15000))
	if r := m.a.do(t, "GET", "/api/payments/point/charges/"+id, m.cashier, nil); r.Body["mp_status"] != "created" {
		t.Fatalf("aún no llega a la terminal: %v", r.Body)
	}
	m.mp.set(id, "at_terminal", "")
	if r := m.a.do(t, "GET", "/api/payments/point/charges/"+id, m.cashier, nil); r.Body["mp_status"] != "at_terminal" {
		t.Fatalf("ya está en la terminal: %v", r.Body)
	}
}
