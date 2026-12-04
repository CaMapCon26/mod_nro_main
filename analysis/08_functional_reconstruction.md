# Functional reconstruction

**Evidence rule:** target flows below are supported by the source tree. Reference behavior is marked UNKNOWN unless supported by binary metadata or an explicit file/schema. PE names and assembly names are not treated as proof of behavior.

## A. Account manager

| Action | Target flow / result | Reference evidence | Target status |
|---|---|---|---|
| Add one | Modal calls `App.AddAccount`; account service validates username/password/server/proxy and writes a `Users` row. | Managed helper named `AutoManager.exe`; no methods or workflow recovered. | Implemented in baseline; current AES/DPAPI UI changes are in progress and uncommitted. |
| Bulk import | `ParseBulkAccounts` accepts eight delimiter layouts, validates proxies, and inserts a batch transaction. | Unknown. | Implemented. |
| Change password | `ChangePassword(ids, pass, alreadyEncrypted)` updates selected accounts. | Unknown. | Implemented; ciphertext mode is being upgraded. |
| Note/proxy/list/hide | List respects hide settings; note/proxy changes, clear proxy, delete, delete-all, and reset-ID APIs are present. | Unknown. | Implemented. |
| Export/import | Encrypted password export and encrypted-mode import are present in current uncommitted work. Whole-account export was not found in the `App` API. | Unknown. | Partial. |
| Backup/recovery | SQLite data file is used; current uncommitted security migration creates a pre-migration backup. General account export/restore workflow was not found. | Reference SQLite schema is structurally compatible; no backup behavior verified. | Partial. |

## B/C. Game manager and login

- Target obtains selected/all/range accounts from SQLite and invokes `launcher.Runner`; runner tracks active PIDs, avoids duplicate title/PID launches, supports cancellation, and positions windows. No exposed close-game API was found.
- Baseline login payload is 12 process arguments; argument 9 contains HEX-encoded `id|username|password|server`. Unity `AutoController` parses that field into login state. HEX is encoding, not protection. Current uncommitted work replaces password transport with a local named-pipe reference and sends the secret bytes over the pipe; it has not passed final validation yet.
- `AutoController` waits for relogin cooldown state under `Data/Login`. Launcher prepares `Data/Rms`, version, login, and port files. Target has CAPTCHA API check/config synchronization helpers. The actual remote CAPTCHA provider was not contacted.
- Reference executable names and Unity structures are known, but login, reconnect, CAPTCHA, and process behavior remain UNKNOWN because no methods or runtime traces were recovered.

## D. Automation

- Target Go UI exposes per-session Up SKH start/stop/status; worker code is state-driven and reads session telemetry.
- Target Unity C# source has a large automation/control codebase (340 C# files under `Assets/Scripts`). Specific game features are documented by the source project, but not every class was audited in this master-project pass. The full target feature list should not be confused with verified reference parity.
- Reference has IL2CPP AOT code and a `GUPS.Obfuscator` assembly name, but no automations were reconstructed from method bodies. Feature parity is UNKNOWN.

## E. Configuration and networking

- Target settings persist in `SettingView`; app paths support `MODX_DATA_DIR` and `MODX_GAME_EXE`; socket port/history and updater URL are stored in local files/settings; CAPTCHA configuration is synchronized to files.
- Target socket protocol is local TCP with one HEX-encoded UTF-8 command/report per newline, configurable local/remote endpoint, session telemetry, command history, and boss alert/rally events.
- Reference archive has SQLite settings schema and configuration files, but values were not read. No reference TCP endpoint/protocol was verified.

## F/G. UI and other features

- Target frontend has four tabs: account manager, socket control, Up SKH automation, and app information/update. Wails exposes methods on `App`, with event callbacks for socket status, command errors, Up SKH changes, and update progress.
- Target updater downloads over HTTPS and guards archive extraction against traversal/bomb patterns. External URL opening allows HTTP(S). Both are source-verified; no network request or update was run here.
- Reference UI, dialogs, control shortcuts, resource semantics, and helper communication remain UNKNOWN. Reference files are not enough evidence to safely port particular features.

## User-flow summary and open evidence

1. Account modal/import → account service → SQLite/vault.
2. Launch action → Store query → per-account password retrieval → launcher → Unity client login.
3. Unity client → local TCP session → Go command/telemetry/boss/automation workers.
4. Settings and runtime files coordinate ports, data paths, update URL, version, resources, and login cooldown.

Required next evidence for parity: a metadata-only catalog of the reference IL2CPP and helper assemblies, then an authorized UI/runtime trace using sanitized test data. Until then, all reference feature checks outside file/schema facts remain UNKNOWN.
