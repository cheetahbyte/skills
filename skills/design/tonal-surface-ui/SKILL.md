---
name: tonal-surface-ui
description: Design and style web interfaces—marketing pages, apps, tools, settings, and dashboards—using Tonal Surface Minimalism: quiet warm-neutral surfaces, machined hairline elevation, typographic hierarchy, color restraint, and interruptible morphing.
---

Design philosophy and visual grammar for **Tonal Surface Minimalism**—a calm, high-craft aesthetic that scales from marketing pages and docs to web apps, tools, and data dashboards. Express every decision in the project's existing styling system rather than copying hardcoded values verbatim.

## 1. Surfaces & Depth

Make surfaces feel machined and atmospheric rather than blocky.

- **Whisper-quiet elevation**: Keep the tonal step between canvas and elevated surface small. Large jumps in brightness make cards look pasted on; subtle lifts feel architectural.
- **Warm dark neutrals**: In dark mode, nudge neutral surfaces toward a faint warm obsidian tint rather than cold pure black and flat grey. Follow the system theme (`prefers-color-scheme`) unless the product requires an explicit switcher.
- **Hairline light over heavy shadows**: Define edges with a delicate `1px` low-opacity ring and, in dark mode, a faint top-edge inner highlight (`inset 0 1px 0`) that catches light like glass or anodized metal. Avoid heavy drop shadows except on floating popovers and tooltips.
- **Unify before boxing**: Group related items inside one surface divided by `1px` hairlines before splitting them into separate floating cards. Every container should earn its boundary.

## 2. Color Restraint

Keep chrome achromatic so content, hierarchy, and state carry the eye.

- **Neutral chrome**: Navigation, tracks, cards, borders, and secondary controls stay strictly neutral.
- **Earned color**: Reserve saturated hues for meaning—semantic states (success, warning, error), data series, or a single primary action.
- **Calibrated dark-mode semantics**: Desaturate and soften semantic greens, reds, and accents slightly on dark surfaces so they read cleanly without glowing neon.

## 3. Typography as Structure

Build hierarchy with scale, weight, tracking, and opacity—not with decorative boxes or loud labels.

- **Medium weight over heavy bold**: Large headlines and hero figures feel sharper at medium weight with tight negative tracking than at heavy bold.
- **Quiet headers**: Keep section and page titles understated. Pair primary titles with muted secondary context inline (`Title / Context` or `Title · Meta`) instead of stacking extra subtitle rows or wrapping context in pills.
- **Restrained labels**: Prefer quiet sentence-case column headers and muted labels over loud all-caps banners or shaded header strips.
- **Precision details**: Apply font antialiasing on the root, `text-wrap: balance` on headings, and `tabular-nums` on every number that aligns vertically or updates live.

## 4. Structural Uniformity & Restraint

The eye reads polish from consistency across siblings and invisible alignment down the page.

- **Identical sibling grammar**: Peer cells (metric tiles, pricing columns, feature cards, list rows) follow the exact same vertical order and alignment. Never float a badge in the top-right of one cell while placing the same kind of metadata at the bottom of its neighbors.
- **No pill soup**: Use plain colored text for inline deltas and status text, or whisper-thin hairline-outlined micro-tags for secondary metadata. Avoid wrapping every label or number in a filled pill.
- **Aligned columns**: When structured lists or tables stack vertically, align their primary columns so the eye can scan straight down the page.
- **Cut redundant chrome**: Remove shaded table header bands, redundant filter echoes (repeating a selected tab's label inside a card below it), and decorative icons that add no scannability.

## 5. Tactile Controls & Affordances

Interactive elements should feel physical, quiet at rest, and unmistakable on interaction.

- **Equal rhythm**: Match heights across controls sharing a horizontal bar (segmented controls, icon buttons, avatars, inputs).
- **Concentric geometry**: Derive nested radii mathematically (`outer radius = inner radius + padding`) so corners never look pinched.
- **Recessed tracks, raised thumbs**: Seat segmented controls and toggles inside a softly recessed track with a crisp elevated active thumb.
- **Subtle feedback**: Use whisper-light hover fills (`2–4%` foreground tint), `scale(0.96)` press feedback on buttons, and `1px` pure black/white inset outlines on photos and avatars so edges stay crisp on any surface.

## 6. Interruptible Morphing

State changes should feel continuous and calm, never abrupt or theatrical.

- **Explicit, interruptible CSS transitions**: Animate specific properties (`transform`, `width`, `opacity`, `grid-template-rows`) with a fast ease-out curve (`cubic-bezier(0.2, 0, 0, 1)`). Never use `transition: all`, and skip animations on initial page load.
- **Glide indicators**: Slide active tab/segment thumbs across options via measured position and width (tracking resize) rather than snapping selection.
- **Smooth layout collapse**: When conditional sections appear or disappear, transition height and opacity smoothly (`grid-template-rows` `0fr` ↔ `1fr`) while holding the outgoing content snapshot during exit so neighboring sections glide into place instead of jumping. Keep a `1px` inner padding inside `overflow: hidden` wrappers so hairline borders never clip.
- **Continuous data updates**: Keep previous view data visible while new data loads so numbers roll and visual elements morph cleanly instead of flashing blank skeletons.

## 7. Data Visualization (When Applicable)

When a surface includes charts, metrics, or dense tables, apply the same restraint:

- **Delicate structure**: Keep horizontal reference lines visible yet subtle (`1px` dashed border color) with a solid zero baseline. Align the plot cleanly with the card's left content edge (e.g., right-aligned Y-axis) so data feels anchored.
- **Depth over flat blocks**: Use subtle vertical gradients on bars or areas instead of flat matte fills, with soft top corner rounding.
- **Consistent indicators**: Use one indicator shape (e.g., small circular dots) everywhere—legends, tooltips, and tables.
- **Focus on hover**: Dim inactive series or columns gently on hover, show a compact translucent (`backdrop-blur`) tooltip with a clear total header, and ensure hover state never re-triggers data-entry animations.
- **Useful quiet metadata**: Pair a chart title with one genuinely helpful stat (peak, average, or delta) rather than restating the active time filter.

## Craft Check

Before finishing any interface built with this style, verify in both light and dark modes:

1. **Subtraction pass**: Remove any border, shaded header band, pill, or subtitle where spacing or a `1px` hairline does the job cleaner.
2. **Surface & contrast pass**: Confirm the canvas-to-card step is subtle, dark-mode top-edge hairlines read cleanly, and semantic colors are legible without harshness.
3. **Alignment pass**: Confirm equal control heights, concentric nested radii, identical sibling cell anatomy, and `tabular-nums` on every aligned or dynamic figure.
4. **Motion pass**: Toggle every view, filter, and conditional state—confirm smooth morphing, zero layout jumps, zero clipped `1px` rings, and zero animation on initial page load.
