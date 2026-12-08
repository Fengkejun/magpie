# AiHub 0.1.0 Windows preview verification

Verified locally on Windows x64, 2026-12-08.

## Passed

- Go desktop and CLI builds, Windows product resources, Rust release engine,
  versioned ZIP and SHA-256 manifest.
- Catalog discovery/authentication, deduplication, invalid selections, credential
  redirect protection and recursive upstream rejection.
- Real gateway fixture inference: an easy task routes to the economical model;
  a hard task routes to the capable model. Existing intent/classifier routing
  regression tests also pass.
- GUI metadata, malformed JSON/unknown actions and framed-page guard.
- Functional appdir/settings suites; Windows shortcut/autostart suites and the
  relevant installation/companion/update-feed tests.
- Packaged native engine: owner-token authentication, a single managed model
  across repeated starts, status and stop. A fresh adapter requires explicit
  takeover. Existing Cursor root processes stay unchanged during the final
  start/stop smoke check.
- Rust configuration restoration: original proxy/noProxy values are restored,
  unrelated settings and independent edits are retained.
- Installed Windows desktop opens into its Chinese workbench without a WebView2
  error. The setup assistant was rendered in an isolated local web preview;
  model discovery, explicit tier selection, saving and adapter start were
  exercised through its actual buttons and APIs.

## Scope and remaining validation

No paid model inference, certificate installation or explicit IDE takeover was
performed. Actual Codex/Antigravity/Cursor conversations still need testing with
the user's selected upstream models and installed client versions. Client
discovery alone is not proof of inference compatibility.

Two inherited allocation-threshold tests fail under this Windows toolchain:
TestFoldersJoinedOnce and TestSharedCheckedReadsOnceAndKnowsUnknown. An overlay
of the original upstream source reproduces the same failures (3 allocations for
folder reads, 14 for SharedChecked). Functional suites pass with these two
allocation assertions excluded. The entire upstream repository suite was not
run; this is a development preview, not a production certification.

The design detector reports inherited workbench CSS patterns on the assistant
because it shares app.css. The assistant's rendered layout and controls were
inspected separately.

## Build / repeat

Use scripts/build-aihub-windows.ps1. Go checks run in internal/testenv's isolated
homes. To repeat the packaged native check, compile the aihub package's test
binary beside the package's engines directory, set AIHUB_NATIVE_TEST=1 and run
TestNativeAdapterLifecycle. Never enable certificate trust or takeover in an
automated smoke test on a user's active desktop.
