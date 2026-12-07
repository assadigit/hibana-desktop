// fixtures.mjs — the localnode four-area fixture set (S03, spec §14.2/§9.2).
//
// Everything is seeded THROUGH THE REAL API (session cookie + Origin header,
// exactly like the web UI) so fixture rows carry the server's own validation,
// idempotent-create stamps, journal side-effects and created_at/updated_at
// bookkeeping — the same shapes the Lane B differential contract tests will
// later compare against (S15+). No direct SQL after the fixture-user insert
// (localnode.mjs does that one, seeding-admin style, because signup needs a
// captcha + invite round-trip and the e2e pattern boots a pre-seeded DB).
//
// Fixture credentials are FIXED and fixture-only (never real):
//   user: bench@local.test   password: localnode-fixture-password
// The sample capture (capture-samples.mjs) records these same fixtures; no
// real tokens or the spec's test-account password ever enter docs/desktop/samples/.

// A valid 1x1 red PNG (the smallest bytes that sniff as image/png — the upload
// route magic-sniffs the payload, so this must be a REAL PNG, not arbitrary text).
export const TINY_PNG_B64 =
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=='

// The fixed fixture credentials (fixture-only; see the header comment).
export const FIXTURE_USER = {
  username: 'bench',
  email: 'bench@local.test',
  password: 'localnode-fixture-password',
}

// The 4-area + chrome fixture set. `api` is the authenticated JSON helper from
// localnode.mjs ({ api(method, path, body) } → parsed JSON). Returns every
// created id so tests and sample captures can address the fixture rows.
export async function seedFixtures({ api }) {
  const ids = {}

  // --- Kanban (project + devboard family) ---------------------------------
  const project = await api('POST', '/api/projects', {
    title: 'Localnode Kanban Project',
    description: 'Fixture project seeded by scripts/localnode (S03).',
    type: 'personal',
    status: 'developing',
  })
  ids.kanbanProjectId = project.id

  const taskA = await api('POST', '/api/projects/' + ids.kanbanProjectId + '/devtasks', {
    title: 'LN task A (planned lane)', status: 'planned', priority: 'medium',
  })
  const taskB = await api('POST', '/api/projects/' + ids.kanbanProjectId + '/devtasks', {
    title: 'LN task B (in progress)', status: 'in_progress', priority: 'high',
  })
  const taskC = await api('POST', '/api/projects/' + ids.kanbanProjectId + '/devtasks', {
    title: 'LN task C (done, will be archived)', status: 'done', priority: 'low',
  })
  ids.devTaskIds = [taskA.id, taskB.id, taskC.id]

  const labelA = await api('POST', '/api/tags', { name: 'ln-label', color: '#f6d365' })
  const labelB = await api('POST', '/api/tags', { name: 'ln-label-2', color: '#84fab0' })
  ids.tagIds = [labelA.id, labelB.id]
  const taskTag = await api('POST', '/api/devtasks/' + taskA.id + '/tags', { name: 'ln-label', color: '#f6d365' })
  ids.taskTagId = taskTag.id

  const sprint = await api('POST', '/api/projects/' + ids.kanbanProjectId + '/sprints', {
    name: 'LN Sprint 1', version: 'v1', description: 'Localnode fixture sprint.',
  })
  ids.sprintId = sprint.id

  const strategy = await api('POST', '/api/projects/' + ids.kanbanProjectId + '/strategies', {
    name: 'LN Strategy A', description: 'Localnode fixture strategy.', priority: 'medium',
  })
  ids.strategyId = strategy.id

  const category = await api('POST', '/api/categories', {
    name: 'LN Category', color_fill: '#F0CCCC', color_text: '#682727',
  })
  ids.categoryId = category.id

  const backlogDoc = await api('POST', '/api/projects/' + ids.kanbanProjectId + '/backlog/docs', {
    title: 'LN Backlog Doc', content: 'Localnode fixture backlog document.',
  })
  ids.backlogDocId = backlogDoc.id

  // One archive row: task C is done → archive-done sweeps it into project_archives.
  await api('POST', '/api/projects/' + ids.kanbanProjectId + '/devtasks/archive-done', {})
  const archives = await api('GET', '/api/projects/' + ids.kanbanProjectId + '/archives')
  const archiveRows = Array.isArray(archives) ? archives : Array.isArray(archives.archives) ? archives.archives : Array.isArray(archives.rows) ? archives.rows : []
  ids.archiveTaskId = taskC.id
  ids.archiveId = archiveRows.length > 0 && archiveRows[0] && archiveRows[0].id ? archiveRows[0].id : null

  // One screenshot: a valid 1x1 PNG through the JSON/base64 upload route.
  const screenshot = await api('POST', '/api/projects/' + ids.kanbanProjectId + '/screenshots', {
    fileName: 'ln-fixture.png',
    mimeType: 'image/png',
    dataBase64: TINY_PNG_B64,
    caption: 'Localnode fixture screenshot',
  })
  ids.screenshotId = screenshot.id || (screenshot.shot && screenshot.shot.id) || null

  // --- To-do (sadhana) ------------------------------------------------------
  const todoA = await api('POST', '/api/sadhana/tasks', { title: 'LN to-do quadrant 1', quadrant: 1, tags: ['w'] })
  const todoB = await api('POST', '/api/sadhana/tasks', { title: 'LN to-do quadrant 2', quadrant: 2, tags: ['p'] })
  const todoC = await api('POST', '/api/sadhana/tasks', { title: 'LN recurring to-do', quadrant: 3, recurring: true, recur_type: 'daily' })
  const todoD = await api('POST', '/api/sadhana/tasks', { title: 'LN to-do (completed → archive)', quadrant: 4 })
  ids.todoTaskIds = [todoA.id, todoB.id, todoC.id, todoD.id]
  ids.todoRecurringId = todoC.id

  const journal = await api('POST', '/api/sadhana/tasks/' + todoA.id + '/notes', { text: 'LN journal note on to-do A.' })
  ids.journalNoteId = journal.id

  // complete → done=1 + cleared_at (the to-do archive family's fixture row)
  await api('POST', '/api/sadhana/tasks/' + todoD.id + '/complete', {})

  // A custom quadrant name (the sadhana_quadrant_names row)
  await api('PATCH', '/api/sadhana/quadrants/1', { name: 'LN Q1 custom', subtitle: 'LN subtitle' })

  // --- Notes (quick notes + vault) ------------------------------------------
  const sticky = await api('POST', '/api/notes', {
    kind: 'note', title: 'LN sticky note', content: 'Localnode fixture sticky body.', sticky: true, color: 'yellow',
  })
  const checklist = await api('POST', '/api/notes', {
    kind: 'list', title: 'LN checklist', content: 'Localnode fixture list item',
  })
  ids.quickNoteIds = [sticky.id, checklist.id]

  const vaultFolder = await api('POST', '/api/vault/folders', { name: 'LN Vault Folder' })
  ids.vaultFolderId = vaultFolder.folder.id
  const vaultNote1 = await api('POST', '/api/vault/notes', {
    title: 'LN vault note 1', content: 'Localnode fixture vault note body.', folderId: ids.vaultFolderId, tags: '#ln',
  })
  const vaultNote2 = await api('POST', '/api/vault/notes', {
    title: 'LN vault note 2 (trashed)', content: 'Localnode fixture trash note.', folderId: ids.vaultFolderId,
  })
  ids.vaultNoteIds = [vaultNote1.note.id, vaultNote2.note.id]
  // soft delete → the vault trash fixture row
  await api('DELETE', '/api/vault/notes/' + vaultNote2.note.id)
  ids.vaultTrashedNoteId = vaultNote2.note.id

  // --- Kanban deadline-coverage block (S15, additive) -----------------------
  // A SECOND board whose rows cover every effective-deadline arm and the
  // payload joins the S03 block left empty: a personal-due task, a task
  // inheriting a LIVE sprint's due, a task under a COMPLETED sprint
  // (neutral), a category-linked task (the categories pool + enabled), a
  // dep edge, a project-tag link (the list's tags array) and a
  // pinned-to-task screenshot (shot_count). Additive by design: the S03
  // entities above are untouched, so every earlier harness/sample pin
  // keeps holding; the scenario batteries create their own sacrificial
  // projects and never assert on this block.
  const dlq = await api('POST', '/api/projects', {
    title: 'Localnode Deadline Project',
    description: 'S15 differential fixture: the effective-deadline arms.',
    type: 'personal',
    status: 'developing',
    tags: [{ name: 'ln-deadline', color: '#c7b9ff' }],
  })
  ids.deadlineProjectId = dlq.id

  const dTaskPersonal = await api('POST', '/api/projects/' + dlq.id + '/devtasks', {
    title: 'DL task (personal due)', status: 'planned', priority: 'high',
    due_at: '2027-03-01T09:30:00.000Z',
  })
  const dTaskSprint = await api('POST', '/api/projects/' + dlq.id + '/devtasks', {
    title: 'DL task (sprint due)', status: 'planned', priority: 'medium',
  })
  const dTaskDoneSprint = await api('POST', '/api/projects/' + dlq.id + '/devtasks', {
    title: 'DL task (completed sprint)', status: 'planned', priority: 'low',
  })
  // The category must be ENABLED on this project BEFORE a task can reference
  // it (createDevTaskCore's categoryEnabledOnProject guard) — the toggle SET
  // route lands first (categories.ts:224).
  await api('PUT', '/api/projects/' + dlq.id + '/categories', { ids: [ids.categoryId] })
  const dTaskCategory = await api('POST', '/api/projects/' + dlq.id + '/devtasks', {
    title: 'DL task (category + pinned shot)', status: 'in_progress', priority: 'urgent',
    category_id: ids.categoryId,
  })
  ids.deadlineTaskIds = [dTaskPersonal.id, dTaskSprint.id, dTaskDoneSprint.id, dTaskCategory.id]

  // Sprints: three server rules shape the order — the one-active-sprint rule
  // (S240 §5.1), the completed-sprint guard (a task may only LAND in a
  // completed sprint by sitting in it when it finishes), and the day-granular
  // window check (S235: one sprint per day — a sprint finished TODAY blocks a
  // start TODAY). So: the Done sprint is born ACTIVE on a historical date
  // (started_at only), takes its task, then finishes (ended_at = now); the
  // Live sprint is born STARTED on a future date (its window never touches
  // the finished sibling's) and takes its task.
  const dSprintDone = await api('POST', '/api/projects/' + dlq.id + '/sprints', {
    name: 'DL Finished Sprint', version: 'v1', due_at: '2026-05-01T00:00:00.000Z',
    started_at: '2026-04-01T09:00:00.000Z',
  })
  await api('PATCH', '/api/devtasks/' + dTaskDoneSprint.id, { sprint_id: dSprintDone.id })
  await api('POST', '/api/sprints/' + dSprintDone.id + '/finish', {})
  const dSprintLive = await api('POST', '/api/projects/' + dlq.id + '/sprints', {
    name: 'DL Live Sprint', version: 'v1', description: '- [x] first\n- [ ] second\n- [x] third',
    due_at: '2027-02-15T00:00:00.000Z', started_at: '2027-01-05T09:00:00.000Z',
  })
  await api('PATCH', '/api/devtasks/' + dTaskSprint.id, { sprint_id: dSprintLive.id })
  ids.deadlineSprintIds = [dSprintLive.id, dSprintDone.id]

  // A dep edge (the flat task_deps join).
  await api('POST', '/api/devtasks/' + dTaskSprint.id + '/deps', { blocker_id: dTaskPersonal.id })
  // A pinned screenshot (shot_count on the task card).
  const dShot = await api('POST', '/api/projects/' + dlq.id + '/screenshots', {
    fileName: 'ln-deadline.png', mimeType: 'image/png', dataBase64: TINY_PNG_B64,
    caption: 'Localnode deadline fixture shot',
  })
  const dShotId = dShot.id || (dShot.shot && dShot.shot.id) || null
  if (dShotId) await api('PATCH', '/api/screenshots/' + dShotId, { taskId: dTaskCategory.id })
  ids.deadlineShotId = dShotId

  // --- Ideas (sparks) --------------------------------------------------------
  const sparkFolder = await api('POST', '/api/projects/sparks/folders', { name: 'LN Spark Folder' })
  ids.sparkFolderId = sparkFolder.folder.id
  const sparkA = await api('POST', '/api/projects', {
    title: 'LN Spark A', description: 'Localnode fixture idea.', status: 'spark', folder_id: ids.sparkFolderId,
  })
  const sparkB = await api('POST', '/api/projects', {
    title: 'LN Spark B (unfiled)', description: 'Localnode fixture idea without a folder.', status: 'spark',
  })
  ids.sparkProjectIds = [sparkA.id, sparkB.id]

  return ids
}
