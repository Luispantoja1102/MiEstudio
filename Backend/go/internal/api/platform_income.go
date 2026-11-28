package api

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// platformIncome: lo cobrado en el mes (por Mercado Pago o registrado a mano), lo que cuesta operar, lo que se debe a los
// vendedores y la parte de cada socio (partes iguales de lo cobrado y de la utilidad). Con ?format=csv se descarga.
func (a *API) platformIncome(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	loc, err := time.LoadLocation(financeTZ)
	if err != nil {
		loc = time.UTC
	}
	now := a.now().In(loc)
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	if q := strings.TrimSpace(r.URL.Query().Get("month")); q != "" {
		if start, err = time.ParseInLocation("2006-01", q, loc); err != nil {
			writeErr(w, http.StatusBadRequest, "mes inválido")
			return
		}
	}
	partners := 3
	if q := r.URL.Query().Get("partners"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 1 || n > 20 {
			writeErr(w, http.StatusBadRequest, "socios inválidos (1 a 20)")
			return
		}
		partners = n
	}
	ms := start.Format("2006-01-02")
	const inMonth = ` >= ($1::text::timestamp AT TIME ZONE $2) AND %s < (($1::text::timestamp + interval '1 month') AT TIME ZONE $2)`

	type pay struct {
		ID          int64     `json:"id"`
		At          time.Time `json:"at"`
		Business    string    `json:"business_name"`
		Plan        string    `json:"plan"`
		Months      int       `json:"months"`
		Method      string    `json:"method"`
		Source      string    `json:"source"` // mercado_pago | manual
		AmountCents int       `json:"amount_cents"`
	}
	payments := []pay{}
	collected := 0
	rows, err := a.DB.Query(ctx, `SELECT p.id, p.created_at, b.name, p.plan, p.months, p.method, p.amount_cents FROM payments p JOIN businesses b ON b.id = p.business_id
	  WHERE p.method <> 'courtesy' AND p.created_at`+strings.Replace(inMonth, "%s", "p.created_at", 1)+` ORDER BY p.created_at DESC, p.id DESC`, ms, financeTZ)
	if err != nil {
		serverErr(w)
		return
	}
	for rows.Next() {
		var x pay
		if rows.Scan(&x.ID, &x.At, &x.Business, &x.Plan, &x.Months, &x.Method, &x.AmountCents) == nil {
			x.Source = "manual"
			if x.Method == "mercadopago" {
				x.Source = "mercado_pago"
			}
			payments = append(payments, x)
			collected += x.AmountCents
		}
	}
	rows.Close()

	var expenses, commPending, commPaid, commCount int
	a.DB.QueryRow(ctx, `SELECT COALESCE(sum(amount_cents), 0) FROM platform_expenses WHERE day >= $1::text::date AND day < ($1::text::date + interval '1 month')::date`, ms).Scan(&expenses)
	a.DB.QueryRow(ctx, `SELECT COALESCE(sum(commission_cents) FILTER (WHERE status = 'pending'), 0), COALESCE(sum(commission_cents) FILTER (WHERE status = 'paid'), 0), count(*) FILTER (WHERE status <> 'void')
	  FROM commissions WHERE created_at`+strings.Replace(inMonth, "%s", "created_at", 1), ms, financeTZ).Scan(&commPending, &commPaid, &commCount)

	before := collected - expenses
	profit := before - commPending - commPaid
	out := map[string]any{
		"month": start.Format("2006-01"), "partners": partners, "payments": payments, "count": len(payments),
		"collected_cents": collected, "expenses_cents": expenses, "profit_before_commissions_cents": before,
		"commissions":  map[string]any{"total_cents": commPending + commPaid, "pending_cents": commPending, "paid_cents": commPaid, "count": commCount},
		"profit_cents": profit, "per_partner_cents": collected / partners, "profit_per_partner_cents": profit / partners,
	}
	if r.URL.Query().Get("format") != "csv" {
		writeJSON(w, http.StatusOK, out)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="ingresos-`+start.Format("2006-01")+`.csv"`)
	cw := csv.NewWriter(w)
	money := func(c int) string { return cents(c) }
	cw.Write([]string{"Fecha", "Negocio", "Plan", "Meses", "Origen", "Monto MXN"})
	for _, x := range payments {
		cw.Write([]string{x.At.In(loc).Format("2006-01-02"), csvSafe(x.Business), x.Plan, strconv.Itoa(x.Months), x.Source, money(x.AmountCents)})
	}
	cw.Write(nil)
	for _, l := range [][2]string{
		{"Cobrado", money(collected)}, {"Gastos", money(expenses)}, {"Comisiones de vendedores", money(commPending + commPaid)},
		{"Utilidad", money(profit)}, {"Socios", strconv.Itoa(partners)}, {"Parte de cada socio (cobrado)", money(collected / partners)}, {"Parte de cada socio (utilidad)", money(profit / partners)},
	} {
		cw.Write([]string{l[0], l[1]})
	}
	cw.Flush()
}

// csvSafe evita que una hoja de cálculo ejecute como fórmula un texto que empieza con = + - @.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}
