package api

import "testing"

// enablePromo enciende la promoción solo durante una prueba (estas pruebas no corren en paralelo).
func enablePromo(t *testing.T) {
	before := promoEnabled
	promoEnabled = true
	t.Cleanup(func() { promoEnabled = before })
}

// Quien ya contrató la promoción la conserva aunque se ponga en pausa.
func TestPausingPromoKeepsExistingSubscriptions(t *testing.T) {
	enablePromo(t)
	b := newBO(t)
	b.lapse()
	b.subscribe(t, "basico")
	b.mp.authorize("pre-1")
	promoEnabled = false
	b.charges(t, "pre-1", 117, 3)
	if got := b.recurringAmount("pre-1"); b.paymentsCount() != 3 || got != 350 {
		t.Fatalf("debe acreditar los 3 cobros y luego subir el precio: pagos %d, monto %v", b.paymentsCount(), got)
	}
}

// Con la promoción en pausa, un negocio que nunca ha pagado contrata al precio normal.
func TestPromoPausedChargesFullPrice(t *testing.T) {
	b := newBO(t)
	b.lapse()
	if r := b.a.do(t, "GET", "/api/billing", b.admin, nil); r.Body["promo_eligible"] != false {
		t.Fatalf("la pantalla no debe ofrecer la promoción: %v", r.Body["promo_eligible"])
	}
	r := b.subscribe(t, "basico")
	if r.Status != 201 || r.Body["amount_cents"].(float64) != 35000 || r.Body["promo_months"].(float64) != 0 {
		t.Fatalf("debe cobrar el precio normal: %d %v", r.Status, r.Body)
	}
	if got := b.recurringAmount("pre-1"); got != 350 {
		t.Fatalf("a Mercado Pago debe ir el precio normal: %v", got)
	}
}
