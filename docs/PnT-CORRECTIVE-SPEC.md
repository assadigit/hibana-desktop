# Hibana — Projects & Tasks Dashboard
## Corrective UI/UX Implementation Specification (owner-supplied, 2026-12-25)

> Verbatim record of the owner's corrective round order. This file is the
> authoritative list of changes for the round; the companion audit
> (`PnT-CORRECTIVE-AUDIT.md`) maps every item to code. Zero product bytes were
> changed when filing this spec.

### Mission

The current implementation of **Projects & Tasks** is not sufficiently aligned with the approved visual concept and functional specification.

This is a corrective implementation task, not a new redesign.

Use:
1. The original approved Projects & Tasks design decisions.
2. The latest dashboard screenshot supplied by the user as the current implementation baseline.
3. This corrective specification as the authoritative list of changes.

Your objective is to bring the implementation much closer to the originally agreed design, hierarchy, visual quality and interactions.

**Do not simply adjust a few colors or margins. Audit the existing components and correct the underlying layout, hierarchy and styling decisions.**

---

# 1. First: Audit the existing implementation

Before modifying anything:

- Locate the dashboard component and all components responsible for Projects, Project Check-in, the project carousel and Tasks.
- Identify the actual source of project states, project check-in dates and aggregated Kanban tasks.
- Understand the existing theme tokens and responsive breakpoints.
- Identify which parts of the existing implementation are already correct.
- Check whether all five project states are actually included in the carousel.
- Determine what the number `31` currently represents in the Project check-in badge. Do not guess or silently repurpose it.
- Verify that task counts represent the underlying task records and that category counts are consistent with the total open count.

Preserve correct functionality. Avoid introducing duplicate components, duplicate data aggregation or competing sources of truth.

# 2. Overall composition — highest priority

The current result looks like several layers of outlined boxes nested inside one another.

This is not the intended visual direction.

Redesign the composition so that:

- `Projects & Tasks` is one coherent dashboard section.
- Projects and Tasks remain distinct, vertically stacked subsections.
- Their visual hierarchy is clear without excessive nested containers.
- Remove redundant inner frames and unnecessary borders.
- Use surface contrast, spacing and typography to establish hierarchy rather than enclosing everything in another rectangle.
- Keep the interface clean, restrained and professional.

The Projects and Tasks subsections should feel like two related parts of one workspace, not two unrelated widgets.

Do not remove useful separation between the subsections. A subtle divider and deliberate spacing are sufficient.

## Target structure

Projects & Tasks

  Projects
    Project check-in
    Five-stage project carousel

  Tasks
    Overall task count
    Four task-category cards

# 3. Project Check-in — replace the existing banner

The current `Untouched for 2+ weeks` orange banner is not approved.

Replace it with the agreed **Project check-in** design.

### Required presentation

The reminder must communicate:

- How many projects need checking.
- Why they appear in this reminder.
- Which projects need checking.
- When each project was last checked.

Suggested content:

**Project check-in**

`3 projects to check`

You haven't checked on these projects recently.

Then show a compact list of projects with their last-checked dates.

Example:

- Building Second Brain — 3 months ago
- GitCurator — 2 months ago
- Elixir — 26 days ago

Include a clear `Review projects` or equivalent action.

### Visual requirements

- Remove the old `Untouched for 2+ weeks` wording.
- Remove the old warning-banner/chip presentation.
- Do not use an alarm-like orange strip as the dominant visual element.
- Use a compact, integrated reminder panel within the Projects subsection.
- Make the reminder noticeable but secondary to the project overview.
- Use neutral styling with a restrained accent.
- Project names and dates must be easy to scan.

The number must represent the actual number of projects meeting the check-in threshold, not an arbitrary duration or total project count.

### Behavior — preserve the agreed rules

- Default threshold: 14 days.
- Opening a dedicated project page resets that project's check-in timestamp.
- Task editing, Kanban interactions, adding notes and dashboard previews do not reset it.
- Include projects from all five project states.
- Project lifecycle state and check-in status are independent.
- Do not require a separate manual confirmation to mark a project checked.
- Preserve the existing data where possible; use a safe migration strategy if a timestamp field is missing.

Do not change the check-in business logic just to make the new UI work.

# 4. Project carousel — preserve and refine

All five states must remain in the same carousel:

1. Planning
2. Up Next
3. Developing
4. On-Hold
5. Operational

These are project classifications, not mandatory workflow steps.

### Desktop

- Three cards visible at a time.
- Three cards must have equal structural importance.
- Consistent card dimensions and spacing.
- Smooth horizontal movement.
- Previous and next controls.
- Clear position indicator, such as `1–3 of 5`.
- Disable or hide the previous control at the beginning and the next control at the end.
- Keep empty stages accessible and visible when navigating to them.

### Card design

The current project cards are excessively empty and visually weak.

Improve them by:

- Establishing a stronger distinction between the stage heading and project entries.
- Making project names comfortably readable.
- Keeping the state accent as a small, restrained visual identifier.
- Using consistent project-row heights, padding and alignment.
- Avoiding oversized empty card interiors.
- Preserving equal card heights even when the number of projects differs.
- Providing a professional empty state for stages with no projects.

Do not make the Developing column visually more important merely because it contains more projects.

Do not turn this carousel into a linear workflow.

### Responsive behavior

- Desktop: three visible cards.
- Tablet: two visible cards.
- Mobile: one card at a time, touch-friendly horizontal navigation.

Preserve logical stage ordering in both RTL and LTR.

# 5. Tasks — substantially improve visual hierarchy

The current task cards are one of the weakest parts of the implementation.

The task titles are too thin, too small and too muted. Their project attribution is also too faint.

Correct this.

### Category structure

Keep the existing four categories:

- Ideas
- Problems
- Plans
- In Progress

Each category must show:

- Category name.
- Category accent.
- Live task count.
- A `View all` action.
- A consistent list of task previews.

Do not change the underlying Kanban categories.

### Task row design

Every task row must have this hierarchy:

**Task title**

Small project-color indicator + Project name

The title is the primary information. The project association is secondary, but still clearly readable.

Required improvements:

- Use neutral primary text for task titles, not the current muted teal.
- Increase font weight enough to make task titles immediately scannable.
- Improve text contrast in both themes.
- Make project names more readable.
- Keep project names directly beneath their own task titles.
- Retain the small project-color indicator.
- Add consistent vertical spacing between task rows.
- Use subtle row separators where they improve readability.
- Avoid oversized category labels or badges.
- Truncate long titles gracefully without hiding project attribution.

Important: each task belongs to its own project. Never display one shared project name for an entire category.

### Preview density

Maintain a balanced preview rather than displaying all tasks.

- Show a consistent maximum number of previews per category.
- Use an appropriate default of five visible tasks.
- Preserve the actual category count even when only five previews are shown.
- `View all` must expose the remaining tasks.
- Do not create a separate dashboard-only task classification.

The current data example has 18 Ideas, 2 Problems, 14 Plans and 0 In Progress. The displayed total of 34 open tasks is consistent with those counts; preserve correct live aggregation.

### Empty category

The current `Nothing here` message is too generic.

Use a restrained empty state such as:

`No tasks in progress`

Optionally include a small, subtle icon or helper text.

Keep the category structure consistent without making an empty category look broken or visually dominant.

# 6. Remove unnecessary visual nesting and whitespace

The current screenshot has:

- An outer Projects panel.
- An additional inner project area.
- Individual outlined stage cards.
- An outer Tasks panel.
- Another inner Tasks frame.
- Four additional outlined category cards.

This creates excessive borders and competing surfaces.

Simplify the layers.

Specifically:

- Remove redundant inner containers where they serve no functional purpose.
- Avoid giving every nested component its own border.
- Keep category cards visually distinct, but less heavily enclosed.
- Use subtle backgrounds and dividers strategically.
- Reduce the large unused vertical area in the Projects subsection.
- Make the overall section more compact without making it cramped.

Do not solve whitespace by shrinking all content or making typography smaller.

The goal is better information density, not maximum compression.

# 7. Visual design requirements

The intended direction is:

- Professional productivity software.
- Refined, minimal and information-dense.
- Clear typography and predictable hierarchy.
- Restrained color usage.
- Subtle borders and shadows.
- Comfortable spacing.
- No decorative visual clutter.

### Color

- Use the existing Hibana design tokens.
- Task titles should use primary neutral text.
- Project names should use secondary neutral text.
- Project color dots should retain their existing semantic identity.
- Category colors should remain restrained.
- Avoid using teal as the default task-title color.
- Avoid making the check-in reminder look like an error or warning.

### Typography

Prioritize:
1. Task title readability.
2. Project name readability.
3. Clear section and category headings.
4. Secondary metadata.

Do not sacrifice readability to fit more text into the same space.

# 8. Interaction requirements

Preserve and verify:

- Clicking a project opens the correct project.
- Carousel navigation works correctly.
- Clicking a task opens its parent project's Kanban.
- The selected task is located and highlighted when the board opens.
- If necessary, the Kanban scrolls horizontally to reveal the relevant column.
- `View all` navigates to the correct filtered listing.
- `Review projects` opens the relevant check-in list.
- Check-in timestamps update only when the dedicated project page is opened.

The known Kanban layout defects are a separate workstream. Do not attempt to redesign the Kanban board as part of this task.

# 9. Responsive and theme verification

Test:

- Desktop light theme.
- Desktop dark theme.
- Tablet.
- Mobile/Android.
- RTL.
- LTR.

Make sure:

- No clipped controls.
- No one-letter column wrapping.
- No unreadable task titles.
- No broken carousel navigation.
- No horizontal overflow outside intended scroll areas.
- No inconsistent card heights.
- No loss of project attribution.

# 10. Scope protection

This corrective task is limited to the Projects & Tasks dashboard area and its directly related check-in presentation/behavior.

Do not redesign:

- Continue from where you left off.
- To-do list.
- Quick notebook.
- Recent activity.
- Project detail-page layout.
- Kanban board layout.
- Task editor.

Do not remove existing functionality to simplify the visual implementation.

# 11. Implementation and quality assurance

Work in the existing codebase. Do not produce a disconnected mockup.

Before implementation:
- Inspect the current components.
- Identify reusable components and theme tokens.
- Write a short audit of the problems found.

During implementation:
- Keep changes focused.
- Preserve existing data contracts and behavior.
- Avoid duplicate logic.
- Make sensible commits/checkpoints.
- Run relevant tests.

After implementation:

1. Run the application.
2. Capture screenshots of the actual dashboard.
3. Compare them against the approved design decisions and this specification.
4. Verify light/dark, RTL/LTR and responsive layouts.
5. Check all five carousel stages.
6. Verify task-to-project attribution.
7. Test check-in reset behavior.
8. Fix visual discrepancies before declaring completion.

A successful build alone is not sufficient.

### Acceptance criteria

The task is complete only when:

- The old orange `Untouched for 2+ weeks` banner is gone.
- Project Check-in has the agreed count/explanation/project-date hierarchy.
- The carousel retains all five stages and three visible desktop cards.
- The Projects and Tasks areas feel like one coherent workspace.
- Unnecessary nested borders and containers have been removed.
- Task titles have strong, readable neutral typography.
- Each task has a readable project association immediately below it.
- Category counts and task aggregation are correct.
- The empty state is intentional.
- Responsive layouts and both themes are verified.
- No unrelated dashboard sections have regressed.

### Final session report

At the end, provide:

1. What was wrong with the previous implementation.
2. What you changed.
3. Files/components modified.
4. Any data migrations or behavioral changes.
5. Tests executed and their results.
6. Before/after screenshots.
7. Remaining discrepancies, if any.
8. Commit hash and push status.
9. A continuation prompt if another session is needed.

**Do not declare the work complete merely because the implementation compiles. The final result must be visually inspected and compared against the approved design direction.**
