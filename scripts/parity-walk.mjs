#!/usr/bin/env node
// parity-walk.mjs — the programmatic endpoint walk for docs/desktop/PARITY.md (S03).
//
// Walks hibana-source's Hono route registrations and prints one TSV line per
// HTTP route: METHOD <TAB> full-path <TAB> file:line. PARITY.md's endpoint table
// is generated from this walk (plus hand curation of Mode/Owner/Test columns);
// re-run it whenever hibana-source's route set moves (S04-S06 add /api/sync/changes).
//
// How the walk resolves mounts (verified against e3117752's route layout):
//   1. src/app.ts is parsed for `import { X } from './routes/...'` and every
//      `app.route('PREFIX', xRoutes(cfg))` + root-level `registerX(app, cfg)` call.
//      (authRoutes/registrationRoutes/resetRoutes all mount at /api/auth; core/,
//      module, devboard/ and categories mount at '' with full paths inside.)
//   2. Composite index files (sadhana/, vault/, core/, devboard/, projects/)
//      either call `registerX(app, cfg)` (child inherits the parent prefix) or
//      `app.route('SUB', xRoutes(cfg))` (prefix + SUB).
//   3. Each resolved file's own `app.<method>('<path>'` registrations become rows.
//      Every receiver in the route tree is named `app` (const app = new Hono or
//      the registerX(app, cfg) parameter) — verified by survey, so the
//      registration regex keys on that receiver only. Multi-line calls (the
//      `app.get(` + newline + `'/kanban',` style in app.ts) are handled with \s*.
//   4. app.ts's own root routes (redirects + page entries) are included.
// MCP tool files (src/routes/mcp/*.ts) register tools on the MCP SDK, not Hono
// routes — they are NOT endpoint rows; the single /mcp HTTP surface is.
//
// Usage: node scripts/parity-walk.mjs --src ../hibana-source [--tsv out.tsv]
//   --src  the hibana-source checkout (default: sibling of this repo, ../hibana-source)
//   --tsv  also write the rows to this file (stdout always carries them)
const { readFileSync, writeFileSync } = await import('node:fs')
const { resolve, dirname, join } = await import('node:path')
const { fileURLToPath } = await import('node:url')

const REPO = resolve(dirname(fileURLToPath(import.meta.url)), '..')
let src = join(REPO, '..', 'hibana-source')
let tsvOut = null
for (let i = 2; i < process.argv.length; i++) {
  if (process.argv[i] === '--src') src = resolve(process.argv[++i])
  else if (process.argv[i] === '--tsv') tsvOut = process.argv[++i]
  else { console.error('[parity-walk] unknown arg ' + process.argv[i]); process.exit(1) }
}

const S = (p) => readFileSync(join(src, p), 'utf8')
const METHODS = ['get', 'post', 'put', 'patch', 'delete', 'all', 'on']

// --- helpers ---------------------------------------------------------------
function importsOf(text) {
  // import { a, b } from './x'  |  import { c as d } from './x'
  const map = new Map() // localName -> module specifier
  const re = /import\s*\{([^}]*)\}\s*from\s*['"]([^'"]+)['"]/g
  let m
  while ((m = re.exec(text))) {
    for (const part of m[1].split(',')) {
      const seg = part.trim()
      if (!seg) continue
      const as = seg.match(/^(\w+)\s+as\s+(\w+)$/)
      const name = as ? as[2] : seg
      map.set(name, m[2])
    }
  }
  return map
}

function registrationsOf(text, file) {
  // app.<method>('<path>' — receiver is always `app` in this route tree.
  // A match inside a line comment (prose like "the final app.get('*') fallback",
  // app.ts:308) is skipped: nothing before the match on its line may hold a
  // `//` opener, and the line may not start with a comment/`*` marker.
  const rows = []
  const re = /\bapp\.(\w+)\(\s*(['"])((?:\\.|(?!\2).)*)\2/g
  let m
  while ((m = re.exec(text))) {
    if (!METHODS.includes(m[1])) continue
    const before = text.slice(0, m.index)
    const line = before.split('\n').length
    const lineStart = before.lastIndexOf('\n') + 1
    const head = text.slice(lineStart, m.index)
    if (head.includes('//') || /^\s*(?:\/\/|\*|\/\*)/.test(head)) continue
    rows.push({ method: m[1].toUpperCase(), path: m[3], line, file })
  }
  return rows
}

function mountCallsOf(text) {
  // app.route('PREFIX', xRoutes(cfg))
  const out = []
  const re = /app\.route\(\s*(['"])((?:\\.|(?!\1).)*)\1\s*,\s*(\w+)\s*\(\s*cfg\s*\)/g
  let m
  while ((m = re.exec(text))) out.push({ prefix: m[2], callee: m[3] })
  return out
}

function registerCallsOf(text) {
  // registerX(app, cfg) / registerX(app: ..., cfg: ...) — child inherits prefix.
  const out = []
  const re = /\b(\w+)\(\s*app\b/g
  let m
  while ((m = re.exec(text))) {
    if (/^register[A-Z]/.test(m[1])) out.push(m[1])
  }
  return out
}

const joinPath = (prefix, p) => {
  if (!prefix) return p
  if (p === '/' || p === '') return prefix
  return prefix.replace(/\/$/, '') + '/' + p.replace(/^\//, '')
}

// The Phase-4 route splits left imports pointing at directories ('./routes/sadhana'
// = src/routes/sadhana/index.ts) and at files ('./routes/projects/index' directly);
// resolveFile is idempotent: the exact path (already-resolved keys), then .ts,
// then /index.ts.
function resolveFile(pathNoExt) {
  for (const cand of [pathNoExt, pathNoExt + '.ts', pathNoExt + '/index.ts']) {
    try {
      readFileSync(join(src, cand))
      return cand
    } catch { /* next */ }
  }
  return null
}

// Resolve a relative module specifier ('./x', '../y') against the importing
// route file's path, returning a repo-relative file path (no extension).
function resolveSpec(spec, fromFile) {
  const depthMatches = spec.match(/^(\.+)\//)
  if (!depthMatches) return null // non-relative (hono) — not a route file
  const depth = depthMatches[1].length
  const rest = spec.slice(depthMatches[0].length)
  const baseParts = fromFile.split('/')
  const up = baseParts.slice(0, baseParts.length - depth)
  return up.join('/') + '/' + rest
}

// --- 1. app.ts: the root mount table ---------------------------------------
const appText = S('src/app.ts')
const appImports = importsOf(appText)
const filePrefix = new Map() // route-file path (no ext) -> mount prefix ('' = root)
const fileRows = new Map() // route-file path -> registration rows

function register(fileNoExt, prefix) {
  const resolved = resolveFile(fileNoExt)
  const key = resolved ?? fileNoExt
  if (filePrefix.has(key)) {
    const known = filePrefix.get(key)
    if (known !== prefix) throw new Error('[parity-walk] ' + key + ' mounted twice with different prefixes: ' + known + ' vs ' + prefix)
    return
  }
  filePrefix.set(key, prefix)
}

for (const call of mountCallsOf(appText)) {
  const spec = appImports.get(call.callee)
  if (!spec) throw new Error('[parity-walk] app.ts mounts unknown import ' + call.callee)
  register(resolveSpec(spec, 'src/app.ts'), call.prefix || '')
}
for (const name of registerCallsOf(appText)) {
  const spec = appImports.get(name)
  if (!spec) throw new Error('[parity-walk] app.ts root-registers unknown import ' + name)
  register(resolveSpec(spec, 'src/app.ts'), '')
}

// app.ts's own root routes (redirects + page entries + /app + the final * fallback).
fileRows.set('src/app.ts', registrationsOf(appText, 'src/app.ts'))

// --- 2. recurse into composite files ----------------------------------------
// A composite file may: call registerX(app, cfg) [prefix inherited], or
// app.route('SUB', xRoutes(cfg)) [prefix + SUB], and carries its own rows.
let changed = true
const visited = new Set()
while (changed) {
  changed = false
  for (const file of [...filePrefix.keys()]) {
    if (visited.has(file)) continue
    visited.add(file)
    changed = true
    let text
    const readable = resolveFile(file)
    if (!readable) continue // helper module without route registrations (type-only import)
    text = S(readable)
    const prefix = filePrefix.get(file)
    fileRows.set(file, registrationsOf(text, file))
    const imports = importsOf(text)
    for (const call of mountCallsOf(text)) {
      const spec = imports.get(call.callee)
      if (!spec) continue
      register(resolveSpec(spec, file), joinPath(prefix, call.prefix))
    }
    for (const name of registerCallsOf(text)) {
      const spec = imports.get(name)
      if (!spec) continue
      const resolved = resolveSpec(spec, file)
      if (resolved && !filePrefix.has(resolveFile(resolved) ?? resolved)) {
        register(resolved, prefix)
        visited.delete(resolveFile(resolved) ?? resolved) // scan it in a later pass
      }
    }
  }
}

// --- 3. flatten ---------------------------------------------------------------
const rows = []
for (const [file, reg] of fileRows) {
  const prefix = filePrefix.get(file) ?? ''
  for (const r of reg) rows.push({ method: r.method, path: joinPath(prefix, r.path), where: r.file + ':' + r.line })
}
rows.sort((a, b) => (a.path === b.path ? a.method.localeCompare(b.method) : a.path.localeCompare(b.path)))

const tsv = rows.map((r) => [r.method, r.path, r.where].join('\t')).join('\n') + '\n'
if (tsvOut) writeFileSync(tsvOut, tsv)
process.stdout.write(tsv)
process.stderr.write('[parity-walk] ' + rows.length + ' routes from ' + fileRows.size + ' files (src ' + src + ')\n')
