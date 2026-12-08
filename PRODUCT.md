# AiHub

## Platform
Windows desktop first, confirmed by the user on 2026-12-08.
Preserve cross-platform source; other desktop binaries follow later.

## Purpose
One local model entry point for coding agents and IDEs, including Codex,
Antigravity and Cursor. Route simpler work to economical models, difficult
work to capable models, and escalate when execution fails.

## Stack
Reuse Magpie's Go backend, Wails shell and existing HTML/CSS/JavaScript UI.
Reuse Cursor BYOK's Rust server for native Cursor protocol adaptation.
Preserve licenses and provenance. Use a separate product identity, state
directories and port.

## Workflows
Connect a model pool, explicitly choose capable/economical/classifier models,
create AiHub Auto, then connect detected clients to the logical model.
Keep client configuration recovery and show actionable errors.

## Constraints
Keep installed applications and their data intact. Verify client versions
individually. Do not promise universal compatibility or savings percentages
without testing. Include routing, summaries, retries and cache transitions
in measured task cost.
