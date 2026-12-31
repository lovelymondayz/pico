# DESIGN.md: Pico

Inherits the fleet design system (`/root/hermes/meta/DESIGN.md`). This file records the project's identity and overrides.

## Identity (2026-12-31)

- **Subject:** the photos of one event, taken by all its guests, laid out to choose from.
- **Signature:** the contact sheet (`src/components/ContactSheet.tsx`). Numbered frames on dark film; number 1 is the first photo of the event. A guest's own photos get a grease-pencil circle and the word "yours". The start page explains Pico in four frames, and the event list shows each event's photo count on film.
- **Mark:** four frames, the last one circled (`src/components/Mark.tsx`, `public/favicon.svg`; `favicon.png` is the same mark at 180 px).
- **Type:** Inter variable, self-hosted in `public/fonts` (OFL). Weights 400 and 600.
- **Phone first:** guests scan a code at a party. Three frames per row at 360 px, and "Add photos" stays at the bottom of the screen.
- **Voice:** plain and short, says what happens next. New photos appear after a reload, so do not promise a live gallery.

## Token overrides

| Token | Value |
|---|---|
| `primary` | `#B8410F` safelight orange |
| `primary-hover` | `#9C360B` |
| `primary-active` | `#7F2C09` |
| `primary-subtle` | `#FCF3EE` |
| `film` | `#1F1A17`, the base of the contact sheet and the photo viewer |
| `film-frame` | `#3A322D`, an empty frame on film |
| `film-mark` | `#F2A071`, frame numbers and pencil marks on film |
| `success-strong`, `warning-strong`, `danger-strong` | `#15803D`, `#B45309`, `#B91C1C`: status colours as text. The fleet status colours fail AA as text |
| `text-headline` | 3rem / 3.25rem: the start page headline and an event's name, from `md` up |

Film is a surface for photos, not a dark mode. Forms, lists and text stay on the light surfaces.

## Contrast (computed)

| Pair | Ratio |
|---|---|
| white on primary | 5.52:1 |
| white on primary-hover | 7.13:1 |
| primary on primary-subtle | 5.05:1 |
| primary on bg | 5.28:1 |
| film-mark on film | 8.24:1 |
| film-mark on film-frame | 6.00:1 |
| white on film | 17.24:1 |
| text-muted on bg | 4.55:1 |
| danger-strong on danger-subtle | 5.91:1 |
| success-strong on success-subtle | 4.79:1 |

`text-subtle` is not used for text.

## Motion

Colour changes of 120ms and loading skeletons, nothing else. Reduced motion turns them off.
