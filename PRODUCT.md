# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack
SvelteKit 2 / Svelte 5 SPA (adapter-static) with plain CSS tokens in `Frontend/src/app.css`; Go API; PostgreSQL. Existing codebase: keep the stack.

## Users
Whole team of small and mid-size beauty businesses in Mexico (barberías, estéticas, uñas, pestañas y cejas, spas), on a mix of phones, tablets and desktops:
reception and cashier at the counter (standing, in a hurry, interrupted by clients), stylists checking their day and commissions between clients,
and the owner reviewing sales and settings. The owner is the buyer. A second audience is the end client, who books and manages an appointment from a phone, with no account.
The platform owner (a separate role) approves businesses and manages plans in a distinct panel.

## Product Purpose
Multi-business SaaS for appointment booking plus point of sale: agenda, online booking with deposits, cash register, inventory, commissions, packages,
loyalty card, waitlist, reminders (email/WhatsApp), client messaging and privacy tooling. Success: a non-technical owner runs the
whole day from one place and clients stop no-showing.

## Positioning
Built for Mexico and for small and mid-size businesses: MXN pricing, Mercado Pago, WhatsApp, LFPDPPP privacy, simple enough to learn without training;
all-in-one (agenda + cash + inventory + deposits) instead of separate tools.

## Operating Context
- Next use: demos to shop owners (prospective clients). The path that must hold up is Inicio, agenda, checkout and the booking page their client sees.
- Counter work: standing, interrupted, bright shop light by day and dim light at night; phones between clients.
- What it replaces: WhatsApp chats, a paper notebook, a calculator and an end-of-day cash count.

## Capabilities and Constraints
- Plans come from `GET /api/plans` (source: `Backend/go/internal/api/plans.go`; the platform can edit them). Never hardcode prices as the source.
- Individual and Básico have no POS: no checkout, cash, inventory, commissions, packages, loyalty or reports. Crecimiento and Pro do. Several branches is Pro only.
- 14-day free trial, no card. The year charges 10 months.
- Deposits by bank transfer: only the owner confirms the receipt. Mercado Pago deposits confirm on their own.
- Real Mercado Pago charges, email and WhatsApp delivery are not proven in production yet. Do not claim results from them.
- The landing opens with «Todo en orden» (`Orden.svelte`), chosen by the owner to replace the video hero (`Recorrido.svelte`, kept in the repo but unused).
- Two themes are required across the product: light and dark. Today the panel only ships light (`theme.svelte.js` forces it); dark is pending.

## Brand Commitments
- Name: Barbella. Mark chosen by the owner: a calendar sheet with a mustache cut out (`Frontend/src/lib/Logo.svelte`).
- Voice confirmed by the owner: warm, artisanal, accessible premium; close and with character, not corporate or cold. Spanish (es-MX), «tú».
- The owner rejected the wine-and-pink-on-neutral-gray palette and, before it, flat beige. They tried «Turquesa» and then «Verde botella», dropped because it "looks like Excel". Current palette since 2026-12-26: navy #13234b as the main color with sky blue #a9d6ff for active items and actions, light and dark. Copy must sound professional: no jokes or cute slogans.
- The owner approved: real photography, and the two-row photo gallery that moves with scroll.
- Footer keeps «Un producto de Hyperion Software» linking to hyperionmkt.com.

## Evidence on Hand
- No business uses Barbella yet. There are no testimonials, client logos, usage numbers or case studies: never invent or imply them.
- Demo business «Barbería Ébano» with about six weeks of seeded data (local database only). Label it as an example wherever it appears.
- Licensed Unsplash photos with credits in `Frontend/static/img/giros` and `Frontend/static/img/galeria`.

## Product Principles
1. The next thing to do is always visible: who is next, who has not paid, what is waiting.
2. Nobody needs training: words from the counter, not from software.
3. One tap less at the counter beats one more option.
4. The client's money and data are never ambiguous: amounts, states and who confirmed what are explicit.
5. Show the product as it is; claim nothing it has not proven.

## Accessibility & Inclusion
Spanish (es-MX) only. Counter use implies large touch targets and fast scanning; keep WCAG AA contrast in both themes. Respect reduced motion.
