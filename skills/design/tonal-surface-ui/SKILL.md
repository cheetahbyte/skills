---
name: tonal-surface-ui
description: Design and style web interfaces—websites, docs, apps, tools, and dashboards—using Tonal Surface Minimalism: quiet warm-neutral surfaces, ink-contrast hierarchy, hairline elevation, tactile controls, and fluid interruptible motion.
---

Design philosophy and visual grammar for **Tonal Surface Minimalism**—a calm, high-craft aesthetic that adapts cleanly across personal sites, marketing pages, web apps, tools, and dashboards. Express every decision in the project's existing styling system rather than copying hardcoded classes verbatim.

## 1. Surfaces & Structure (Match the Medium)

Choose containment to match what the user is doing, while keeping visual weight whisper-quiet everywhere.

- **Paper & warm obsidian**: Light mode rests on soft off-white (`#fafafa` canvas, pure white elevated surfaces) with deep ink (`#111`) and calm muted ink (`#707070`). Dark mode mirrors this on deep warm obsidian (a faint warm tint rather than cold pure black) with soft off-white ink and quiet muted ink. Follow `prefers-color-scheme` unless the product requires an explicit toggle.
- **Adapt containment to the medium**:
  - *Reading & editorial surfaces* (personal sites, essays, docs): let content breathe directly on the canvas, separated by generous whitespace and `1px` hairline rules.
  - *Tools, apps & dashboards*: group distinct functional modules inside quiet, low-contrast tonal surfaces (`bg-card`) rather than heavy boxes—keep the tonal lift from canvas to card small, and define edges with a delicate `1px` low-opacity ring plus a whisper-thin top-edge inner highlight (`inset 0 1px 0`) in dark mode.
- **Unify before splitting**: Group peer items inside one surface divided by `1px` hairlines before reaching for separate floating cards.

## 2. Ink & Typography as Hierarchy

Build hierarchy through ink contrast, scale, weight, and tracking—not through decorative boxes, filled pills, or heavy borders.

- **Muted ground, primary ink highlights**: Set surrounding metadata, labels, and secondary prose in muted ink so key entities, links, and primary figures stand out naturally in primary ink at medium weight (`500`).
- **Medium weight, tight tracking**: Large headlines and hero figures feel sharper at medium weight with tight negative tracking (`-0.03em` to `-0.04em`) than at heavy bold.
- **Quiet headers**: Keep titles understated and pair them with muted inline context (`Title / Context` or `Title · Meta`) rather than stacking redundant subtitle rows.
- **Restrained labels**: Prefer quiet sentence-case column headers and calm muted labels over shaded header strips or loud banners.
- **Precision details**: Apply font antialiasing and `font-synthesis: none` on the root, `text-wrap: balance` on headings, and `tabular-nums` on every number that aligns vertically or updates dynamically.

## 3. Color Restraint

Keep chrome strictly achromatic so typography, data, and state carry the eye.

- **Neutral chrome**: Navigation, tracks, cards, borders, and secondary controls stay neutral.
- **Earned color**: Reserve saturated color strictly for semantic states (positive, warning, destructive), data series, or a single primary call to action.
- **Calibrated dark semantics**: Soften and slightly desaturate semantic greens, reds, and accents on dark surfaces so they read cleanly without glowing neon.

## 4. Structural Uniformity & Alignment

The eye reads polish from consistency across siblings and invisible alignment down the page.

- **Identical sibling grammar**: Peer cells (metric tiles, pricing columns, list rows, nav controls) follow the exact same vertical order and control height. Never float a delta top-right in one cell while placing it below the value in its neighbors.
- **Aligned columns**: When structured tables or lists stack vertically, share primary column widths so numbers align straight down the page.
- **No pill soup**: Use plain colored text for inline deltas and status text, and delicate hairline-outlined micro-tags (or plain muted text) for secondary labels. Avoid wrapping every piece of metadata in filled pills.
- **Cut redundant chrome**: Keep table headers transparent (no shaded header bands), drop decorative icons that add no scannability, and replace redundant filter echoes inside sections with one genuinely useful stat (such as a peak or total).

## 5. Tactile Controls & Affordances

Interactive elements stay quiet at rest and feel crisp on hover, focus, and press.

- **Equal bar rhythm**: Align controls sharing a horizontal bar (segmented controls, icon buttons, avatars, inputs) to one consistent height.
- **Concentric geometry**: Derive nested radii mathematically (`outer radius = inner radius + padding`) so corners never look pinched.
- **Recessed tracks, raised thumbs**: Seat segmented controls in a softly recessed neutral track with a crisp elevated active thumb.
- **Crisp interaction states**: Fast `120–150ms` ink transitions, whisper-light hover fills (`2–4%` foreground tint), `scale(0.96)` tactile press feedback, `1px` pure black/white inset outlines on photos/avatars, and an immediate `2px` `:focus-visible` outline with generous offset.

## 6. Fluid, Interruptible Motion

Motion should feel continuous and calm—never abrupt or theatrical.

- **Explicit CSS transitions**: Animate specific properties (`transform`, `width`, `opacity`, `grid-template-rows`) with a crisp deceleration curve (`cubic-bezier(0.23, 1, 0.32, 1)`). Never use `transition: all`.
- **Gentle page entrance**: On initial load where hierarchy benefits, reveal top-level semantic blocks with a subtle `rise-in` (`opacity: 0; translateY(8px)` over `500–560ms`, staggered by `~70ms`), degrading cleanly to a short opacity fade under `prefers-reduced-motion: reduce`.
- **Interruptible state morphing**: Glide active segmented thumbs via measured position and width (`ResizeObserver`-aware, skipping initial-load slide). Collapse and expand conditional sections smoothly via `grid-template-rows` (`0fr` ↔ `1fr`) + `opacity`, holding the outgoing snapshot during exit so neighboring sections glide into place instead of jumping. Keep `1px` inner padding inside `overflow: hidden` wrappers so hairline rings never clip.
- **Continuous data updates**: Keep previous data visible while new data loads so figures roll and visual elements morph smoothly instead of flashing blank skeletons.

## 7. Data Visualization (When Applicable)

When a surface includes charts or dense tables, apply the same restraint:

- **Delicate structure**: Keep horizontal dashed reference lines visible yet subtle (`var(--border)`) with a solid zero baseline, and align the plot flush with the card's left content edge (e.g., right-aligned Y-axis).
- **Depth over flat blocks**: Use subtle vertical gradients on bars or areas instead of flat matte fills, with soft top corner rounding.
- **Consistent indicators**: Use one indicator shape (e.g., small circular dots) everywhere—legends, tooltips, and tables.
- **Quiet focus on hover**: Dim inactive series or columns smoothly (`150ms`), show a compact translucent (`backdrop-blur`) tooltip with a clear total header, and keep hover state decoupled from data-entry animations.

## Craft Check

Before finishing any interface built with this style, verify in both light and dark modes:

1. **Subtraction pass**: Remove any shaded header band, filled pill, redundant label, or heavy border where spacing or a `1px` hairline does the job cleaner.
2. **Surface & ink pass**: Confirm paper-soft light / warm obsidian dark tones, small canvas-to-surface elevation step, muted-ground vs. primary-ink highlights, and calm semantic contrast.
3. **Alignment pass**: Confirm equal control heights, concentric radii, identical sibling grammar, `tabular-nums`, and crisp `:focus-visible` outlines.
4. **Motion pass**: Confirm gentle `rise-in` (respecting `prefers-reduced-motion`), gliding indicators, smooth conditional collapse without clipped rings or jumps, and zero animation glitches on hover or resize.
