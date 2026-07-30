# TAP Beta Client

> ## You do not need this program.
>
> **Twisted's Addon Platform works perfectly without it.** This client does exactly two things:
> it installs **beta** builds before they reach CurseForge, and it makes sharing your Mythic Ledger
> run log one click instead of three.
>
> That is the entire feature list. It adds **nothing** in game. No extra features, no hidden
> module, no reason to run it unless you are actively helping test the add-on.

---

## You almost certainly want one of these instead

| If you want to... | Do this. No client involved. |
| --- | --- |
| **Use the add-on** | Install it from [CurseForge](https://www.curseforge.com/projects/1609931) like any other add-on. |
| **Stay on the current release** | CurseForge, again. It updates through your normal add-on manager. |
| **Help improve the scoring baselines** | Sign in at [tap.soldercode.dev](https://tap.soldercode.dev) and drag your save file onto the dashboard. See [below](#sharing-runs-without-this-client). |
| **Run unreleased beta builds and have them auto-update** | This is the one and only thing this client is for. |

If you are not in the beta, close this page and go get the add-on from CurseForge. Genuinely.

---

## Why this source is public

Companion clients ask for a lot of trust. They run outside the game, they write to your disk, and
almost nobody reads what is inside them. After reports of a popular add-on companion client being
found to contain malicious code, publishing this one's source stopped being optional.

So here it is, all of it. Every line this client runs is in this folder. Read it, build it
yourself, or do not run it at all. The add-on does not care either way, because it does not need
this program.

For the record, this client:

- **writes to exactly two places** - the add-on folders inside `Interface/AddOns/`, and its own
  `.exe` when it self-updates. It never touches `WTF/` or your saved settings.
- **verifies every download.** The portal publishes a SHA-256 for each build; the client refuses to
  install anything whose checksum does not match.
- **sends nothing unless you switch it on.** Run-log sharing is off by default.
- **has no telemetry and no analytics.** Its only background network activity is the update check
  every five minutes, plus the hourly run-log upload if you switched sharing on. With sharing off,
  that hourly job makes no network call at all.

## Heads up: this was vibecoded

It was designed and largely written with an AI assistant, then reviewed, built, and run by a human
before release. Said plainly because a program that rewrites its own executable should not be a
black box on top of being AI-written. Expect bugs, report them on the Discord, and read the source
if it matters to you - it is about a thousand lines of Go and three hundred of JavaScript.

---

## Sharing runs without this client

**You do not need the client to contribute run data.** The website takes the file directly:

1. Play a key, then `/reload` or log out so WoW writes the file to disk.
2. Find it at `WTF\Account\<ACCOUNT>\SavedVariables\TAP_MythicLedger.lua`.
3. Sign in at [tap.soldercode.dev](https://tap.soldercode.dev) and drag it onto the dashboard
   (a `.zip` of it works too).

Same destination, same attribution to your account, same effect on the scoring baselines. The
client just automates it on an hourly timer.

---

## Your run history

Whichever way you send it, the **Share run history** switch is off until you turn it on. When it is
on, the client uploads your Mythic Ledger file once an hour, and only when it has actually changed
since the last upload.

**What it sends:** the run journal you can already see in game under `/tap` - your keys, timings,
party members, and performance summaries.

**What it does not send:** raw combat logs. The add-on cannot even read them in Midnight. Nothing
you share is ever posted publicly or shown to other players. It is used to calibrate the Mythic
Ledger scoring baselines, which is the whole reason the beta exists.

You can turn it off at any time, and *Share now* uploads immediately rather than waiting for the
hourly pass.

---

## Getting started

Still here? Then you are testing beta builds, and this is the short version.

1. **Download and run it.** Windows will warn you that it is from an unrecognised publisher, since
   the app is not code-signed. Click *More info*, then *Run anyway*.
2. **Sign in with Discord.** The button opens your browser; approve it there and come back. Beta
   access is granted through the community Discord, so join it first if you have not:
   <https://discord.com/invite/pN5vYDrQ5j>
3. **Check the WoW folder.** It usually finds your install by itself. If not, click *Browse* and
   pick your `_retail_` folder, the one with `Wow.exe` in it.
4. **Click Update.** When a new build is out, the client says so and gives you one button. After it
   finishes, type `/reload` in game to load it.

It checks for new builds on launch and every five minutes after that.

---

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "Windows protected your PC" | Expected, the app is unsigned. *More info* then *Run anyway*. |
| "Couldn't find WoW automatically" | Click *Browse* and pick the `_retail_` folder containing `Wow.exe`. |
| "Not in the beta yet" | Join the Discord. Access is granted there, then hit *Check for updates*. |
| "Session expired" | Sign in again. Sessions last 90 days. |
| "No run log found yet" | Play a key, then `/reload` or log out so WoW writes the file to disk. |
| "Cannot reach the portal" | The server may be down or your connection dropped. It retries by itself. |
| Nothing happens after Update | Make sure WoW picked it up: type `/reload` in game. |

Still stuck? Ask in the Discord. Or just uninstall it and use CurseForge.

---

## Where it keeps things

Settings live at `%APPDATA%\TAP\client-config.json` - the portal address, your session token, your
WoW path, and whether sharing is on. Deleting that file resets the client and signs you out.

The add-on itself installs to `<your WoW>\_retail_\Interface\AddOns\`.

To remove the client entirely: delete the `.exe` and that config file. The add-on stays installed
and keeps working, because it never needed the client in the first place.

---

## How it is put together

| File | Role |
| --- | --- |
| `main.go` | Wails bootstrap, window options, binding |
| `app.go` | the bound API: `GetState`, `Refresh`, the actions, and the background pollers |
| `auth.go` | Discord sign-in over a one-shot loopback listener with PKCE |
| `net.go` | portal HTTP client: manifest, identity, verified download, log upload |
| `config.go` | the persisted config file |
| `paths.go` | retail-folder checks, installed-version and run-log discovery |
| `extract.go` | zip install into `AddOns`, with a zip-slip guard |
| `selfupdate.go` | in-place binary swap and relaunch |
| `detect_windows.go` / `detect_other.go` | WoW path detection; the non-Windows file is a build stub |
| `frontend/` | `index.html`, `src/main.js`, and the Obsidian stylesheet |

The UI is one hero panel showing whatever needs your attention right now, plus three rows that
never move. It sizes its own window to fit. `frontend/wailsjs/` is generated by Wails, so do not
hand-edit it.

`internal/portal/` holds the wire contract with the beta portal: the version manifest, the
identity payload, and the two upload headers. The server keeps its own copy of these types, so
neither side can break the other's build.

---

## Build it

You need [Go](https://go.dev), [Node](https://nodejs.org), and the
[Wails CLI](https://wails.io/docs/gettingstarted/installation). Windows builds also need
[NSIS](https://nsis.sourceforge.io) on PATH for the `-nsis` installer target.

```sh
wails dev                                                  # run with live reload
wails build -ldflags "-X main.Version=1.2.0"               # -> build/bin/TAPBetaClient.exe
wails build -nsis -ldflags "-X main.Version=1.2.0"         # + installer
```

`main.Version` is the only build-time input. It drives the update check and the version reported
with each run-log upload; leaving it unset produces a binary that thinks it is `0.1.0-dev`.

`main.go` embeds `frontend/dist`, a build output that is not in this repo. `wails build` and
`wails dev` create it for you. To run plain Go tooling on a fresh clone, build the frontend once
first:

```sh
cd frontend && npm ci && npm run build
```

## Test

```sh
go test ./...
```

The version-comparison tests run anywhere. The end-to-end test drives the real pipeline (sign in,
manifest, verified download, extract, installed-version read, log upload) and skips unless
`TAP_E2E_SERVER` points at a portal:

```sh
# portal started with DEV_AUTH=1, or supply a pre-issued TAP_E2E_TOKEN
TAP_E2E_SERVER=http://127.0.0.1:8099 go test ./... -run E2E -v
```

---

## Third-party

The UI uses the Ubuntu typeface (`frontend/src/fonts/Ubuntu.ttf`) under the
[Ubuntu Font Licence 1.0](https://ubuntu.com/legal/font-licence), included alongside it as
`UFL-Ubuntu.txt`. See [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) for the rest.

The client's own code is GPL-2.0, see [`LICENSE`](LICENSE).
