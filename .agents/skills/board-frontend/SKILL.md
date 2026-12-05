---
name: board-frontend
description: Project frontend overlay for Hyaku-meizan Board covering Inertia v3 + Vue 3 conventions and the Travel & Transit Visual Design Language. Use alongside the antfu `vue` skill (which remains the Vue 3 authority) for all frontend work under resources/js/, resources/css/, and resources/views/.
---

# Board Frontend Overlay (Inertia-Vue + Visual Design Language)

The adopted `vue` skill remains the authority for Vue 3 Composition API and `<script setup>` patterns. This overlay governs **Inertia-Vue integration** and the **visual look** of Hyaku-meizan Board.

> **Conflict rule:** If any component library, Tailwind preset, or example conflicts with this design language, **the language wins and the example is adapted**.

## 1. Visual Design Language (Non-Negotiable)
- **Palette only** (Travel & Transit tokens — never introduce ad-hoc hues):
  - `paper`: `#F6F2EA` (canvas/surface)
  - `ink`: `#1C2321` (primary text)
  - `pine`: `#2F4A3C` (primary brand / Good)
  - `moss`: `#71835C` (secondary / Good)
  - `vermillion`: `#D9481C` (accent / Poor / alert)
  - `sand`: `#E4DCC6` (borders / Mixed / muted surface)
  - `deep`: `#131C17` (high-contrast dark surface)
  - Status mapping: `Good` = `pine`/`moss`, `Poor` = `vermillion`, `Mixed` = `sand`/`ink`.
- **No gradients. At all.** No gradient text, no gradient buttons, no mesh backgrounds. Flat surfaces and 1px borders carry hierarchy.
- **No AI-slop furniture:** no glassmorphism (`backdrop-blur` cards), no glow shadows, no floating blurred blobs, no hero-with-CTA marketing layout.
- **Typography:**
  - Display / headings: `Fraunces` (`font-serif`)
  - UI / body: `Plus Jakarta Sans` (`font-sans`, with `Noto Sans JP` for Japanese peak names — never Inter-by-accident or default Tailwind stack)
  - Data / numbers / elevations / wind / temps: `IBM Plex Mono` (`font-mono tabular-nums`)
- **Imagery & icons:** No stock or AI-generated imagery; no emoji iconography. Use crisp inline SVG or the line-drawn Fuji mark if needed.

## 2. Inertia v3 + Vue 3 Conventions
- Pages live in `resources/js/pages/` (`.vue` SFCs with `<script setup lang="ts">`); shared components in `resources/js/components/`.
- Define typed `Props` interfaces matching the Go `inertia.Props` payload.
- Use `<Head :title="..." />` and `<Link>` from `@inertiajs/vue3`; use `useForm` for admin mutations so validation errors and processing state bind cleanly.
- Keep filtering/sorting/search over the 100 peaks instant and client-side in `Board.vue`.
- Every screen must have a matching `docs/screens/<screen>.md` documenting its Visual Design Language application.
