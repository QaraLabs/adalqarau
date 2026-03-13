# Frontend-Start Implementation Plan

## Purpose

`src/frontend-start` is the React/TanStack Start replacement for the legacy Vue frontend in `src/frontend`.

The goal is not route-count parity. The goal is behavior parity plus safer types, simpler maintenance, and a better long-term frontend foundation.

## Current Status

Route-level coverage is close to parity, but feature parity is not complete.

As of March 13, 2026:

- `frontend-start` lint and type-check are clean
- core route coverage exists for login, home, indicators, suspicious contracts, unloads, visualization, faq, account, admin, and maintenance
- recent bugs fixed in `frontend-start` show parity is still incomplete:
  - visualization was incorrectly admin-gated
  - visualization charts had protobuf field mismatches
  - navigation and route access rules were inconsistent
  - goszakup contract URLs used `/ru/contract/info/` (404) instead of `/ru/egzcontract/cpublic/show/` — fixed, shared utility at `src/shared/lib/goszakup.ts`

The previous “100% feature parity” claim was inaccurate and should not be used as planning truth.

## Comparison Summary

### Covered in both frontends

- authentication flow
- home/dashboard
- all major indicator pages
- company search
- suspicious contracts
- unloads and company reports
- admin page
- visualization page
- faq, account, maintenance, 404

### Where `frontend-start` is still behind `frontend`

1. Visualization behavior parity

- Vue visualization is split into specialized sections with richer controls and caching behavior.
- React visualization currently renders the main datasets, but it is still missing some of the more complete Vue interactions.
- Gaps to verify and implement:
  - current-year visibility toggle
  - section-level controls parity
  - legend/reset behaviors where Vue has them
  - normalization/log-scale and similar chart controls where they exist in Vue
  - lazy-loading/performance behavior for heavy sections

2. Type safety and API contract cleanup

- `frontend-start` still contains explicit `any` and unsafe casts outside the visualization work.
- High-priority cleanup targets:
  - `src/routes/_auth/admin.tsx`
  - `src/routes/_auth/indicators/company-search.tsx`
  - `src/routes/_auth/suspicious-contracts.tsx`
  - `src/routes/login.tsx`
  - `src/components/indicators/create-unload-button.tsx`
  - `src/components/indicators/indicator-layout.tsx`

3. Navigation and access-rule consistency

- Visualization recently had a mismatch between route access and visible navigation items.
- Similar consistency should be audited across:
  - sidebar
  - command palette
  - route guards
  - admin-only actions and pages

4. Analyst workflow polish

- Even where feature coverage exists, several pages still need deeper parity review against Vue:
  - suspicious contracts filter behavior and edge cases
  - unload/report polling behavior and UX polish
  - company search details and action flows
  - admin tables, dialogs, and pagination states

## Backend/API limitations currently blocking full parity

1. Suspicious contracts request shape

- Vue REST API supports `statusIds` and `faktTradeMethod` filters.
- `frontend-start` uses ConnectRPC, and the current proto request does not expose both fields in the same way.
- Full parity here may require backend/proto changes, not just frontend work.

2. Unloads polling strategy

- Vue uses more adaptive polling behavior.
- `frontend-start` still uses a simpler fixed-interval approach.

## Recommended Next Steps

1. Audit visualization section-by-section against `src/frontend/src/pages/visualization/ui/`
2. Remove remaining `any` usage in the highest-risk React routes and shared components
3. Audit route guards versus visible navigation across the app
4. Compare suspicious contracts behavior against Vue and document any proto blockers precisely
5. Compare unloads/company-report UX against Vue and bring polling/action behavior closer

## Rule for new work

- New frontend features should be implemented in `frontend-start` first.
- If work is done in `frontend`, mirror it in `frontend-start` unless explicitly out of scope.
- `frontend` remains the product reference; `frontend-start` is the priority implementation target.
