# POS Device Bridge design system

Generated from the `ui-ux-pro-max` desktop guidance and adapted to the official brand palette. The optional Python search was unavailable, so this source of truth uses the skill's verified quick-reference rules.

## Direction

- Product: operational Windows desktop utility for cashiers, installers, and support staff.
- Style: modern forest-green operational dashboard inspired by the supplied reference; soft gray canvas, white cards, restrained shadows, generous rounded corners, and high information clarity.
- Layout: full-bleed desktop shell with no decorative outer border, one compact 74 px icon rail, one slim branded header, responsive aligned card grids, 42–44 px controls, an 8 px spacing rhythm, and no duplicate navigation strip.
- Typography: Segoe UI Variable / Segoe UI, 13–15 px body text, 30–42 px page titles, strong numeric hierarchy, and tabular figures for diagnostics.
- Icons: one consistent rounded outline SVG family; never emoji. Use the supplied forest mark as the application, browser, and Windows notification-area icon.
- Motion: subtle 120–200 ms feedback for hover, press, toast, and loading states; respect reduced-motion and never animate layout dimensions.

## Brand tokens

| Token | Value | Use |
|---|---:|---|
| brand-primary | `#098B4A` | Primary actions, selected navigation indicator |
| brand-deep | `#056436` | Light-theme focus/pressed state |
| brand-mid | `#18A960` | Secondary and dark-theme accent |
| brand-soft | `#E6F5ED` | Status chips and icon backgrounds |

### Light — white + green

- canvas: `#E9E9E8`; surface: `#FFFFFF`
- elevated: `#F4F5F3`
- text: `#171717`; muted: `#555555`
- border: `#E8EBE8`; primary: `#098B4A`

### Dark — black + green

- background: `#000000`; surface: `#0A0A0A`; elevated: `#111111`
- text: `#FFFFFF`; muted: `#C8C8C8`
- border: `#333333`; primary: `#098B21`; focus: `#34B84C`

## Accessibility and performance

- Use explicit text alongside status color; maintain 4.5:1 text contrast and visible keyboard focus.
- Preserve Windows keyboard navigation and native semantics; no hover-only actions.
- Keep controls at least 40 px high with 8 px separation for POS touch displays where practical.
- Diagnostics refresh only while visible. Long lists must page or virtualize above 50 rows.
- Use system fonts, native controls, the supplied SVG logo when one is provided, and no animated or cached decorative media.

## Anti-patterns

No invented logo, blue/purple dark mode, wildcard CORS, infinite activity feeds, hidden destructive actions, duplicate long-running UI processes, background animation, excessive blur, large decorative media, or polling-based status dashboards.

