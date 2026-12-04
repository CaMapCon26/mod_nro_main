# Primary project inventory — ModX ModPC

**Date:** 2026-12-04  
**Primary source root:** `P:\nro\code_game\mod_nro` (Git root: `go.mod`, `.git`)  
**Workspace root:** `P:\nro\code_game`  
**Rule:** only the primary source root is writable; the reference archive remains read-only.

## Languages, runtimes, and build systems

- **Go backend:** module `modx/hteam-modpc`, declared Go version `1.27.4`; Go + Wails v2.11.0 desktop application. SQLite uses `modernc.org/sqlite` 1.63.0 (pure Go). The project build script sets `CGO_ENABLED=0`.
- **Frontend:** HTML, CSS, and vanilla JavaScript under `frontend/`, embedded by the Go application. Wails binds the `App` methods as the frontend API.
- **Game client:** Unity project `client_unity/`, Unity `2022.3.62f2`, C# Mono/Windows standalone build. The project contains 341 C# files under `Assets` (340 under `Assets/Scripts` and one editor build script), Unity assets, metadata, packages, and project settings.
- **Native code:** no project-owned C/C++ source module was found. Go calls Win32 APIs for window operations; Unity provides its own runtime in packaged builds.
- **Build/check scripts:** `scripts/build-unity.ps1`, `scripts/tu-kiem-tra.ps1`, and `scripts/dong-goi.ps1`. The Unity script requires the matching Editor and Windows Mono support; the full check script runs Go formatting/vet/tests, JS syntax checks, C# syntax checks, then creates and checks a Windows executable.

## Repository and workspace state

- Git branch: `main`; current committed tip observed at `64c0679` (`Update gitignore for generated files`). Remote is configured as `origin`.
- The current worktree has uncommitted password-security changes from the earlier explicit request. Those files have not yet been committed as part of this master-project work. They are in-progress and their full checks must be rerun after the analysis phase.
- `Ban_Chay/`, `dist/`, and local `Data/` runtime state are not present in the source root at inventory time. No account database was opened.
- Source tree scan found about 9,900 tracked source/asset entries; Unity `Assets` contains 9,793 files, mostly Unity metadata and binary game resources. These counts describe repository files, not extracted reference data.

## Architecture and modules

The desktop manager is the composition root (`main.go`, `app.go`, `app_control.go`). It embeds the UI and initializes these Go packages:

| Module | Responsibility observed in source | Main interfaces / dependencies |
|---|---|---|
| `src/account` | Parse 8 bulk account formats; account CRUD orchestration, proxy validation, password service | `storage.Store`; password crypto |
| `src/storage` | SQLite schema and account/settings persistence | `modernc.org/sqlite`; tables `Users`, `SettingView` |
| `src/crypto` | Password envelope/vault code in current uncommitted work; legacy 3DES decryptor for migration; UTF-8 HEX codec | Go standard crypto; `x/sys/windows` for DPAPI in current work |
| `src/launcher` | Client launch orchestration, argument encoding, Win32 window discovery/placement, CAPTCHA request/config helpers | `os/exec`, Win32 APIs, `storage.Account` |
| `src/socket` | Local TCP control server, session lifecycle, command routing, telemetry parsing, boss alerts | `net`; frontend event callbacks |
| `src/upskh` | Per-session state-driven automation workers | socket command sender and session state reader |
| `src/updater` | HTTPS update download and guarded archive extraction | `net/http`, ZIP handling |
| `src/chung` | App paths, defaults, brand constants, in-memory logger | standard library |

Inter-process communication is currently split between process launch arguments and the TCP control protocol. The committed baseline passes the login payload in a HEX-encoded command-line argument. The uncommitted security work changes that payload to a random named-pipe reference and sends the secret through a local Windows named pipe; this delta has not yet passed its final check/build cycle.

## Persistence and configuration

- `Data/app.data` is SQLite. The target schema in source has `Users` (account fields) and `SettingView` (configuration rows); SQLite WAL is enabled.
- Other runtime files include port/history/update settings, CAPTCHA configuration, game resource cache, and login cooldown files. These runtime files are ignored or generated and are not part of the source inventory.
- `wails.json` defines the application name and embedded frontend directory. Unity settings and package manifests are under `client_unity/ProjectSettings` and `client_unity/Packages`.
- No database or actual account/password record was opened in the primary project.

## User-facing feature surface verified in target source

- **Account management:** add one, bulk import in 8 formats, list with hide settings, change password/note/proxy, clear proxy, delete, delete all, reset IDs.
- **Game launch/window management:** selected/all/range launch, launch cancellation, duplicate-process/window checks, titled windows, arrange windows on a fixed grid. A user-facing close-game action was not found in the exposed `App` API.
- **Control panel:** local socket start/stop/restart, command history, quick items, manual commands, zone search, session status, boss radar and optional rally.
- **Automation:** Up SKH workers per session with start/stop and state callbacks.
- **CAPTCHA:** API-key check and config sync helpers exist in source; actual third-party service behavior depends on configured endpoint and was not exercised in this inventory.
- **Updater:** configurable HTTPS source and ZIP safety checks are implemented in source; not run during inventory.
- **UI:** four HTML/JS tabs cover accounts, controls, Up SKH, and information/update.

This table describes target source, not feature parity with the reference. See `11_feature_parity_matrix.md` for the evidence/status comparison.

## Dependencies and availability

- Direct Go dependencies: Wails v2.11.0 and `modernc.org/sqlite` 1.63.0. `golang.org/x/sys` is already in `go.mod` transitively and is used by the current DPAPI work.
- No Cpp2IL, Il2CppDumper, Ghidra, ILSpy/dnSpyEx, Unity asset analysis tool, `ildasm`, or Unity Editor executable was found on PATH. The project does have the .NET 7 runtime but no .NET SDK was found. No tools were installed.
- Unity runtime binaries are generated into ignored output folders by the build scripts; source inventory did not find an existing runnable `Ban_Chay` build.

## Baseline and worktree caveat

The committed baseline uses 3DES-ECB with a fixed seed for stored passwords. The current uncommitted work adds AES-256-GCM with a DPAPI-protected key and a separate vault, migration logic, UI modes, and named-pipe login transport. The master-project analysis is documenting both the committed baseline and the current worktree; the final implementation report will state only what passes the completed checks.
