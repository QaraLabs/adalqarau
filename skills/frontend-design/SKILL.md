---
name: frontend-design
description: Use when refining DACA frontend layout and visual direction. Prioritize restrained, container-based layouts, minimal branding, lower corner radii, no decorative gradients, and shell patterns close to shadcn dashboard-01.
---

# Frontend Design

Use this skill for DACA frontend visual work.

## Defaults

- Start from structure, not decoration.
- Prefer the shell proportions and spacing from `dashboard-01`.
- Keep public and auth pages inside clear containers.
- Treat branding as supporting detail, not the layout itself.

## Layout Rules

- Prefer one strong container over full-width sections.
- For auth pages, use a clean sidebar + inset shell close to `dashboard-01`.
- Header should read like a site header inside the inset, not a separate floating card.
- Avoid stacking decorative cards inside other decorative cards.
- Summary content should usually be a compact top row, not a giant hero plus side stats.

## Visual Rules

- Corner radius must stay restrained. Default to `rounded-lg` and `rounded-xl`; do not drift into oversized rounded shells unless the page explicitly needs it.
- Avoid glossy, glassy, blurred surfaces.
- Avoid thin uppercase labels unless the design already uses them intentionally.
- Avoid loud gradients, radial backgrounds, teal/cyan glows, and “AI redesign” hero treatments.
- Logo, account row, and nav anchors should not be wrapped in ornamental cards.

## Branding Rules

- Do not invent new branding language without being asked.
- Do not rename workspace areas or add English labels like `Analyst Workspace`.
- Keep product identity simple: logo, product name, short descriptor.

## Shared UI Guidance

- Re-check shared `ui/*` components before route-level restyling.
- If the interface feels too round or too soft, fix `button`, `card`, `sidebar`, and shell spacing first.
- Use shadcn upstream as a structural reference, but do not blindly copy its radii or decorative styles.

## Reference Material

- `junk/dashboard-01-reference/dashboard-01.json` stores the raw shadcn `dashboard-01` block reference for comparison.

