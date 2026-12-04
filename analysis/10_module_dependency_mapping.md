# Module dependency mapping

```text
Wails frontend (HTML/CSS/JS)
        │ bound App methods + events
        ▼
App composition root (main.go, app.go, app_control.go)
        ├── account.Service ── storage.Store (SQLite)
        │          └── crypto.PasswordVault (AES-GCM + Windows DPAPI)
        ├── launcher.Runner ── Win32 window helpers / os/exec
        │          └── Unity client credential named pipe (worktree change, unverified)
        ├── socket.Server ◄──► Unity client TCP control/telemetry
        ├── upskh.Manager ── socket command sender/session reader
        ├── updater
        └── chung (paths, defaults, logger)
```

| Source | Depends on | Called by / consumed by | Contract and risk |
|---|---|---|---|
| `main.go` | Wails, app | Desktop bootstrap | Embedded frontend and App method binding; Windows/WebView2 packaging. |
| `app.go`, `app_control.go` | All domain modules | Wails frontend | Composition root; API method naming is mirrored in JS. |
| `src/account` | storage, crypto | App | Account IDs must remain consistent with vault IDs during delete/reset/import. Cross-file DB/vault operations need crash recovery. |
| `src/storage` | modernc SQLite | account, app, launcher | `Users`/`SettingView` schema and SQLite WAL; runtime file protected by .gitignore. |
| `src/crypto` | Go crypto, x/sys/windows | account; launcher via callback | AES envelope/version and DPAPI key format; platform build tags. Legacy 3DES decrypt only for migration. |
| `src/launcher` | storage, chung, Win32 APIs, os/exec | app | Command-line contract must match client argument parser. Password transport must not regress to plaintext arguments. |
| `client_unity/Assets/Scripts` | Unity Mono APIs | Built game client | Local pipe and TCP wire contracts are cross-language integration points. |
| `src/socket` | net, chung | app, client, upskh | TCP defaults to loopback; `allowLAN` binds `0.0.0.0` and needs explicit firewall/auth policy. |
| `src/upskh` | socket/session state | app/frontend | Worker lifecycle and per-session cancellation must stay race-safe. |
| `src/updater` | net/http, archive/zip | app/frontend | URL trust, redirect behavior, path containment, and preservation of user data. |
| `frontend` | Wails generated bindings, DOM, browser APIs | user | API changes require UI updates; clipboard API is environment-dependent. |

## Reference relationships

The reference is an x86 IL2CPP Unity player with two managed helper executables and SQLite-compatible account/settings table names. No verified helper IPC or method dependencies were recovered, so no reference-to-target method mapping is claimed. Target Mono source cannot consume the reference's native IL2CPP `GameAssembly.dll` as a managed library.
