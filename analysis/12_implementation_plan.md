# Implementation plan

The plan preserves working Go/Wails and Unity Mono modules. Reference-only items remain discovery tasks until there is behavior evidence.

| Module / priority | Files to change or create | API/dependency | Tests / evidence | Risk and done condition |
|---|---|---|---|---|
| P0 — Password vault and migration | `src/crypto/password.go`, platform key files, `src/account/service.go`, `src/storage/users.go`, `app.go`; tests in crypto/account/storage | AES-256-GCM, DPAPI, SQLite backup, atomic JSON write | Roundtrip, nonce uniqueness, altered tag, wrong key, missing/corrupt vault, migration success/failure, no plaintext persistence | Coordinate JSON vault and SQLite row markers. Done when restart/recovery tests pass and old DB remains recoverable on every error path. |
| P0 — Login secret transport | `src/launcher/args.go`, `src/launcher/runner.go`, Windows named-pipe helper, `AutoController.cs` | One-time local named pipe, random pipe name, no secret CLI argument | Inspect actual process arguments in a helper integration test; client reads length-framed UTF-8 secret; timeout/kill behavior | Existing external client versions may not understand the pipe marker. Done when target client build and launch integration pass. |
| P1 — Account manager | `frontend/js/account_modals.js`, `frontend/js/tab_accounts.js`, `frontend/index.html`, App/service APIs | Existing Wails bindings; no new framework | Plain/encrypted input, invalid envelope rejection, ciphertext export/import, empty/copy/paste flows | Clipboard API varies by WebView; provide fallback. Done when UI actions pass with AES test vault. |
| P1 — Game process manager | `src/launcher/runner.go`, Win32 platform files, app APIs, account tab | Existing PID/title map; optional graceful shutdown IPC | Start/skip/cancel/close tests and integration with actual client | No verified reference close workflow. Design user-visible close semantics before adding destructive process termination. |
| P1 — Session/control stability | `src/socket/*`, `src/upskh/*`, frontend control tab | Existing newline-delimited HEX protocol | Session reconnect, invalid frame, concurrent close, cancellation, multi-client tests | LAN mode binds all interfaces. Done when opt-in/auth/firewall behavior is documented and safe. |
| P1 — Reference parity discovery | `analysis/03..08`, tooling approval if needed | IL2CPP metadata parser and managed metadata reader | Record tool versions/hashes, class/method catalog, sanitized UI/runtime trace | No tool is installed; approval is required before installing one. Done when each claimed feature has a method/UI/protocol artifact. |
| P2 — CAPTCHA/config/update hardening | `src/launcher/captcha_*`, `src/storage/settings.go`, `src/updater/updater.go`, UI | User-supplied endpoint/API key; HTTPS | Mock HTTP, redacted logs, URL/path validation, archive safety tests | Do not use or publish actual key values; done when failure paths do not leak settings and update preserves data. |
| P2 — Whole-account backup/export | `src/account`, `app.go`, UI | Versioned encrypted export format; no plaintext option by default | Roundtrip with anonymized account fixtures, wrong-device/key behavior | DPAPI-bound ciphertext does not travel between machines. Define a password-derived transfer format before offering cross-device import. |
| P3 — Performance work | `scripts`, instrumentation/test harness (only if a bottleneck appears) | Go benchmark/pprof and Unity Profiler | CPU, RAM/session, startup, SQLite, socket latency, goroutine lifecycle | No baseline metrics currently exist. Do not add C/C++ until a measured bottleneck warrants it. |

## Current execution order

1. Finish and verify the already-started P0 password vault, migration, and named-pipe change.
2. Run the complete Go checks and build the manager; build the Unity client only if the matching Unity Editor/Mono module is present.
3. Add/adjust account UI and tests, then verify end-to-end with dummy accounts only.
4. Audit socket LAN behavior and process/session shutdown; address only verified gaps.
5. Revisit reference feature parity when metadata/UI evidence is available.
6. Collect performance baselines before proposing optimization.
