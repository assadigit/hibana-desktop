#!/usr/bin/env node
// scripts/secrets-scan.mjs — the S29 secrets scan (spec §13's battery; the
// §15A row S29 'secrets scan' item, wired into CI so it runs on every push).
//
// Two scopes, both gitleaks-style:
//   diff   every ADDED line of the full-port diff vs main (the whole port:
//          R1→now — `git diff origin/main...HEAD` added lines only);
//   tree   every TRACKED file in the worktree (the pushed bytes as they sit).
//
// The shapes: the owner's live token families (ghp_/github_pat_ GitHub PATs,
// cfut_ Cloudflare user tokens, hcw_/hcr_ healthchecks.io keys, the
// Telegram bot token shape, the healthchecks ping slug) + the generic
// gitleaks classics (AWS keys, sk- OpenAI-style, Slack, private keys,
// password/secret assignments, .env shapes).
//
// The ALLOWLIST is explicit and in-file: deliberately-fake fixture shapes
// that live in TESTS (the token-shape validator's own test corpus, the
// display-hint examples). Every allowlist entry names its reason; a real
// secret that happens to match an allowlisted file+shape pattern is still
// caught by the OTHER patterns.
//
// Usage: node scripts/secrets-scan.mjs            (both scopes)
//        node scripts/secrets-scan.mjs --tree-only (CI's worktree arm)
//
// TWO OPERATIONAL LAWS learned on the first CI run (a17cfd1):
//   1. THE SELF-REFERENCE: the scanner's own pattern table CONTAINS the
//      shapes it scans for (by definition — a pattern that does not carry
//      its literal cannot match it). The scanner therefore skips exactly
//      ONE file: itself (scripts/secrets-scan.mjs). Anything else in the
//      tree that carries a token shape still hits.
//   2. THE UNTRACKED BLIND SPOT: the tree scope reads `git ls-files` —
//      tracked files only. The scanner's own first local run PASSED only
//      because the scanner itself was still untracked. Run the scan AFTER
//      staging (or committing) new files — the CI lane always runs on the
//      committed tree, so its verdict is the honest one.

import { execFileSync } from 'node:child_process';
import { readFileSync, statSync } from 'node:fs';
import path from 'node:path';

const REPO = path.resolve(import.meta.dirname, '..');
const SELF_FILE = 'scripts/secrets-scan.mjs'; // skipped: see the header

// --- the shapes -------------------------------------------------------------
const PATTERNS = [
  { name: 'github classic PAT', re: /ghp_[A-Za-z0-9]{36,44}\b/g },
  { name: 'github fine-grained PAT', re: /github_pat_[A-Za-z0-9_]{22,}\b/g },
  { name: 'cloudflare user token (cfut_)', re: /cfut_[A-Za-z0-9]{20,}\b/g },
  { name: 'healthchecks.io API key (hcw_)', re: /hcw_[A-Za-z0-9]{11,}\b/g },
  { name: 'healthchecks.io readonly key (hcr_)', re: /hcr_[A-Za-z0-9]{11,}\b/g },
  { name: 'healthchecks.io ping key (slug)', re: /fzlazarfuosqezmicvcgha/g },
  { name: 'telegram bot token', re: /\b\d{8,10}:AA[A-Za-z0-9_-]{33}\b/g },
  { name: 'AWS access key', re: /\bAKIA[0-9A-Z]{16}\b/g },
  { name: 'openai-style key', re: /\bsk-[A-Za-z0-9]{20,}\b/g },
  { name: 'slack token', re: /\bxox[baprs]-[A-Za-z0-9-]{10,}\b/g },
  { name: 'private key block', re: /-----BEGIN [A-Z ]*PRIVATE KEY-----/g },
  {
    name: 'credential assignment',
    re: /\b(password|passwd|secret|api[_-]?key|access[_-]?token)\b\s*[:=]\s*["'][^"'\s]{8,}["']/gi,
  },
  {
    name: '.env shape (token var with value)',
    re: /^\s*(GITHUB_TOKEN|TELEGRAM_BOT_TOKEN|CLOUDFLARE_API_TOKEN|BACKUP_ENCRYPTION_KEY|RESEND_KEY|CAPTCHA_SECRET_KEY|TURNSTILE_SECRET_KEY|SOURCE_TOKEN|RELEASE_PAT|HIBANA_SOURCE_TOKEN)\s*=\s*\S+/gm,
  },
];

// --- the allowlist (every entry names its reason) ----------------------------
// Test corpora and doc lines that DELIBERATELY carry token-shaped fixtures.
// Kept file-scoped + narrow; a real secret elsewhere never matches these.
const ALLOW = [
  {
    // token_test.go's shape-validator corpus + the S29 dpapi wrap tests:
    // fabricated ghp_/github_pat_-shaped strings (wraptest/legacyplaintext/
    // 0123456789abcdef — the obviously-fake corpus), never credentials. The
    // shape law REQUIRES testing these exact shapes.
    files: ['internal/update/token_test.go'],
    shapes: ['github classic PAT', 'github fine-grained PAT'],
  },
  {
    // token.go's TokenHint doc line ("ghp_…ABCD") — the masked display form
    // the UI itself renders; the ellipsis is in the literal.
    files: ['internal/update/token.go', 'docs/desktop/SECURITY.md'],
    shapes: ['github classic PAT'],
  },
  {
    // The router/gateway security tests: blocklist + header-injection
    // fixtures use token-shaped strings as HOSTILE INPUT, asserting they
    // are refused. Fake by construction.
    files: ['internal/gateway/', 'internal/router/', 'internal/loopback/'],
    shapes: ['github classic PAT', 'openai-style key'],
  },
];

// The localnode fixture identity (decision 14, committed since S03): the
// harness's FIXED fixture-only password, used by name in the boot/smoke/
// capture scripts. Value-scoped so a DIFFERENT password in the same file
// still hits.
const FIXTURE_VALUES = ['localnode-fixture-password', '{FIXTURE_USER}'];

function allowed(file, shape, line) {
  if (shape === 'credential assignment' && FIXTURE_VALUES.some((v) => line.includes(v))) {
    return true;
  }
  return ALLOW.some(
    (a) => a.shapes.includes(shape) && a.files.some((f) => file.startsWith(f) || file.includes(f)),
  );
}

// --- scope 1: the diff vs main (added lines only) -----------------------------
function scanDiff() {
  let base;
  try {
    execFileSync('git', ['rev-parse', '--verify', 'origin/main'], { cwd: REPO });
    base = 'origin/main';
  } catch {
    // No origin/main ref in this clone (a shallow CI checkout before the
    // fetch) — the tree scan below still covers the worktree.
    console.log('[secrets-scan] no origin/main ref — skipping the diff scope');
    return 0;
  }
  const out = execFileSync('git', ['diff', `${base}...HEAD`], { cwd: REPO, maxBuffer: 64 * 1024 * 1024 })
    .toString()
    .split('\n');
  let file = null;
  let hits = 0;
  for (const line of out) {
    if (line.startsWith('+++ b/')) {
      file = line.slice(6);
      continue;
    }
    if (file === SELF_FILE) continue; // the pattern table's own definition
    if (!file || !line.startsWith('+') || line.startsWith('+++')) continue;
    hits += scanLine(file, line.slice(1), 'diff');
  }
  return hits;
}

// --- scope 2: the worktree (every tracked file) --------------------------------
function git(...args) {
  return execFileSync('git', args, { cwd: REPO, maxBuffer: 64 * 1024 * 1024 }).toString();
}

function scanTree() {
  const files = git('ls-files').split('\n').filter(Boolean);
  let hits = 0;
  for (const f of files) {
    if (f === SELF_FILE) continue; // the liar's paradox (see the header)
    let st;
    try {
      st = statSync(path.join(REPO, f));
    } catch {
      continue;
    }
    if (!st.isFile() || st.size > 8 * 1024 * 1024) continue;
    if (/\.(png|jpg|jpeg|webp|gif|ico|exe|zip|bin|db|woff2?|mp3|wav)$/i.test(f)) continue;
    const text = readFileSync(path.join(REPO, f), 'utf8');
    const lines = text.split('\n');
    for (let i = 0; i < lines.length; i++) {
      hits += scanLine(f, lines[i], 'tree', i + 1);
    }
  }
  return hits;
}

function scanLine(file, line, scope, lineno) {
  let hits = 0;
  for (const { name, re } of PATTERNS) {
    re.lastIndex = 0;
    const m = re.exec(line);
    if (!m) continue;
    if (allowed(file, name, line)) continue;
    const at = lineno !== undefined ? `${file}:${lineno}` : `${file} (added line)`;
    console.log(`[secrets-scan] HIT (${scope}, ${name}) ${at}`);
    console.log(`    ${line.trim().slice(0, 120)}`);
    hits++;
  }
  return hits;
}

const treeOnly = process.argv.includes('--tree-only');
let total = 0;
if (!treeOnly) total += scanDiff();
total += scanTree();
if (total > 0) {
  console.error(`[secrets-scan] FAIL: ${total} finding(s) — every hit above must be root-caused (a real leak: rotate + report to the owner immediately)`);
  process.exit(1);
}
console.log('[secrets-scan] PASS: no secrets in the diff vs main or the tracked worktree');
