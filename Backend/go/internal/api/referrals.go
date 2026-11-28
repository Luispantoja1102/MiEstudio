package api

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"miestudio/backend-go/internal/auth"
)

// Vendedores y comisiones. El nivel depende de las «ventas cerradas» (negocios referidos que ya pagaron al menos una
// vez). Cada cobro de un negocio referido paga la comisión del nivel que tenga el vendedor en ese momento.

type commissionTier struct{ From, RateBP int }

var commissionLadder = []commissionTier{{0, 1500}, {5, 1700}, {10, 1900}, {20, 2100}, {35, 2300}, {50, 2500}}

func tierIndexFor(closed int) int {
	idx := 0
	for i, t := range commissionLadder {
		if closed >= t.From {
			idx = i
		}
	}
	return idx
}

// nextTier: siguiente nivel y cuántas ventas faltan; nil si ya está en el máximo.
func nextTier(closed int) map[string]any {
	i := tierIndexFor(closed) + 1
	if i >= len(commissionLadder) {
		return nil
	}
	return map[string]any{"from": commissionLadder[i].From, "rate_bp": commissionLadder[i].RateBP, "missing": commissionLadder[i].From - closed}
}

var referralCodeRE = regexp.MustCompile(`^[A-Z0-9]{4,12}$`)

func normalizeCode(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

// randomCode: 6 caracteres sin los confusos (0, O, 1, I).
func randomCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 6)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}

// referrerByCode: el vendedor activo con ese código, o 0.
func (a *API) referrerByCode(ctx context.Context, code string) (id int64, email string) {
	code = normalizeCode(code)
	if !referralCodeRE.MatchString(code) {
		return 0, ""
	}
	a.DB.QueryRow(ctx, `SELECT id, email FROM referrers WHERE code = $1 AND status = 'active'`, code).Scan(&id, &email)
	return id, email
}

// recordCommission registra la comisión de un cobro (dentro de la misma transacción que el cobro). Los cobros en
// cortesía no pagan comisión. El cobro ya registrado no vuelve a pagar: payment_id es único.
func (a *API) recordCommission(ctx context.Context, q execQueryer, bizID, paymentID int64, amountCents int, method string) error {
	if method == "courtesy" || amountCents <= 0 {
		return nil
	}
	var refID *int64
	if err := q.QueryRow(ctx, `SELECT referrer_id FROM businesses WHERE id = $1`, bizID).Scan(&refID); err != nil || refID == nil {
		return err
	}
	// ventas cerradas antes de este cobro; si el negocio ya había pagado, este cobro no suma una nueva
	var closedBefore int
	var alreadyClosed bool
	if err := q.QueryRow(ctx, `SELECT
	    (SELECT count(*) FROM businesses b WHERE b.referrer_id = $1 AND EXISTS (SELECT 1 FROM payments p WHERE p.business_id = b.id AND p.method <> 'courtesy' AND p.id <> $3)),
	    EXISTS (SELECT 1 FROM payments p WHERE p.business_id = $2 AND p.method <> 'courtesy' AND p.id <> $3)`, *refID, bizID, paymentID).Scan(&closedBefore, &alreadyClosed); err != nil {
		return err
	}
	closed := closedBefore
	if !alreadyClosed {
		closed++
	}
	rate := commissionLadder[tierIndexFor(closed)].RateBP
	commission := (amountCents*rate + 5000) / 10000
	_, err := q.Exec(ctx, `INSERT INTO commissions (referrer_id, business_id, payment_id, amount_cents, rate_bp, tier, closed_sales, commission_cents)
	  VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (payment_id) DO NOTHING`,
		*refID, bizID, paymentID, amountCents, rate, tierIndexFor(closed), closed, commission)
	return err
}

type referrerRow struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	Code         string `json:"code"`
	Status       string `json:"status"`
	Notes        string `json:"notes"`
	Businesses   int    `json:"businesses"`
	ClosedSales  int    `json:"closed_sales"`
	RateBP       int    `json:"rate_bp"`
	Next         any    `json:"next_tier"`
	PendingCents int    `json:"pending_cents"`
	PaidCents    int    `json:"paid_cents"`
}

const referrerSelect = `SELECT r.id, r.name, r.email, r.phone, r.code, r.status, r.notes,
	(SELECT count(*) FROM businesses b WHERE b.referrer_id = r.id),
	(SELECT count(*) FROM businesses b WHERE b.referrer_id = r.id AND EXISTS (SELECT 1 FROM payments p WHERE p.business_id = b.id AND p.method <> 'courtesy')),
	COALESCE((SELECT sum(commission_cents) FROM commissions c WHERE c.referrer_id = r.id AND c.status = 'pending'), 0),
	COALESCE((SELECT sum(commission_cents) FROM commissions c WHERE c.referrer_id = r.id AND c.status = 'paid'), 0)
	FROM referrers r `

func scanReferrer(row pgx.Row) (referrerRow, error) {
	var x referrerRow
	err := row.Scan(&x.ID, &x.Name, &x.Email, &x.Phone, &x.Code, &x.Status, &x.Notes, &x.Businesses, &x.ClosedSales, &x.PendingCents, &x.PaidCents)
	x.RateBP = commissionLadder[tierIndexFor(x.ClosedSales)].RateBP
	x.Next = nextTier(x.ClosedSales)
	return x, err
}

func (a *API) platformReferrers(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(r.Context(), referrerSelect+`ORDER BY r.status, r.name`)
	if err != nil {
		serverErr(w)
		return
	}
	defer rows.Close()
	out := []referrerRow{}
	for rows.Next() {
		x, err := scanReferrer(rows)
		if err != nil {
			serverErr(w)
			return
		}
		out = append(out, x)
	}
	writeJSON(w, http.StatusOK, out)
}

type referrerReq struct {
	Name   *string `json:"name"`
	Email  *string `json:"email"`
	Phone  *string `json:"phone"`
	Code   *string `json:"code"`
	Status *string `json:"status"`
	Notes  *string `json:"notes"`
}

func clip(s *string, max int) (string, bool) {
	if s == nil {
		return "", true
	}
	v := strings.TrimSpace(*s)
	return v, utf8.RuneCountInString(v) <= max
}

func (a *API) platformCreateReferrer(w http.ResponseWriter, r *http.Request) {
	var req referrerReq
	if !decode(w, r, &req) {
		writeErr(w, http.StatusBadRequest, "solicitud inválida")
		return
	}
	name, ok1 := clip(req.Name, 80)
	email, ok2 := clip(req.Email, 120)
	phone, ok3 := clip(req.Phone, 30)
	notes, ok4 := clip(req.Notes, 500)
	email = strings.ToLower(email)
	if name == "" || !ok1 || !ok2 || !ok3 || !ok4 || (email != "" && !validEmail(email)) {
		writeErr(w, http.StatusBadRequest, "revisa el nombre, el correo y el teléfono")
		return
	}
	code := ""
	if req.Code != nil {
		if code = normalizeCode(*req.Code); !referralCodeRE.MatchString(code) {
			writeErr(w, http.StatusBadRequest, "el código lleva de 4 a 12 letras o números")
			return
		}
	}
	for try := 0; try < 8; try++ {
		c := code
		if c == "" {
			c = randomCode()
		}
		var id int64
		err := a.DB.QueryRow(r.Context(), `INSERT INTO referrers (name, email, phone, code, notes) VALUES ($1, $2, $3, $4, $5) RETURNING id`, name, email, phone, c, notes).Scan(&id)
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			if code != "" {
				writeErr(w, http.StatusConflict, "ese código ya lo tiene otro vendedor")
				return
			}
			continue // código al azar repetido: se intenta otro
		}
		if err != nil {
			serverErr(w)
			return
		}
		x, _ := scanReferrer(a.DB.QueryRow(r.Context(), referrerSelect+`WHERE r.id = $1`, id))
		writeJSON(w, http.StatusCreated, x)
		return
	}
	serverErr(w)
}

func (a *API) platformUpdateReferrer(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req referrerReq
	if !decode(w, r, &req) {
		writeErr(w, http.StatusBadRequest, "solicitud inválida")
		return
	}
	name, ok1 := clip(req.Name, 80)
	email, ok2 := clip(req.Email, 120)
	phone, ok3 := clip(req.Phone, 30)
	notes, ok4 := clip(req.Notes, 500)
	email = strings.ToLower(email)
	if !ok1 || !ok2 || !ok3 || !ok4 || (req.Name != nil && name == "") || (email != "" && !validEmail(email)) ||
		(req.Status != nil && *req.Status != "active" && *req.Status != "inactive") {
		writeErr(w, http.StatusBadRequest, "revisa los datos")
		return
	}
	status := ""
	if req.Status != nil {
		status = *req.Status
	}
	tag, err := a.DB.Exec(r.Context(), `UPDATE referrers SET name = COALESCE($2, name), email = COALESCE($3, email), phone = COALESCE($4, phone),
	    notes = COALESCE($5, notes), status = COALESCE(NULLIF($6, ''), status) WHERE id = $1`,
		id, nullIf(req.Name, name), nullIf(req.Email, email), nullIf(req.Phone, phone), nullIf(req.Notes, notes), status)
	if err != nil {
		serverErr(w)
		return
	}
	if tag.RowsAffected() == 0 {
		notFound(w)
		return
	}
	x, _ := scanReferrer(a.DB.QueryRow(r.Context(), referrerSelect+`WHERE r.id = $1`, id))
	writeJSON(w, http.StatusOK, x)
}

// nullIf: el valor limpio si el campo vino en la solicitud; nil (no cambiar) si no vino.
func nullIf(sent *string, v string) any {
	if sent == nil {
		return nil
	}
	return v
}

type commissionRow struct {
	ID              int64     `json:"id"`
	BusinessID      int64     `json:"business_id"`
	BusinessName    string    `json:"business_name"`
	AmountCents     int       `json:"amount_cents"`
	RateBP          int       `json:"rate_bp"`
	Tier            int       `json:"tier"`
	ClosedSales     int       `json:"closed_sales"`
	CommissionCents int       `json:"commission_cents"`
	Status          string    `json:"status"`
	VoidReason      string    `json:"void_reason"`
	CreatedAt       time.Time `json:"created_at"`
}

func (a *API) platformReferrer(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	x, err := scanReferrer(a.DB.QueryRow(ctx, referrerSelect+`WHERE r.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	} else if err != nil {
		serverErr(w)
		return
	}
	comms := []commissionRow{}
	if rows, err := a.DB.Query(ctx, `SELECT c.id, c.business_id, b.name, c.amount_cents, c.rate_bp, c.tier, c.closed_sales, c.commission_cents, c.status, c.void_reason, c.created_at
	   FROM commissions c JOIN businesses b ON b.id = c.business_id WHERE c.referrer_id = $1 ORDER BY c.created_at DESC, c.id DESC LIMIT 200`, id); err == nil {
		for rows.Next() {
			var c commissionRow
			if rows.Scan(&c.ID, &c.BusinessID, &c.BusinessName, &c.AmountCents, &c.RateBP, &c.Tier, &c.ClosedSales, &c.CommissionCents, &c.Status, &c.VoidReason, &c.CreatedAt) == nil {
				comms = append(comms, c)
			}
		}
		rows.Close()
	}
	payouts := []map[string]any{}
	if rows, err := a.DB.Query(ctx, `SELECT id, total_cents, count, note, paid_at FROM referrer_payouts WHERE referrer_id = $1 ORDER BY paid_at DESC, id DESC LIMIT 100`, id); err == nil {
		for rows.Next() {
			var pid int64
			var total, n int
			var note string
			var at time.Time
			if rows.Scan(&pid, &total, &n, &note, &at) == nil {
				payouts = append(payouts, map[string]any{"id": pid, "total_cents": total, "count": n, "note": note, "paid_at": at})
			}
		}
		rows.Close()
	}
	businesses := []map[string]any{}
	if rows, err := a.DB.Query(ctx, `SELECT id, name FROM businesses WHERE referrer_id = $1 ORDER BY name`, id); err == nil {
		for rows.Next() {
			var bid int64
			var name string
			if rows.Scan(&bid, &name) == nil {
				businesses = append(businesses, map[string]any{"id": bid, "name": name})
			}
		}
		rows.Close()
	}
	writeJSON(w, http.StatusOK, map[string]any{"referrer": x, "commissions": comms, "payouts": payouts, "businesses": businesses, "ladder": commissionLadder})
}

// platformPayReferrer liquida todo lo pendiente del vendedor en un solo pago.
func (a *API) platformPayReferrer(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p := auth.FromContext(r.Context())
	var req struct {
		Note string `json:"note"`
	}
	decode(w, r, &req)
	note := strings.TrimSpace(req.Note)
	if utf8.RuneCountInString(note) > 200 {
		writeErr(w, http.StatusBadRequest, "la nota es muy larga")
		return
	}
	ctx := r.Context()
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		serverErr(w)
		return
	}
	defer tx.Rollback(ctx)
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT true FROM referrers WHERE id = $1 FOR UPDATE`, id).Scan(&exists); err != nil {
		notFound(w)
		return
	}
	var total, n int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(commission_cents), 0), count(*) FROM commissions WHERE referrer_id = $1 AND status = 'pending'`, id).Scan(&total, &n); err != nil {
		serverErr(w)
		return
	}
	if n == 0 || total <= 0 {
		writeErr(w, http.StatusConflict, "no hay comisiones pendientes por pagar")
		return
	}
	var payID int64
	if err := tx.QueryRow(ctx, `INSERT INTO referrer_payouts (referrer_id, total_cents, count, note, paid_by) VALUES ($1, $2, $3, $4, $5) RETURNING id`, id, total, n, note, p.UserID).Scan(&payID); err != nil {
		serverErr(w)
		return
	}
	if _, err := tx.Exec(ctx, `UPDATE commissions SET status = 'paid', payout_id = $2 WHERE referrer_id = $1 AND status = 'pending'`, id, payID); err != nil {
		serverErr(w)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverErr(w)
		return
	}
	a.logActivity(ctx, p.UserID, 0, "referrer_payout", map[string]any{"referrer_id": id, "total_cents": total, "count": n})
	writeJSON(w, http.StatusCreated, map[string]any{"id": payID, "total_cents": total, "count": n})
}

// platformVoidCommission anula una comisión pendiente (por ejemplo, tras un reembolso). Una ya pagada no se anula.
func (a *API) platformVoidCommission(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	decode(w, r, &req)
	reason := strings.TrimSpace(req.Reason)
	if utf8.RuneCountInString(reason) > 200 {
		writeErr(w, http.StatusBadRequest, "el motivo es muy largo")
		return
	}
	var status string
	if err := a.DB.QueryRow(r.Context(), `SELECT status FROM commissions WHERE id = $1`, id).Scan(&status); err != nil {
		notFound(w)
		return
	}
	switch status {
	case "paid":
		writeErr(w, http.StatusConflict, "esa comisión ya se pagó; no se puede anular")
		return
	case "void":
		writeJSON(w, http.StatusOK, map[string]any{"status": "void"})
		return
	}
	if _, err := a.DB.Exec(r.Context(), `UPDATE commissions SET status = 'void', void_reason = $2 WHERE id = $1 AND status = 'pending'`, id, reason); err != nil {
		serverErr(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "void"})
}

// platformSetBusinessReferrer asigna (o quita, con referrer_id nulo) el vendedor de un negocio. Solo cobros futuros.
func (a *API) platformSetBusinessReferrer(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		ReferrerID *int64 `json:"referrer_id"`
	}
	if !decode(w, r, &req) {
		writeErr(w, http.StatusBadRequest, "solicitud inválida")
		return
	}
	if req.ReferrerID != nil {
		var ok bool
		if a.DB.QueryRow(r.Context(), `SELECT true FROM referrers WHERE id = $1`, *req.ReferrerID).Scan(&ok) != nil {
			writeErr(w, http.StatusNotFound, "vendedor no encontrado")
			return
		}
	}
	tag, err := a.DB.Exec(r.Context(), `UPDATE businesses SET referrer_id = $2 WHERE id = $1`, id, req.ReferrerID)
	if err != nil {
		serverErr(w)
		return
	}
	if tag.RowsAffected() == 0 {
		notFound(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
