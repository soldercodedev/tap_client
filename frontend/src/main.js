// TAP Beta Client frontend (single page). Talks to the Go backend through the Wails bindings on
// window.go.main.App, and drives window chrome through window.runtime.
//
// The UI is two pieces: a hero that shows the single thing that needs attention right now, and
// three standing rows (account, folder, sharing) that never move. Buttons declare a data-act and
// are dispatched by one delegated listener, so re-rendering the hero never re-binds a handler.

const App = () => window.go.main.App
const rt = () => window.runtime

const $ = (id) => document.getElementById(id)
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
const esc = (s) => (s || '').replace(/[&<>]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' }[c]))

// --- splash overlay ---
function showSplash(msg) {
  const s = $('splash')
  if (s) s.classList.remove('hidden')
  if (msg) { const m = $('splash-msg'); if (m) m.textContent = msg }
}
function hideSplash() {
  const s = $('splash')
  if (s) s.classList.add('hidden')
}

let toastTimer = null
function toast(msg, kind) {
  if (!msg) return
  const t = $('toast')
  t.textContent = msg
  t.className = 'show ' + (kind || '')
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { t.className = t.className.replace('show', '').trim() }, 3200)
}

// --- hero ---------------------------------------------------------------------------------

// mdLite renders the small markdown subset the changelog actually uses: "**bold**", "- " bullets,
// and plain paragraphs. Headings are dropped because the hero already states the version.
// Everything is escaped first, so a changelog can never inject markup.
function mdLite(src) {
  const inline = (s) => esc(s).replace(/\*\*(.+?)\*\*/g, '<b>$1</b>')
  const out = []
  let inList = false
  const closeList = () => { if (inList) { out.push('</ul>'); inList = false } }
  for (const raw of String(src || '').split('\n')) {
    const line = raw.trim()
    if (!line) { closeList(); continue }
    if (line.startsWith('#')) continue
    if (line.startsWith('- ') || line.startsWith('* ')) {
      if (!inList) { out.push('<ul>'); inList = true }
      out.push('<li>' + inline(line.slice(2)) + '</li>')
      continue
    }
    closeList()
    out.push('<p>' + inline(line) + '</p>')
  }
  closeList()
  return out.join('')
}

// versionJump renders "installed -> available" with the target highlighted.
const versionJump = (from, to) =>
  `<span class="v-from">${esc(from)}</span><span class="v-arr">&rarr;</span><span class="v-to">${esc(to)}</span>`

// hero builds the card. o.action / o.action2 are {act, label, cls}; o.titleHTML wins over o.title.
function hero(o) {
  const btn = (b) => b
    ? `<button class="btn ${b.cls || 'ghost'} lg" data-act="${b.act}">${esc(b.label)}</button>`
    : ''
  const actions = (o.action || o.action2)
    ? `<div class="hero-actions">${btn(o.action)}${btn(o.action2)}</div>`
    : ''
  const news = o.news
    ? `<div class="whatsnew">
         <div class="wn-h">${esc(o.newsTitle || "What's new")}</div>
         <div class="wn-b">${mdLite(o.news)}</div>
       </div>`
    : ''
  return `<div class="hero${o.kind ? ' ' + o.kind : ''}">
    <div class="hero-main">
      ${o.eyebrow ? `<div class="hero-eyebrow">${esc(o.eyebrow)}</div>` : ''}
      <div class="hero-title">${o.titleHTML || esc(o.title)}</div>
      ${o.sub ? `<div class="hero-sub">${esc(o.sub)}</div>` : ''}
    </div>
    ${actions}
    ${news}
  </div>`
}

// heroFor picks the one state worth showing, most blocking first: you cannot install an update
// before signing in, reaching the portal, being in the beta, and having a WoW folder.
function heroFor(s) {
  if (!s.loggedIn) {
    return hero({
      eyebrow: 'Welcome',
      title: 'Sign in to get started',
      sub: 'Beta access is granted through the community Discord.',
      action: { act: 'login', label: 'Sign in with Discord', cls: 'primary' },
    })
  }
  if (!s.connected) {
    return hero({
      kind: 'warn',
      eyebrow: 'Offline',
      title: 'Cannot reach the portal',
      sub: s.statusMessage || 'Check your connection, then try again.',
      action: { act: 'refresh', label: 'Try again' },
    })
  }
  if (!s.betaAllowed) {
    return hero({
      kind: 'warn',
      eyebrow: 'No access yet',
      title: 'Not in the beta',
      sub: 'Join the community Discord to get access, then check again.',
      action: { act: 'portal', label: 'Open web portal' },
    })
  }
  if (!s.wowPathValid) {
    return hero({
      eyebrow: 'One-time setup',
      title: 'Where is World of Warcraft?',
      sub: 'Point the client at your _retail_ folder so it can install the addon.',
      action: { act: 'detect', label: 'Auto-detect', cls: 'primary' },
      action2: { act: 'browse', label: 'Browse' },
    })
  }
  if (s.addonUpdateAvail) {
    const fresh = !s.addonInstalled
    return hero({
      eyebrow: fresh ? 'Ready to install' : 'Update available',
      titleHTML: fresh ? `<span class="v-to">${esc(s.addonLatest)}</span>` : versionJump(s.addonInstalled, s.addonLatest),
      sub: fresh
        ? 'The platform is not installed in this folder yet.'
        : 'Your settings and run history are left untouched.',
      action: { act: 'update-addon', label: fresh ? 'Install now' : 'Update now', cls: 'primary' },
      action2: s.clientUpdateAvail ? { act: 'update-client', label: 'Update client' } : null,
      news: s.changelog,
    })
  }
  if (s.clientUpdateAvail) {
    return hero({
      eyebrow: 'Client update available',
      titleHTML: versionJump(s.clientVersion, s.clientLatest),
      sub: 'Your addon build is already current.',
      action: { act: 'update-client', label: 'Update client', cls: 'primary' },
    })
  }
  // Nothing to do: stay quiet, but show what the installed build brought rather than leaving
  // most of the window empty.
  return hero({
    kind: 'calm',
    titleHTML: `<span class="ok-check">&#10003;</span> ${s.addonLatest ? 'Up to date' : 'Connected'}`,
    sub: s.addonLatest ? `Build ${esc(s.addonLatest)} is installed.` : 'No build has been published yet.',
    news: s.changelog,
    newsTitle: `What's new in ${s.addonLatest}`,
  })
}

// --- standing rows ------------------------------------------------------------------------

// shareSub explains the toggle when it is off and reports contribution when it is on.
function shareSub(s) {
  if (!s.shareLogs) return 'Off. Turn on to upload your Mythic Ledger runs hourly, when they change.'
  if (!s.savedVarsFound) return 'No run log yet. Play a key, then /reload or log out so WoW saves it.'
  if (!s.lastLogUpload) return `Run log found, saved ${s.savedVarsModified}. Not shared yet.`
  const runs = s.runsShared ? `, ${s.runsShared} runs` : ''
  return `${s.uploadCount} logs${runs} shared. Last ${s.lastLogUpload}.`
}

function renderRows(s) {
  const acctOK = s.loggedIn && s.betaAllowed
  $('acct-dot').className = 'dot' + (acctOK ? ' ok' : s.loggedIn ? ' warn' : '')
  $('acct-sub').textContent = s.loggedIn
    ? `${s.userName} · ${s.betaAllowed ? 'beta tester' : 'not in the beta yet'}`
    : 'Not signed in. Beta access comes from the community Discord.'
  const ab = $('acct-btn')
  ab.textContent = s.loggedIn ? 'Sign out' : 'Sign in'
  ab.dataset.act = s.loggedIn ? 'logout' : 'login'

  $('path-dot').className = 'dot' + (s.wowPathValid ? ' ok' : '')
  const pt = $('path-text')
  pt.textContent = s.wowPath || 'Not set'
  pt.className = 'rs mono' + (s.wowPathValid ? '' : ' unset')

  $('share-dot').className = 'dot' + (s.shareLogs ? ' ok' : '')
  $('tg-share').checked = s.shareLogs
  $('share-sub').textContent = shareSub(s)
  $('share-now').style.display = s.shareLogs && s.savedVarsFound ? '' : 'none'
}

// --- window sizing ------------------------------------------------------------------------

// The hero is one quiet line when there is nothing to do and several times that when a changelog
// is showing. Rather than sizing the window for the tallest state and leaving a dead zone in the
// calm one, it fits itself to its content. If the tester drags the window edge we stop for the
// session, so we never fight a size they chose.
const CHROME_H = 44 + 26 + 2 // header + footer + the window's 1px top and bottom border
const FLOOR_H = 300
let lastFitH = 0
let autoFit = true

// naturalHeight is what the content column actually needs. scrollHeight is no use here: it never
// reports less than the visible height, so it can never tell us to shrink.
function naturalHeight(content) {
  const kids = content.children
  if (!kids.length) return 0
  const top = content.getBoundingClientRect().top
  const bottom = kids[kids.length - 1].getBoundingClientRect().bottom
  const padBottom = parseFloat(getComputedStyle(content).paddingBottom) || 0
  return Math.ceil(bottom - top + content.scrollTop + padBottom) + 1 // +1 so no scrollbar appears
}

async function fitWindow() {
  if (!autoFit || !window.runtime) return
  const content = document.querySelector('.content')
  if (!content) return
  const ceiling = Math.max(FLOOR_H, (window.screen.availHeight || 1080) - 80)
  const want = Math.min(Math.max(naturalHeight(content) + CHROME_H, FLOOR_H), ceiling)
  try {
    if (await rt().WindowIsMaximised()) return
    const cur = await rt().WindowGetSize()
    // A height we did not set means the tester resized by hand; leave the window alone after that.
    if (lastFitH && Math.abs(cur.h - lastFitH) > 2) { autoFit = false; return }
    if (Math.abs(cur.h - want) <= 2) { lastFitH = cur.h; return }
    rt().WindowSetSize(cur.w, want)
    lastFitH = want
  } catch (e) {
    // runtime not attached yet - the next render tries again
  }
}

function render(s) {
  $('footer-ver').textContent = 'v' + s.clientVersion
  $('hero').innerHTML = heroFor(s)
  renderRows(s)
  requestAnimationFrame(fitWindow) // measure only after the new markup has been laid out
}

// refresh() reads the cached state and renders. Returns true on success.
async function refresh() {
  try {
    render(await App().GetState())
    return true
  } catch (e) {
    return false // bindings not attached yet
  }
}

async function act(promise, pending) {
  if (pending) toast(pending)
  try {
    const r = await promise
    if (r && r.message) toast(r.message, r.ok ? 'ok' : 'err')
    await App().Refresh()
  } catch (e) {
    toast(String(e), 'err')
  }
  refresh()
}

// --- actions ------------------------------------------------------------------------------

// Every clickable declares data-act; one delegated listener dispatches. Re-rendering the hero
// therefore never needs to re-attach anything.
const ACTIONS = {
  min: () => rt().WindowMinimise(),
  close: () => rt().Quit(),
  refresh: () => act(App().Refresh(), 'Checking...'),
  logout: () => act(App().Logout(), 'Signing out...'),
  detect: () => act(App().AutoDetectWoW(), 'Detecting WoW...'),
  browse: () => act(App().BrowseWoW(), null),
  'update-addon': () => act(App().UpdateAddon(), 'Installing addon...'),
  'update-client': () => act(App().UpdateClient(), 'Updating client...'),
  'share-now': () => act(App().ShareLogNow(), 'Sharing run log...'),

  portal: async () => {
    const s = await App().GetState()
    App().OpenURL(s.serverURL)
  },

  // Login holds the splash while the browser sign-in runs, so no transient "cannot reach the
  // portal" hero flashes underneath.
  login: async () => {
    showSplash('Waiting for you to sign in with Discord in your browser...')
    try {
      const r = await App().Login()
      if (r && r.message) toast(r.message, r.ok ? 'ok' : 'err')
      await App().Refresh()
    } catch (e) {
      toast(String(e), 'err')
    }
    await refresh()
    hideSplash()
  },
}

function initEvents() {
  document.addEventListener('click', (e) => {
    const el = e.target.closest('[data-act]')
    if (!el) return
    const fn = ACTIONS[el.dataset.act]
    if (fn) fn()
  })
  $('tg-share').onchange = (e) =>
    act(App().SetShareLogs(e.target.checked), e.target.checked ? 'Enabling...' : 'Disabling...')
}

async function boot() {
  initEvents()
  // Wait for the Wails bindings + first state snapshot (up to ~4s).
  const start = Date.now()
  while (Date.now() - start < 4000) {
    if (await refresh()) break
    await sleep(150)
  }
  // One network refresh so login state + latest version are current before we reveal the app
  // (capped so we never sit on the splash if the portal is slow/unreachable).
  await Promise.race([App().Refresh().catch(() => {}), sleep(2500)])
  await refresh()
  hideSplash()
  setInterval(refresh, 8000)
}

window.addEventListener('DOMContentLoaded', boot)
