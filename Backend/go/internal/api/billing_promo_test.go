package api

import (
	"context"
	"testing"
	"time"
)

// promoStuck deja una suscripción que terminó su promoción pero cuyo precio no se pudo subir
// (o la app no se enteró de que subió): la app sigue creyendo que se cobran $117.
func promoStuck(t *testing.T) *boFx {
	enablePromo(t)
	t.Helper()
	b := newBO(t)
	b.lapse()
	if r := b.subscribe(t, "basico"); r.Status != 201 {
		t.Fatalf("subscribe: %d %v", r.Status, r.Body)
	}
	b.mp.authorize("pre-1")
	b.charges(t, "pre-1", 117, 2)
	b.mp.preCancelFail = true // el PUT que sube el precio falla
	b.charges(t, "pre-1", 117, 1)
	b.mp.preCancelFail = false
	if amt := b.mandateAmount(t); amt != 11700 || b.paymentsCount() != 3 {
		t.Fatalf("preparación: monto %d, pagos %d", amt, b.paymentsCount())
	}
	return b
}

func (b *boFx) mandateAmount(t *testing.T) (amt int) {
	t.Helper()
	if err := b.a.DB.QueryRow(context.Background(), `SELECT amount_cents FROM subscription_mandates WHERE id = 1`).Scan(&amt); err != nil {
		t.Fatal(err)
	}
	return amt
}

// later adelanta el reloj de la API y corre el proceso de cada minuto.
func (b *boFx) later(t *testing.T, d time.Duration) {
	t.Helper()
	at := b.a.now().Add(d)
	b.a.Now = func() time.Time { return at }
	if _, err := b.a.ProcessNotifications(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestPromoFullChargeIsCreditedWhenTheAppMissedTheRaise(t *testing.T) {
	b := promoStuck(t)
	b.charges(t, "pre-1", 350, 1) // Mercado Pago sí había subido el precio
	var last int
	var note string
	if err := b.a.DB.QueryRow(context.Background(), `SELECT amount_cents, note FROM payments WHERE business_id = $1 ORDER BY id DESC LIMIT 1`, b.biz).Scan(&last, &note); err != nil {
		t.Fatal(err)
	}
	if b.paymentsCount() != 4 || last != 35000 || note != "Suscripción mensual" {
		t.Fatalf("el cobro completo debe acreditarse por lo cobrado: pagos %d, monto %d, nota %q", b.paymentsCount(), last, note)
	}
	if amt := b.mandateAmount(t); amt != 35000 {
		t.Fatalf("la suscripción debe quedar al precio completo: %d", amt)
	}
}

func TestPromoFullPriceIsNotAcceptedDuringThePromo(t *testing.T) {
	enablePromo(t)
	b := newBO(t)
	b.lapse()
	b.subscribe(t, "basico")
	b.mp.authorize("pre-1")
	b.charges(t, "pre-1", 350, 1)
	if b.paymentsCount() != 0 {
		t.Fatalf("con la promoción vigente solo vale el precio promocional: pagos %d", b.paymentsCount())
	}
}

func TestPromoPriceRaiseIsRetriedHourly(t *testing.T) {
	b := promoStuck(t)
	puts := b.mp.count("PUT /preapproval")

	b.later(t, 10*time.Minute)
	if n := b.mp.count("PUT /preapproval"); n != puts {
		t.Fatalf("antes de una hora no se reintenta: %d llamadas nuevas", n-puts)
	}
	b.mp.preCancelFail = true
	b.later(t, time.Hour)
	if n := b.mp.count("PUT /preapproval"); n != puts+1 || b.mandateAmount(t) != 11700 {
		t.Fatalf("reintento fallido: %d llamadas, monto %d", n-puts, b.mandateAmount(t))
	}
	b.later(t, time.Minute) // acaba de fallar: no insiste enseguida
	if n := b.mp.count("PUT /preapproval"); n != puts+1 {
		t.Fatalf("no debe insistir cada minuto: %d llamadas", n-puts)
	}
	b.mp.preCancelFail = false
	b.later(t, time.Hour)
	if got := b.recurringAmount("pre-1"); got != 350 || b.mandateAmount(t) != 35000 {
		t.Fatalf("debe subir el precio sin esperar otro cobro: Mercado Pago %v, app %d", got, b.mandateAmount(t))
	}
	b.later(t, time.Hour)
	if n := b.mp.count("PUT /preapproval"); n != puts+2 {
		t.Fatalf("ya corregido no vuelve a llamar: %d llamadas", n-puts)
	}
}

func TestPromoRaiseIsNotRetriedForCancelledSubscriptions(t *testing.T) {
	b := promoStuck(t)
	if _, err := b.a.DB.Exec(context.Background(), `UPDATE subscription_mandates SET status = 'cancelled' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	puts := b.mp.count("PUT /preapproval")
	b.later(t, 2*time.Hour)
	if n := b.mp.count("PUT /preapproval"); n != puts {
		t.Fatalf("una suscripción cancelada no se modifica: %d llamadas", n-puts)
	}
}
