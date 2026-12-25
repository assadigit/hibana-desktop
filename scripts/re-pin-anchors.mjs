#!/usr/bin/env node
// re-pin-anchors.mjs — a one-shot D1 helper: re-records every drifted ?v=
// anchor in scripts/sync-island.mjs against the new pin ref.
// Usage: node scripts/re-pin-anchors.mjs <src> <ref>
import { execFileSync } from 'node:child_process'
import fs from 'node:fs'

const src = process.argv[2] || '/home/z/my-project/hibana-source'
const ref = process.argv[3] || '69a6fcd0'
const path = 'scripts/sync-island.mjs'
let text = fs.readFileSync(path, 'utf8')

const show = (p) => execFileSync('git', ['-C', src, 'show', `${ref}:public/${p}`], { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 })

// 1. collect every op line: { name, cite, line } — single-line ops with ?v=
const opRe = /\{ name: '([^']+)', cite: '([^']+)', line: '((?:[^'\\]|\\.)*)' \}/g
const pages = ['board.html','index.html','sadhana.html','notes.html','sparks.html','spark.html','sprint.html','archive.html','calendar.html','settings.html','tasks.html','dashboard.html','project.html','projects.html','clients.html','reports.html','canvas.html','gallery.html','notifications.html','whiteboard.html']
const pageCache = {}
const pageOf = (cite) => cite.split(':')[0]
const page = (p) => pageCache[p] ??= (p && pages.includes(p) ? show(p) : null)

let ops = []
let m
while ((m = opRe.exec(text)) !== null) ops.push({ name: m[1], cite: m[2], line: m[3] })

let changed = 0
const newLines = new Map() // old line -> new line
for (const op of ops) {
  if (!op.line.includes('?v=')) continue
  const pg = page(pageOf(op.cite))
  if (!pg) continue
  // the asset + old version
  const vm = op.line.match(/(\/(?:css|js|vendor)\/[^"?]+)\?v=(\d+)/)
  if (!vm) continue
  const asset = vm[1]
  // find the new version of this asset in the page
  const nm = pg.match(new RegExp(asset.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '\\?v=(\\d+)'))
  if (!nm) { console.log(`MISSING ${asset} in ${pageOf(op.cite)} (${op.name})`); continue }
  const oldV = vm[2], newV = nm[1]
  if (oldV === newV) continue
  const oldLine = op.line
  const newLine = op.line.replace(asset + '?v=' + oldV, asset + '?v=' + newV)
  if (!newLines.has(oldLine)) {
    newLines.set(oldLine, newLine)
    changed++
  }
}
// apply replacements (each old line string is unique enough as a JS literal)
for (const [oldL, newL] of newLines) {
  const before = text
  text = text.split(`line: '${oldL}' }`).join(`line: '${newL}' }`)
  if (text === before) { console.log('NO-APPLY:', oldL) }
}
fs.writeFileSync(path, text)
console.log(`re-recorded ${changed} distinct anchor lines`)

// 2. also the injector literals + version comments (app.js?v=NNN etc. inside
// string literals) — scan for `js/X.js?v=N` occurrences not inside ops
const assetVers = new Map()
for (const p of pages) {
  const pg = page(p)
  if (!pg) continue
  for (const am of pg.matchAll(/(?:src|href)="(\/(?:css|js|vendor)\/[^"?]+)\?v=(\d+)"/g)) {
    const [_, asset, v] = am
    const prev = assetVers.get(asset)
    if (prev && prev !== v) console.log(`VERSION CONFLICT ${asset}: ${prev} vs ${v} (${p})`)
    assetVers.set(asset, v)
  }
}
for (const [asset, v] of [...assetVers].sort()) console.log(`${asset} -> v${v}`)
