# ADR-0025: Accessibility baseline

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18 (decision D-05 of the V1 plan)

## Context

Engineering Playbook 2.7 requires that interactive elements "be keyboard-accessible and meet the project's accessibility
baseline". The product spec defines none (finding V3-28 of the spec review). Several of its features need a rule before
they are built: dark and light themes, heartbeats and spend that change all the time, rows that hold buttons, a drawer
with a movable edge, banners for a freeze and for a changed commit, and status shown by color
([`signalbox-spec.md`](../../signalbox-spec.md), section 5).

Facts, read on 2026-12-26 or taken from the finding:

- WCAG 2.2 asks for a contrast of 4.5:1 for text (1.4.3) and 3:1 for other parts (1.4.11), a way to pause content that
  updates by itself (2.2.2, Level A), an alternative to dragging (2.5.7), and targets of 24 by 24 CSS pixels (2.5.8).
- axe-core has one rule for WCAG 2.2, `target-size`. Its rule list says of that group: "These rules are disabled by
  default". The tag `wcag22aa` turns it on. So for the scan, 2.2 costs one rule more than 2.1.
- A scan finds only a part of the problems. The guide of Playwright says that "many accessibility problems can only be
  discovered through manual testing".

## Decision

The baseline for the desktop views of V1 is **WCAG 2.2 Level AA**. The rules for building:

1. **Contrast.** 4.5:1 for text and 3:1 for non-text parts such as borders, focus rings and glyphs. A unit test computes it
   from the color tokens (M1-32).
2. **Status is never color alone.** Each status has a glyph and a name as text.
3. **Live regions.** None on cards, timers, heartbeats or spend. One polite status region for counts, debounced, and for the
   results of actions. One alert region for a fleet freeze, a lost connection, and a changed commit on the selected item.
4. **Pause.** A control "Pause live updates" stops the visible updates until the person resumes them. Alerts still come
   through.
5. **Motion.** With `prefers-reduced-motion: reduce`, nothing animates or moves by transition.
6. **Dialogs** use the `<dialog>` element, opened as a modal. Focus returns to the element that opened it.
7. **Rows and cards.** The title is one button, and the other actions are its siblings. The container is not clickable by
   itself in a way that only a pointer can use, and no control is nested in another.
8. **The edge of the drawer** is a focusable separator that the arrow keys move.
9. **Keyboard.** Every action works without a pointer. Focus is always visible. A skip link is the first stop.
10. **Targets** are at least 24 by 24 CSS pixels.

How it is checked:

- **Scan** (M1-45): axe on every view, drawer tab and banner, and from M2-36 on dialogs, with the tags `wcag2a`, `wcag2aa`,
  `wcag21a`, `wcag21aa` and `wcag22aa`. A violation of impact serious or critical fails the build. A lower one is
  reported.
- **Keyboard, forced-colors and reduced-motion runs** in Playwright (M1-45).
- **A person** goes through the written checklist with a screen reader at gate M1-47, and again at M2-68 for the views of M2.

V1 has one theme, the dark one. The light theme is M3-12, and rule 1 then holds for it as well.

## Consequences

Easier: each UI task knows the rule before it starts, and most violations fail in CI.

Harder:

- Targets of 24 pixels cost density in a UI that is meant to be dense. The owner accepts that knowingly with this record.
- A new view needs its scan and its place in the keyboard run in the same task.
- **Rule 4 has no task.** No card of the plan builds the control, and M1-45 only records the gap. Criterion 2.2.2 is Level A,
  so V1 does not meet this baseline until a task builds it. The plan needs one before gate M1-47.

Out of scope: the narrow view for phones and wall screens (M3), browsers other than Chromium, and a statement of conformance
for the public. The packages and versions are in
[`tasks/deps-baseline/spec.md`](../../tasks/deps-baseline/spec.md).

## Alternatives

- **WCAG 2.1 Level AA** with the default rules of axe, as one of the two reviewers proposed. Rejected: the project is new, so
  the target size costs little now and much later, and the scan differs by one rule.
- **Keyboard and contrast only.** Rejected: it leaves out live regions and dialogs, which is where a live dashboard fails a
  screen-reader user.
- **Scan only, without a person.** Rejected: a scan cannot judge reading order or whether an announcement helps.
- **Decide for each view.** Rejected: that is the state the finding describes.
