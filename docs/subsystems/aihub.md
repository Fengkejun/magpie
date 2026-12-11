# AiHub integration

AiHub is a Windows-first fork of Magpie with a bundled Cursor BYOK engine.
The Go module name stays unchanged to preserve import compatibility. Original
MIT notices stay in LICENSE and engines/cursor/LICENSE.

## User-visible behavior

The workbench links to the Chinese setup assistant at /aihub.html. The user
enters an upstream model-pool URL and key, reads its catalog, explicitly selects
capable/economical models, and saves AiHub Auto. Discovery makes no inference
calls. The classifier defaults to the economical model.

[Setup](../../internal/aihub/setup.go) creates the cursor-byok provider and the
group/aihub-auto group using the router's existing hard/easy intents and compact
rule. Hard tasks default to the capable member; simple tasks and compaction use
the economical member. Existing classification, affinity and failover semantics
continue to apply; classification consumes tokens and savings are not guaranteed.
See [Agent wiring](agent-wiring.md) for client selection and restoration.

The gateway defaults to loopback port 3435. AIHUB_ADDR overrides it; MAGPIE_ADDR
remains a legacy development override. A loopback upstream pointing to the
gateway or adapter port is rejected. Redirected catalogs are not followed with
credentials. Catalog output and errors contain no pool key.

`AiHub-cli.exe setup` reads the same pool with `--discover` or saves the explicit
model choices with `--strong`, `--fast` and optional `--classifier`. It reads the
key from `AIHUB_BYOK_KEY` or `--key-env`. Help and unknown flags use the common
command guards before any pool access; positional arguments are refused before
querying the pool or saving configuration.

## Cursor desktop adapter

The Agents page links **Cursor desktop** to `/aihub.html#cursorSetup` separately
from Cursor CLI, whose native-only entry does not configure the desktop IDE.
The tray panel keeps just the desktop name and setup link on one row after the
existing agent controls, so their expanded settings stay in place. The full
explanation stays in the window, and other panel tabs reserve no space for it.
Opening the setup page reads the routing and adapter status without starting the
adapter. A stopped or exited managed child returns `{"running":false}` for
status; certificate and connection actions still require a running child.
Start stays unavailable until AiHub Auto is saved and adapter status is known.
An unreadable or unrecognized status remains unknown, including after routing
is saved; only refresh is offered until a valid status read succeeds. Routing
metadata and adapter status load independently, so a metadata failure cannot
block a running adapter's disconnect, and a late metadata read cannot overwrite
routing saved on the page. Stop returns the same explicit `{"running":false}`
state as a stopped status read. Failed actions re-read the adapter state before
restoring controls. Certificate preparation and operations that may restart
Cursor ask for confirmation before sending the request.

[Supervisor](../../internal/aihub/cursor.go) starts engines/aihub-cursor.exe only
on explicit request, binds loopback 3436, and gives the child an independent data
directory and random management token. Its single managed model forwards to the
Go gateway's group/aihub-auto over Responses. Repeated starts update that record.

The adapter's control API requires the owner token. Browser requests reach the
existing GUI origin/auth boundary before forwarding. The setup page separately
requests certificate preparation and IDE connection; these may require system
trust and restart Cursor. No test prepares certificates or enables takeover.
Fresh adapters have takeover disabled. A private proxy snapshot proves
ownership; disconnect restores only values still matching AiHub's managed
values and preserves independent edits. An unused adapter never restarts Cursor.
Disconnect restores managed settings. Desktop shutdown attempts restoration
before terminating the owned child. An interrupted shutdown can leave recovery
necessary; reconnect/start the adapter and explicitly disconnect in that case.

This is not a claim that every version of every proprietary client works:
Magpie's adapters cover supported client configuration and protocol versions.

## Isolation, updates and packaging

Own config/cache/log folders use aihub. Windows shortcut, uninstall identity,
Run value and URL scheme are distinct from Magpie. Existing magpie:// payloads
remain understood; Windows registers aihub:// instead. No old app is removed.

The updater has no default feed. An explicitly configured AIHUB_UPDATE_FEED
(or legacy MAGPIE_UPDATE_FEED) is required, so an upstream Magpie release never
silently replaces AiHub.

[Windows build](../../scripts/build-aihub-windows.ps1) builds both Go entrypoints
and the Rust engine, preserves licenses, writes SHA-256 sums and creates a zip.
Install-AiHub.cmd installs per user. WebView2 and Windows x64 are prerequisites.
Cross-platform source is retained; other packages are not yet validated.

## Verification

The aihub package tests catalog authentication, redirect handling, loops,
validation and real gateway routing with fixture inference. GUI tests cover the
assistant's routes and framed-page guard. TestNativeAdapterLifecycle is an opt-in
packaged engine check; TestMain isolates HOME, APPDATA and agent folders.
It verifies management authentication, idempotent configuration and shutdown.

`go test -tags nogui ./internal/aihub` covers stopped/exited status without
changing process ownership. `go test -tags nogui ./internal/cli -run
'Test(AiHub|EveryRoute|HelpOnEveryCommandDoesNothing|EveryCommandRefusesUnknownFlags)'`
covers setup arguments and the route/command guards. With Playwright available,
`node --test internal/gui/tests/aihub-cursor-setup.test.cjs` covers the desktop
entry in all five workbench languages and wide/narrow layouts, panel sizing,
explicit setup/confirmation, unknown status, delayed metadata and failed-action
recovery in Chromium and WebKit. Its APIs are fixtures and never touch trust
stores or a live IDE. `AIHUB_BEFORE_FIX=1` serves the committed pre-fix setup
assets to demonstrate the original UI regressions.
