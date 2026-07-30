# Third-Party Notices

The TAP Beta Client's own source code is licensed under the **GNU General Public License,
version 2** (see [`LICENSE`](LICENSE)). This file credits the third-party material bundled with,
or used by, the client. That license does not extend to any of it.

---

## Ubuntu font

The interface renders in the Obsidian theme, which bundles the **Ubuntu** typeface at
`frontend/src/fonts/Ubuntu.ttf`. Ubuntu is Copyright 2010-2011 Canonical Ltd., licensed under the
**Ubuntu Font Licence, Version 1.0**. The full licence text sits beside the font as
[`frontend/src/fonts/UFL-Ubuntu.txt`](frontend/src/fonts/UFL-Ubuntu.txt).

## Go dependencies

Fetched at build time rather than vendored; the authoritative list is in `go.mod` / `go.sum`, or
run `go list -m -json all`. The significant ones:

| Module | Role | License |
| --- | --- | --- |
| [`github.com/wailsapp/wails/v2`](https://github.com/wailsapp/wails) | desktop app framework | MIT |
| [`golang.org/x/sys`](https://pkg.go.dev/golang.org/x/sys) | Windows registry access, for WoW detection | BSD-3-Clause |
| [`github.com/labstack/echo/v4`](https://github.com/labstack/echo), [`github.com/gorilla/websocket`](https://github.com/gorilla/websocket), and the remaining Wails transitive dependencies | asset server and dev bridge | MIT / BSD-3-Clause |

## JavaScript dependencies

The frontend is plain HTML, CSS, and one JavaScript file. [**Vite**](https://vitejs.dev) (MIT)
bundles it. Vite is a build-time dependency only and ships in no published artifact.

## Microsoft WebView2

The client renders through the **Microsoft Edge WebView2** runtime, which is installed on the
user's machine (or bootstrapped by the installer) and is not redistributed in this repository.
WebView2 is subject to its own Microsoft license terms.

## Discord

Sign-in uses the **Discord** OAuth2 API. Discord is a trademark of Discord Inc.; this project is
not affiliated with or endorsed by Discord.

## Blizzard Entertainment, Inc.

World of Warcraft and all related names and assets are the property of **Blizzard Entertainment,
Inc.** This client locates a local WoW installation and writes add-on folders into it, but bundles
and redistributes no Blizzard material. This project is not affiliated with or endorsed by
Blizzard Entertainment.

---

*If you are a rights holder for any bundled material and believe it is included in error, please
contact the author and it will be removed.*
