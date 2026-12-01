package api

import (
	"context"
	"strings"
	"testing"
)

func (f *pbFx) newReferrer(t *testing.T, name, code string) int64 {
	t.Helper()
	body := map[string]any{"name": name, "email": strings.ToLower(name) + "@v.com"}
	if code != "" {
		body["code"] = code
	}
	r := f.a.do(t, "POST", "/api/platform/referrers", f.plat, body)
	if r.Status != 201 {
		t.Fatalf("vendedor: %d %v", r.Status, r.Body)
	}
	return int64(r.Body["id"].(float64))
}

func (f *pbFx) commissions(t *testing.T, ref int64) (n, total int) {
	f.a.DB.QueryRow(context.Background(), `SELECT count(*), COALESCE(sum(commission_cents), 0) FROM commissions WHERE referrer_id = $1 AND status <> 'void'`, ref).Scan(&n, &total)
	return
}

func TestReferrerCRUDAndPermissions(t *testing.T) {
	f := newPB(t)
	id := f.newReferrer(t, "Ana", "ANA2026")
	if r := f.a.do(t, "POST", "/api/platform/referrers", f.plat, map[string]any{"name": "Otra", "code": "ana2026"}); r.Status != 409 {
		t.Fatalf("código repetido: %d", r.Status)
	}
	if r := f.a.do(t, "POST", "/api/platform/referrers", f.plat, map[string]any{"name": "X", "code": "a b"}); r.Status != 400 {
		t.Fatalf("código inválido: %d", r.Status)
	}
	auto := f.a.do(t, "POST", "/api/platform/referrers", f.plat, map[string]any{"name": "Luis"})
	if auto.Status != 201 || len(auto.Body["code"].(string)) != 6 {
		t.Fatalf("código al azar: %v", auto.Body)
	}
	if r := f.a.do(t, "PATCH", path("/api/platform/referrers/", id), f.plat, map[string]any{"phone": "555", "status": "inactive"}); r.Status != 200 || r.Body["phone"] != "555" || r.Body["name"] != "Ana" {
		t.Fatalf("editar: %d %v", r.Status, r.Body)
	}
	for name, tok := range map[string]string{"soporte": f.support, "negocio": f.admin} {
		if r := f.a.do(t, "GET", "/api/platform/referrers", tok, nil); r.Status != 403 {
			t.Errorf("%s no debe ver vendedores: %d", name, r.Status)
		}
	}
}

func TestSignupWithReferralCode(t *testing.T) {
	f := newPB(t)
	id := f.newReferrer(t, "Ana", "ANA2026")
	reg := func(email, code string) resp {
		f.a.SignupVerifyOff = true
		return f.a.do(t, "POST", "/api/auth/register", "", map[string]any{"business_name": "Spa " + email, "kind": "spa", "name": "D", "email": email, "password": "supersecreta1", "accept_terms": true, "referral_code": code})
	}
	if r := reg("nuevo@x.com", "NOEXISTE"); r.Status != 400 {
		t.Fatalf("código falso: %d", r.Status)
	}
	if r := reg("ana@v.com", "ana2026"); r.Status != 400 {
		t.Fatalf("no puede usar su propio código: %d", r.Status)
	}
	if r := reg("bueno@x.com", " ana2026 "); r.Status != 201 {
		t.Fatalf("código válido: %d %v", r.Status, r.Body)
	}
	var n int
	f.a.DB.QueryRow(context.Background(), `SELECT count(*) FROM businesses WHERE referrer_id = $1`, id).Scan(&n)
	if n != 1 {
		t.Fatalf("el negocio debe quedar ligado al vendedor: %d", n)
	}
	// vendedor inactivo: su código ya no sirve
	f.a.do(t, "PATCH", path("/api/platform/referrers/", id), f.plat, map[string]any{"status": "inactive"})
	if r := reg("tarde@x.com", "ANA2026"); r.Status != 400 {
		t.Fatalf("vendedor inactivo: %d", r.Status)
	}
}

func TestCommissionLadderAndOneCommissionPerPayment(t *testing.T) {
	f := newPB(t)
	id := f.newReferrer(t, "Ana", "ANA2026")
	if r := f.a.do(t, "PUT", path("/api/platform/businesses/", f.biz, "/referrer"), f.plat, map[string]any{"referrer_id": id}); r.Status != 204 {
		t.Fatalf("asignar: %d", r.Status)
	}
	if r := f.pay(t, map[string]any{"amount_cents": 100000, "months": 1, "method": "transfer"}); r.Status != 201 {
		t.Fatalf("pago: %d %v", r.Status, r.Body)
	}
	if n, total := f.commissions(t, id); n != 1 || total != 15000 {
		t.Fatalf("primer cobro, nivel 1 (15 %%): %d %d", n, total)
	}
	f.pay(t, map[string]any{"amount_cents": 100000, "months": 1, "method": "cash"})
	if n, total := f.commissions(t, id); n != 2 || total != 30000 {
		t.Fatalf("cada cobro paga: %d %d", n, total)
	}
	if f.pay(t, map[string]any{"amount_cents": 0, "months": 1, "method": "courtesy"}).Status != 201 {
		t.Fatal("cortesía")
	}
	if n, _ := f.commissions(t, id); n != 2 {
		t.Fatalf("una cortesía no paga comisión: %d", n)
	}
	// la tasa queda guardada: la escalera nueva no cambia lo ya generado, y 5 ventas cerradas suben a 17 %
	for i := 0; i < 4; i++ { // otros cuatro negocios que ya pagaron: con el de arriba, 5 cerrados
		var bid int64
		f.a.DB.QueryRow(context.Background(), `INSERT INTO businesses (name, slug, kind, status, referrer_id) VALUES ($1, $1, 'spa', 'active', $2) RETURNING id`, "N"+string(rune('a'+i)), id).Scan(&bid)
		f.a.DB.Exec(context.Background(), `INSERT INTO payments (business_id, amount_cents, method, plan, months, period_start, period_end, note) VALUES ($1, 100, 'cash', 'basico', 1, now(), now(), '')`, bid)
	}
	f.pay(t, map[string]any{"amount_cents": 100000, "months": 1, "method": "cash"})
	var rate int
	f.a.DB.QueryRow(context.Background(), `SELECT rate_bp FROM commissions WHERE referrer_id = $1 ORDER BY id DESC LIMIT 1`, id).Scan(&rate)
	if rate != 1700 {
		t.Fatalf("con 5 ventas cerradas la tasa es 17 %%: %d", rate)
	}
	var first int
	f.a.DB.QueryRow(context.Background(), `SELECT rate_bp FROM commissions WHERE referrer_id = $1 ORDER BY id LIMIT 1`, id).Scan(&first)
	if first != 1500 {
		t.Fatalf("la comisión vieja conserva su tasa: %d", first)
	}
	// el mismo cobro no puede pagar dos veces
	var pid int64
	f.a.DB.QueryRow(context.Background(), `SELECT payment_id FROM commissions WHERE referrer_id = $1 LIMIT 1`, id).Scan(&pid)
	if _, err := f.a.DB.Exec(context.Background(), `INSERT INTO commissions (referrer_id, business_id, payment_id, amount_cents, rate_bp, tier, closed_sales, commission_cents) VALUES ($1, $2, $3, 1, 1, 0, 1, 1)`, id, f.biz, pid); err == nil {
		t.Fatal("un cobro no debe pagar dos comisiones")
	}
	// sin vendedor, nada se genera
	f.a.do(t, "PUT", path("/api/platform/businesses/", f.biz, "/referrer"), f.plat, map[string]any{"referrer_id": nil})
	before, _ := f.commissions(t, id)
	f.pay(t, map[string]any{"amount_cents": 100000, "months": 1, "method": "cash"})
	if after, _ := f.commissions(t, id); after != before {
		t.Fatalf("sin vendedor no hay comisión: %d → %d", before, after)
	}
}

func TestMercadoPagoChargePaysCommission(t *testing.T) {
	enablePromo(t)
	b := newBO(t)
	b.lapse()
	id := b.newReferrer(t, "Ana", "ANA2026")
	b.a.do(t, "PUT", path("/api/platform/businesses/", b.biz, "/referrer"), b.plat, map[string]any{"referrer_id": id})
	b.subscribe(t, "basico")
	b.mp.authorize("pre-1")
	b.charges(t, "pre-1", 117, 1) // promoción: 117 pesos
	if n, total := b.commissions(t, id); n != 1 || total != 1755 {
		t.Fatalf("15 %% de $117: %d %d", n, total)
	}
	_, pay := b.mp.charge("pre-1", 117, "approved") // el mismo aviso repetido no duplica
	for i := 0; i < 3; i++ {
		b.hook(t, "type=payment&data.id="+pay)
	}
	if n, _ := b.commissions(t, id); n != 2 {
		t.Fatalf("un cobro nuevo, una comisión nueva: %d", n)
	}
}

func TestPayoutAndVoid(t *testing.T) {
	f := newPB(t)
	id := f.newReferrer(t, "Ana", "ANA2026")
	f.a.do(t, "PUT", path("/api/platform/businesses/", f.biz, "/referrer"), f.plat, map[string]any{"referrer_id": id})
	f.pay(t, map[string]any{"amount_cents": 100000, "months": 1, "method": "cash"})
	f.pay(t, map[string]any{"amount_cents": 100000, "months": 1, "method": "cash"})
	var c1 int64
	f.a.DB.QueryRow(context.Background(), `SELECT min(id) FROM commissions`).Scan(&c1)
	if r := f.a.do(t, "POST", path("/api/platform/commissions/", c1, "/void"), f.plat, map[string]any{"reason": "reembolso"}); r.Status != 200 {
		t.Fatalf("anular: %d", r.Status)
	}
	r := f.a.do(t, "POST", path("/api/platform/referrers/", id, "/payouts"), f.plat, map[string]any{"note": "SPEI"})
	if r.Status != 201 || r.Body["total_cents"].(float64) != 15000 || r.Body["count"].(float64) != 1 {
		t.Fatalf("liquidar solo lo pendiente (la anulada no cuenta): %d %v", r.Status, r.Body)
	}
	if r := f.a.do(t, "POST", path("/api/platform/referrers/", id, "/payouts"), f.plat, map[string]any{}); r.Status != 409 {
		t.Fatalf("ya no hay nada pendiente: %d", r.Status)
	}
	var c2 int64
	f.a.DB.QueryRow(context.Background(), `SELECT max(id) FROM commissions`).Scan(&c2)
	if r := f.a.do(t, "POST", path("/api/platform/commissions/", c2, "/void"), f.plat, nil); r.Status != 409 {
		t.Fatalf("una pagada no se anula: %d", r.Status)
	}
	d := f.a.do(t, "GET", path("/api/platform/referrers/", id), f.plat, nil)
	ref := d.Body["referrer"].(map[string]any)
	if d.Status != 200 || ref["paid_cents"].(float64) != 15000 || ref["pending_cents"].(float64) != 0 || len(d.Body["payouts"].([]any)) != 1 {
		t.Fatalf("detalle: %d %v", d.Status, d.Body)
	}
}

func TestPlatformIncomeSplitsProfitAfterCommissions(t *testing.T) {
	f := newPB(t)
	id := f.newReferrer(t, "Ana", "ANA2026")
	f.a.do(t, "PUT", path("/api/platform/businesses/", f.biz, "/referrer"), f.plat, map[string]any{"referrer_id": id})
	f.pay(t, map[string]any{"amount_cents": 100000, "months": 1, "method": "cash"})
	f.pay(t, map[string]any{"amount_cents": 0, "months": 1, "method": "courtesy"}) // no cuenta
	f.a.do(t, "POST", "/api/platform/expenses", f.plat, map[string]any{"label": "Servidor", "amount_cents": 20000})
	r := f.a.do(t, "GET", "/api/platform/income", f.plat, nil)
	// cobrado 1000 − gastos 200 − comisión 150 = utilidad 650; entre 3 socios
	if r.Status != 200 || r.Body["collected_cents"].(float64) != 100000 || r.Body["expenses_cents"].(float64) != 20000 ||
		r.Body["profit_cents"].(float64) != 65000 || r.Body["profit_per_partner_cents"].(float64) != 21666 || r.Body["per_partner_cents"].(float64) != 33333 {
		t.Fatalf("ingresos: %d %v", r.Status, r.Body)
	}
	if r := f.a.do(t, "GET", "/api/platform/income?partners=0", f.plat, nil); r.Status != 400 {
		t.Fatalf("socios inválidos: %d", r.Status)
	}
	if r := f.a.do(t, "GET", "/api/platform/income", f.support, nil); r.Status != 403 {
		t.Fatalf("solo el administrador: %d", r.Status)
	}
	csv := string(f.a.do(t, "GET", "/api/platform/income?format=csv", f.plat, nil).Raw)
	if !strings.Contains(csv, "Utilidad,650.00") || !strings.Contains(csv, "Barbería Norte") {
		t.Fatalf("csv: %s", csv)
	}
}
