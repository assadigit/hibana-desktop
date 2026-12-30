// typing-sound.js — WEB-14: the mechanical keyboard (a port of Scribo's typing sound,
// the owner-approved plan of 2026-12-30). A CLASSIC script (no modules, no build
// step): app.js's lazy loader (window.hibanaTypingSoundEnsure) injects this file ONLY
// when the per-device pref 'hibana-typing-sound' is not 'off' — default OFF means no
// audio bytes and no listener for everyone who never opts in.
//
// THE CONTRACT (the plan's words, restated):
//   window.hibanaTypingSound = { ensure(), play(name), resolveKey(event),
//                                inScope(target, scope), stats }
//   - ONE keydown listener on document, CAPTURE phase, attached by ensure(). It reads
//     the localStorage key on EVERY keydown, so a change applies instantly in every
//     open tab and 'off' silences a loaded module. Never preventDefault/stopPropagation.
//   - Keys (Scribo's rules): Enter → enter · Backspace/Delete → delete · ' ' → space ·
//     any other key.length === 1 → click. Silent: any Ctrl/Meta/Alt chord,
//     non-character keys, and IME composition (e.isComposing). Auto-repeat plays, but
//     throttled to one sound per 50 ms.
//   - Scopes: 'notes' → the keydown target inside #notebook, [data-sp-paper],
//     [data-vault-editor], #quicknote-text, #ne-title, #ne-content or
//     [data-typing-sound="notes"]. 'everywhere' → any editable target
//     (isContentEditable, textarea, input type text/search/email/url/tel/number) —
//     never input[type=password]. A [data-typing-sound="off"] container silences
//     both scopes (the innermost explicit opt-out wins, either way).
//   - Engine: a small round-robin pool of Audio elements per sound (4 click /
//     4 delete / 2 enter / 4 space), preload="auto" at module load; playbackRate
//     1 ± 0.035 random; volume 1.0. If play() rejects or a file is missing, fall
//     back to the ported Scribo synth (synthTypeKey / synthTypeReturn, verbatim).
//
// Testability: every browser global this module touches (document, localStorage,
// Audio, AudioContext) is read off `window` — the vitest harness evaluates this file
// against a fake window (the focus-core.js doctrine).

/* global window */
;(function () {
  'use strict'

  var W = window

  var PREF_KEY = 'hibana-typing-sound' // off | notes | everywhere — missing/unknown = off
  var THROTTLE_MS = 50 // one sound per 50 ms (the auto-repeat patter, never a buzz)

  var SOUND_URLS = {
    click: '/audio/click.mp3',
    delete: '/audio/delete.mp3',
    enter: '/audio/enter.mp3',
    space: '/audio/space.mp3',
  }
  var POOL_SIZES = { click: 4, delete: 4, enter: 2, space: 4 }
  // Scribo's fallback map: every non-return sound falls back to the key clack; Enter
  // falls back to the carriage-return bell.
  var NOTES_SELECTOR =
    '#notebook, [data-sp-paper], [data-vault-editor], #quicknote-text, #ne-title, #ne-content, [data-typing-sound="notes"]'
  var EDITABLE_INPUT_TYPES = { text: 1, search: 1, email: 1, url: 1, tel: 1, number: 1 }

  // The engine state. `stats` is exposed live (the same object reference) so the
  // e2e battery and live debugging can read what the module actually did.
  var stats = {
    attached: false,
    keydowns: 0,
    silenced: 0, // scope read 'off' on this keydown (a loaded module, silenced)
    silent: 0, // the key itself is silent (chord / non-character / IME)
    outOfScope: 0,
    throttled: 0,
    plays: { click: 0, delete: 0, enter: 0, space: 0 },
    synth: { click: 0, delete: 0, enter: 0, space: 0 },
    broken: [], // sound names whose MP3 failed to load — synth from then on
    loadedFiles: 0, // sounds whose fetch landed + pool built (4 when all is well)
  }

  // --------------------------- the preference ---------------------------

  /** Read the pref on EVERY keydown — a change in another tab applies instantly,
   *  and 'off' silences a module that is already loaded. Missing/unknown = off. */
  function readScope() {
    try {
      var v = W.localStorage.getItem(PREF_KEY)
      return v === 'notes' || v === 'everywhere' ? v : 'off'
    } catch {
      return 'off'
    }
  }

  // --------------------------- the key rules ---------------------------

  /** The keydown → sound map (Scribo's chapter-editor rules + the plan's IME law).
   *  Pure: no DOM, no state — returns 'enter' | 'delete' | 'space' | 'click' | null. */
  function resolveKey(e) {
    if (!e || typeof e.key !== 'string' || e.key.length === 0) return null
    if (e.ctrlKey || e.metaKey || e.altKey) return null // any chord is silent
    if (e.isComposing) return null // IME composition never sounds
    if (e.key === 'Enter') return 'enter'
    if (e.key === 'Backspace' || e.key === 'Delete') return 'delete'
    if (e.key === ' ') return 'space'
    if (e.key.length === 1) return 'click'
    return null // Escape, arrows, Tab, Home… — non-character keys stay silent
  }

  /** Is this target an editable surface (the 'everywhere' scope)? */
  function isEditable(t) {
    if (!t || typeof t !== 'object') return false
    if (t.isContentEditable) return true // covers descendants of a contenteditable
    if (t.tagName === 'TEXTAREA') return true
    if (t.tagName === 'INPUT') {
      var ty = (t.getAttribute && t.getAttribute('type')) || 'text'
      return Object.prototype.hasOwnProperty.call(EDITABLE_INPUT_TYPES, ty.toLowerCase())
    }
    return false
  }

  /** Scope gate. 'off' (or anything unknown) is always false. */
  function inScope(target, scope) {
    if (!target || typeof target.closest !== 'function') return false
    if (target.closest('[data-typing-sound="off"]')) return false // the innermost opt-out wins
    if (scope === 'notes') return target.closest(NOTES_SELECTOR) !== null
    if (scope === 'everywhere') return isEditable(target)
    return false
  }

  // --------------------------- the synth fallback (ported from Scribo lib/sfx.ts, verbatim) ---------------------------

  var ctx = null

  function getCtx() {
    if (typeof W === 'undefined') return null
    if (!ctx) {
      var Ctor = W.AudioContext || W.webkitAudioContext
      if (!Ctor) return null
      try {
        ctx = new Ctor()
      } catch {
        return null
      }
    }
    if (ctx.state === 'suspended') {
      var r = ctx.resume()
      if (r && typeof r.catch === 'function') r.catch(function () {})
    }
    return ctx
  }

  /** Short mechanical "clack" — used for keys, space and delete fallbacks. */
  function synthTypeKey() {
    var audio = getCtx()
    if (!audio) return

    var t = audio.currentTime
    var duration = 0.045

    var noiseLength = Math.floor(audio.sampleRate * duration)
    var buffer = audio.createBuffer(1, noiseLength, audio.sampleRate)
    var data = buffer.getChannelData(0)
    for (var i = 0; i < noiseLength; i++) {
      data[i] = (Math.random() * 2 - 1) * (1 - i / noiseLength)
    }
    var src = audio.createBufferSource()
    src.buffer = buffer
    var bp = audio.createBiquadFilter()
    bp.type = 'bandpass'
    bp.frequency.value = 1900
    bp.Q.value = 0.8
    var gain = audio.createGain()
    gain.gain.setValueAtTime(0.5, t)
    gain.gain.exponentialRampToValueAtTime(0.001, t + duration)
    src.connect(bp).connect(gain).connect(audio.destination)
    src.start(t)

    var osc = audio.createOscillator()
    osc.type = 'triangle'
    osc.frequency.setValueAtTime(170, t)
    osc.frequency.exponentialRampToValueAtTime(90, t + 0.03)
    var oGain = audio.createGain()
    oGain.gain.setValueAtTime(0.35, t)
    oGain.gain.exponentialRampToValueAtTime(0.001, t + 0.035)
    osc.connect(oGain).connect(audio.destination)
    osc.start(t)
    osc.stop(t + 0.04)
  }

  /** Classic carriage-return bell — used for the Enter fallback. */
  function synthTypeReturn() {
    var audio = getCtx()
    if (!audio) return

    var t = audio.currentTime
    var strike = function (freq, at, peak, decay) {
      var osc = audio.createOscillator()
      osc.type = 'sine'
      osc.frequency.value = freq
      var gain = audio.createGain()
      gain.gain.setValueAtTime(0.0001, at)
      gain.gain.exponentialRampToValueAtTime(peak, at + 0.005)
      gain.gain.exponentialRampToValueAtTime(0.0001, at + decay)
      osc.connect(gain).connect(audio.destination)
      osc.start(at)
      osc.stop(at + decay + 0.02)
    }

    strike(1318, t, 0.25, 0.55) // E6
    strike(1975, t + 0.002, 0.18, 0.45) // B6
    strike(2637, t + 0.004, 0.12, 0.35) // E7
    strike(3951, t + 0.006, 0.05, 0.25) // B7

    var thump = audio.createOscillator()
    thump.type = 'triangle'
    thump.frequency.setValueAtTime(120, t + 0.05)
    thump.frequency.exponentialRampToValueAtTime(60, t + 0.1)
    var tg = audio.createGain()
    tg.gain.setValueAtTime(0.18, t + 0.05)
    tg.gain.exponentialRampToValueAtTime(0.001, t + 0.12)
    thump.connect(tg).connect(audio.destination)
    thump.start(t + 0.05)
    thump.stop(t + 0.13)
  }

  function synthFor(name) {
    stats.synth[name] = (stats.synth[name] || 0) + 1
    if (name === 'enter') synthTypeReturn()
    else synthTypeKey()
  }

  // --------------------------- the MP3 pools ---------------------------

  // One Audio element per pool slot with the FILE url + preload="auto", built at
  // module load (the module only loads when the pref is on — that IS the byte
  // budget). The browser's HTTP cache serves every element after the first of
  // each file — one wire download per sound, the plan's four-request contract
  // (proven live: a logging server sees exactly one hit per file). Sharing one
  // fetch through blob:/data: object URLs is NOT an option — Chromium's media URL
  // safety check rejects both (verified live, MEDIA_ELEMENT_ERROR). A broken file
  // (the error event — e.g. a 404) marks the whole sound broken; every later play
  // goes to the synth so typing never goes dead.
  var pools = {}
  var poolIndex = {}
  var broken = {}

  function markBroken(name) {
    if (!broken[name]) {
      broken[name] = true
      stats.broken.push(name)
    }
  }

  function buildPools() {
    Object.keys(SOUND_URLS).forEach(function (name) {
      pools[name] = []
      poolIndex[name] = 0
      var Ctor = W.Audio
      if (typeof Ctor !== 'function') return markBroken(name) // no Audio in this world — the synth owns it
      for (var i = 0; i < (POOL_SIZES[name] || 1); i++) {
        try {
          var el = new Ctor(SOUND_URLS[name])
          el.preload = 'auto'
          el.setAttribute('data-sound', name) // the element's own name tag (test recorders read it)
          el.addEventListener('error', function () { markBroken(name) })
          pools[name].push(el)
        } catch {
          /* a world where `new Audio` throws — the synth owns this sound */
        }
      }
      if (pools[name].length > 0) stats.loadedFiles++
    })
  }

  function takeFromPool(name) {
    if (broken[name]) return null
    var pool = pools[name]
    if (!pool || pool.length === 0) return null
    var el = pool[poolIndex[name] % pool.length]
    poolIndex[name] = (poolIndex[name] + 1) % pool.length
    return el
  }

  /** Play a sound by name ('click' | 'delete' | 'enter' | 'space'). Direct calls (the
   *  settings sample button, the e2e battery) are NOT throttled — the 50 ms throttle
   *  lives in the keydown listener, where auto-repeat fires. */
  function play(name) {
    if (!Object.prototype.hasOwnProperty.call(SOUND_URLS, name)) return false
    stats.plays[name] = (stats.plays[name] || 0) + 1
    var el = takeFromPool(name)
    if (!el) {
      synthFor(name)
      return true
    }
    try {
      try {
        el.currentTime = 0 // restart cleanly (Scribo's law) — a pool miss just plays from wherever it sat
      } catch {
        /* not loaded yet — play() still starts from the top */
      }
      el.playbackRate = 1 + (Math.random() * 0.07 - 0.035) // ±0.035 — never the same clack twice
      el.volume = 1
      var p = el.play()
      if (p && typeof p.catch === 'function') p.catch(function () { synthFor(name) })
    } catch {
      synthFor(name)
    }
    return true
  }

  // --------------------------- the listener ---------------------------

  var lastPlayAt = 0
  var attached = false

  function onKeydown(e) {
    stats.keydowns++
    var scope = readScope() // read on EVERY keydown — instant cross-tab apply
    if (scope === 'off') {
      stats.silenced++
      return
    }
    var name = resolveKey(e)
    if (!name) {
      stats.silent++
      return
    }
    if (!inScope(e.target, scope)) {
      stats.outOfScope++
      return
    }
    var now = Date.now()
    if (now - lastPlayAt < THROTTLE_MS) {
      stats.throttled++ // the auto-repeat patter: one sound per 50 ms
      return
    }
    lastPlayAt = now
    play(name)
  }

  /** Attach the ONE document keydown listener (capture phase — see the contract).
   *  Idempotent: a second call is a no-op. */
  function ensure() {
    if (attached) return api
    try {
      W.document.addEventListener('keydown', onKeydown, true)
      attached = true
    } catch {
      attached = false
    }
    stats.attached = attached
    return api
  }

  buildPools()
  var api = { ensure: ensure, play: play, resolveKey: resolveKey, inScope: inScope, stats: stats }
  W.hibanaTypingSound = api
  ensure() // the module only loads when the pref is on (or the sample button asked) — arm immediately
})()
