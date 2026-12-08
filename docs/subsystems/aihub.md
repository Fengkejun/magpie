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

## Cursor desktop adapter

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
