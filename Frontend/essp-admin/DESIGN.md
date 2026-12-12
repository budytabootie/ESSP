# ESSP Admin Console — Design Direction

The source of truth for visual decisions in `Frontend/essp-admin`. Written after the
antislop audit on 2026-12-12; before that, this direction existed only in conversation.

**Dial: ENERGY 1 / RHYTHM 1 / MOTION 1.**

Reading this as: an internal B2B admin console for platform operators, in a restrained
neutral-plus-one-accent visual language.

## Why these dials

An operator opens this console to answer a specific question and then leaves. Density and
predictability beat personality; a screen that surprises someone at 3am is a defect. RHYTHM 1
means uniform composition is deliberate: every list page is a header, a filter toolbar, a
table, a footer. MOTION 1 means hover and open/close transitions only, nothing that moves on
its own.

## Color

| Role | Light | Dark | Reason |
|---|---|---|---|
| Background | `oklch(0.991 0.003 265)` | `oklch(0.165 0.012 265)` | Cool-tinted neutrals, not pure grey; large surfaces read as air rather than concrete. |
| Card | `oklch(1 0 0)` | `oklch(0.213 0.014 265)` | Cards lift off the page by lightness alone, so borders can stay quiet. |
| Primary | `oklch(0.5 0.1 195)` | `oklch(0.65 0.095 193)` | Deep teal. Low chroma keeps it professional; hue 195 sits between the `success` (158) and `info` (250) status hues without colliding with either. |
| Destructive | `oklch(0.58 0.21 27)` | `oklch(0.7 0.19 25)` | Reserved for irreversible actions. Nothing else in the palette uses this hue. |

Status colors are a separate, deliberately tuned set (`--badge-*`), because a status pill is
text on a tint and needs its own contrast budget: 4.78:1 to 8.93:1 across both themes.

**Palette cap:** one accent (teal), neutrals, and four status hues. The accent appears on
primary buttons, the active nav row, focus rings, and chart series 1. Nowhere else.

## Typography

Geist for UI, Geist Mono for machine values (IDs, slugs, prefixes, JSON). The split is
functional: monospace marks a value the user copies or compares character by character, never
aesthetic "terminal" flavor.

Sizes are fixed rather than fluid. An admin console is used at a desk, and a table row that
reflows its type is harder to scan, not easier.

## Shape

Radius family `0.625rem` with `rounded-md` for controls, `rounded-lg` for inputs and menu items,
`rounded-xl` for cards and dialogs. The variation marks role: the bigger the surface, the softer
the corner. No element is a pill.

Shadow is used exactly once as elevation: dialogs and popovers. Cards use a 1px border instead,
so the page keeps a flat ground plane.

## Composition

Every list page: `PageHeader` (title, one-line description, primary action) then `DataTableCard`
(optional toolbar, table, optional footer). Uniform by design, per RHYTHM 1.

The dashboard is the one page allowed a different shape: stat row, then the recent-transactions
table. Its open weakness is documented in the audit as finding 10: it still does not answer
"what is broken right now", which is the operator's actual question.

## Icons

Lucide, chosen per concept rather than per aesthetics: `Server` for environments, `Webhook` for
endpoints, `Layers` for scenarios, `ShieldCheck` for administrators, `KeyRound` for API keys.
Icons carry no meaning the adjacent label does not already state; they are scanning anchors,
not decoration.

## Motion

Only two motions exist: 100ms menu/dialog transitions and `animate-pulse` skeletons. Both stop
under `prefers-reduced-motion: reduce`.

## Rules that follow from this direction

1. New colors go into `globals.css` as tokens for both themes, never as literal values in components.
2. A status needs a `--badge-*` pair, not a reuse of `--success` on a tint.
3. Irreversible actions use `ConfirmDialog`, name the record, and state the consequence.
4. Every data view ships loading, empty, and error states, each naming its cause.
5. If a new pattern needs more energy than ENERGY 1 allows, raise the dial here first, in writing,
   before building it.