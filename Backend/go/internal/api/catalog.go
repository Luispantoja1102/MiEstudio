package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"miestudio/backend-go/internal/auth"
)

// Página pública con catálogo: productos con foto y precio, y un botón para agendar. Es de los planes que la incluyen
// (Crecimiento y Pro) y el negocio la enciende en Ajustes. Solo se publica lo que el negocio marcó como visible.

var errPlanCatalog = &httpFail{403, "Tu plan no incluye la página pública con catálogo. Cambia a Crecimiento o Pro para usarla.", "plan_feature"}

const catalogIntroMax = 300

type catalogSettings struct {
	Enabled      bool   `json:"enabled"`
	ShowProducts bool   `json:"show_products"`
	ShowTeam     bool   `json:"show_team"`
	Intro        string `json:"intro"`
}

func loadCatalogSettings(ctx context.Context, q queryer, bizID int64) (catalogSettings, error) {
	s := catalogSettings{ShowProducts: true}
	err := q.QueryRow(ctx, `SELECT enabled, show_products, show_team, intro FROM catalog_settings WHERE business_id = $1`, bizID).Scan(&s.Enabled, &s.ShowProducts, &s.ShowTeam, &s.Intro)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, nil
	}
	return s, err
}

func (a *API) getCatalog(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	ctx := r.Context()
	if !a.planOf(ctx, a.DB, p.BusinessID).Catalog {
		writeFail(w, errPlanCatalog)
		return
	}
	s, err := loadCatalogSettings(ctx, a.DB, p.BusinessID)
	if err != nil {
		serverErr(w)
		return
	}
	var slug string
	var visible, team int
	var booking bool
	if err := a.DB.QueryRow(ctx,
		`SELECT b.slug, (SELECT count(*) FROM products WHERE business_id = b.id AND active AND public),
		        (SELECT count(*) FROM users u WHERE u.business_id = b.id AND u.active AND u.bookable AND EXISTS (SELECT 1 FROM media m WHERE m.business_id = b.id AND m.kind = 'work' AND m.owner_id = u.id)),
		        COALESCE((SELECT enabled FROM booking_settings WHERE business_id = b.id), false)
		 FROM businesses b WHERE b.id = $1`, p.BusinessID).Scan(&slug, &visible, &team, &booking); err != nil {
		serverErr(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled": s.Enabled, "show_products": s.ShowProducts, "show_team": s.ShowTeam, "intro": s.Intro,
		"path": "/catalogo/" + slug, "visible_products": visible, "team_visible": team, "booking_enabled": booking,
	})
}

func (a *API) putCatalog(w http.ResponseWriter, r *http.Request) {
	p := auth.FromContext(r.Context())
	ctx := r.Context()
	if !a.planOf(ctx, a.DB, p.BusinessID).Catalog {
		writeFail(w, errPlanCatalog)
		return
	}
	var req struct {
		Enabled      bool   `json:"enabled"`
		ShowProducts *bool  `json:"show_products"`
		ShowTeam     bool   `json:"show_team"`
		Intro        string `json:"intro"`
	}
	if !decode(w, r, &req) {
		writeErr(w, http.StatusBadRequest, "solicitud inválida")
		return
	}
	req.Intro = strings.TrimSpace(req.Intro)
	if utf8.RuneCountInString(req.Intro) > catalogIntroMax {
		writeErr(w, http.StatusBadRequest, "el texto de presentación pasa de 300 caracteres")
		return
	}
	show := true
	if req.ShowProducts != nil {
		show = *req.ShowProducts
	}
	if _, err := a.DB.Exec(ctx,
		`INSERT INTO catalog_settings (business_id, enabled, show_products, show_team, intro, updated_at) VALUES ($1, $2, $3, $4, $5, now())
		 ON CONFLICT (business_id) DO UPDATE SET enabled = EXCLUDED.enabled, show_products = EXCLUDED.show_products, show_team = EXCLUDED.show_team, intro = EXCLUDED.intro, updated_at = now()`,
		p.BusinessID, req.Enabled, show, req.ShowTeam, req.Intro); err != nil {
		serverErr(w)
		return
	}
	a.logActivity(ctx, p.UserID, p.BusinessID, "catalog_changed", map[string]any{"enabled": req.Enabled, "show_products": show, "show_team": req.ShowTeam})
	w.WriteHeader(http.StatusNoContent)
}

type pubCatalog struct {
	ID         int64
	Name, Kind string
	catalogSettings
}

// publicCatalogBusiness busca el negocio de una dirección pública que tiene el catálogo encendido, en uso y con un plan que lo incluye.
func (a *API) publicCatalogBusiness(ctx context.Context, slug string) (*pubCatalog, error) {
	if slug == "" || len(slug) > 100 {
		return nil, nil
	}
	b := &pubCatalog{}
	err := a.DB.QueryRow(ctx,
		`SELECT b.id, b.name, b.kind, cs.enabled, cs.show_products, cs.show_team, cs.intro FROM businesses b
		 JOIN catalog_settings cs ON cs.business_id = b.id
		 WHERE b.slug = $1 AND `+usableSQL("b.", "$2")+` AND cs.enabled`, slug, a.now()).Scan(&b.ID, &b.Name, &b.Kind, &b.Enabled, &b.ShowProducts, &b.ShowTeam, &b.Intro)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !a.planOf(ctx, a.DB, b.ID).Catalog {
		return nil, nil
	}
	return b, nil
}

type publicPerson struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Works       []string `json:"works"`
	BookingPath string   `json:"booking_path,omitempty"`
}

type publicProduct struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	PriceCents int     `json:"price_cents"`
	InStock    bool    `json:"in_stock"`
	Photo      *string `json:"photo"`
}

func (a *API) publicCatalog(w http.ResponseWriter, r *http.Request) {
	if !a.allow(w, "pub-catalog:"+clientIP(r), 120, time.Minute) {
		return
	}
	ctx := r.Context()
	slug := r.PathValue("slug")
	b, err := a.publicCatalogBusiness(ctx, slug)
	if err != nil {
		serverErr(w)
		return
	}
	if b == nil {
		notFound(w)
		return
	}
	booking, err := loadBookingSettings(ctx, a.DB, b.ID)
	if err != nil {
		serverErr(w)
		return
	}
	products := []publicProduct{}
	if b.ShowProducts {
		rows, err := a.DB.Query(ctx, `SELECT id, name, price_cents, stock > 0, photo_id FROM products WHERE business_id = $1 AND active AND public ORDER BY name`, b.ID)
		if err != nil {
			serverErr(w)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var x publicProduct
			var photo *int64
			if err := rows.Scan(&x.ID, &x.Name, &x.PriceCents, &x.InStock, &photo); err != nil {
				serverErr(w)
				return
			}
			if photo != nil {
				u := "/api/public/" + slug + "/media/" + itoa(*photo)
				x.Photo = &u
			}
			products = append(products, x)
		}
	}
	team := []publicPerson{}
	if b.ShowTeam {
		team, err = a.publicTeam(ctx, b.ID, slug, booking.Enabled)
		if err != nil {
			serverErr(w)
			return
		}
	}
	bookingOut := map[string]any{"enabled": booking.Enabled}
	if booking.Enabled {
		bookingOut["path"] = "/reservar/" + slug
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"business": map[string]any{"name": b.Name, "kind": b.Kind},
		"intro":    b.Intro, "products": products, "team": team, "booking": bookingOut, "theme": booking.PublicTheme,
	})
}

// publicCatalogMedia entrega la foto de un producto publicado. Las fotos de lo que no se publica no salen por aquí.
func (a *API) publicCatalogMedia(w http.ResponseWriter, r *http.Request) {
	if !a.allow(w, "pub-media:"+clientIP(r), 600, time.Minute) {
		return
	}
	ctx := r.Context()
	b, err := a.publicCatalogBusiness(ctx, r.PathValue("slug"))
	if err != nil {
		serverErr(w)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if b == nil {
		notFound(w)
		return
	}
	// las fotos de productos publicados y las de trabajos de quienes atienden y el negocio decidió mostrar
	queries := []struct {
		on  bool
		sql string
	}{
		{b.ShowProducts, `SELECT m.content_type, m.data FROM media m JOIN products p ON p.photo_id = m.id
		 WHERE m.id = $1 AND m.business_id = $2 AND m.kind = 'product' AND p.business_id = $2 AND p.active AND p.public`},
		{b.ShowTeam, `SELECT m.content_type, m.data FROM media m JOIN users u ON u.id = m.owner_id
		 WHERE m.id = $1 AND m.business_id = $2 AND m.kind = 'work' AND u.business_id = $2 AND u.active AND u.bookable`},
	}
	for _, q := range queries {
		if !q.on {
			continue
		}
		var ctype string
		var data []byte
		err := a.DB.QueryRow(ctx, q.sql, id, b.ID).Scan(&ctype, &data)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			serverErr(w)
			return
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=3600") // una hora: si el negocio deja de publicarla, no se queda para siempre en cachés
		w.Write(data)
		return
	}
	notFound(w)
}

// publicTeam: quienes atienden, están activos y tienen al menos una foto de trabajo, con sus fotos.
func (a *API) publicTeam(ctx context.Context, bizID int64, slug string, booking bool) ([]publicPerson, error) {
	rows, err := a.DB.Query(ctx,
		`SELECT u.id, u.name FROM users u WHERE u.business_id = $1 AND u.active AND u.bookable
		   AND EXISTS (SELECT 1 FROM media m WHERE m.business_id = $1 AND m.kind = 'work' AND m.owner_id = u.id) ORDER BY u.name, u.id`, bizID)
	if err != nil {
		return nil, err
	}
	people := []publicPerson{}
	byID := map[int64]int{}
	for rows.Next() {
		var x publicPerson
		if err := rows.Scan(&x.ID, &x.Name); err != nil {
			rows.Close()
			return nil, err
		}
		x.Works = []string{}
		if booking {
			x.BookingPath = "/reservar/" + slug + "?persona=" + itoa(x.ID)
		}
		byID[x.ID] = len(people)
		people = append(people, x)
	}
	rows.Close()
	wrows, err := a.DB.Query(ctx, `SELECT id, owner_id FROM media WHERE business_id = $1 AND kind = 'work' ORDER BY created_at, id`, bizID)
	if err != nil {
		return nil, err
	}
	defer wrows.Close()
	for wrows.Next() {
		var id, owner int64
		if err := wrows.Scan(&id, &owner); err != nil {
			return nil, err
		}
		if i, ok := byID[owner]; ok {
			people[i].Works = append(people[i].Works, "/api/public/"+slug+"/media/"+itoa(id))
		}
	}
	return people, wrows.Err()
}
