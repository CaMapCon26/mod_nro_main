# Architecture recommendation

## Recommended shape

Keep the current split: **Go + Wails for the desktop manager/backend, C# for Unity-bound game logic, named-pipe IPC for the one-time login secret, and local TCP for continuing game control/telemetry.** Add C/C++ only if profiling proves a bottleneck or a required Windows API cannot be maintained through Go/C#.

## Module choices

| Module | Go | C# | C/C++ DLL | Recommendation and evidence |
|---|---|---|---|---|
| Desktop UI/backend | Wails already provides Go/JS binding | Possible rewrite, but duplicates working Wails stack | No benefit | Retain Go + Wails; it already owns account/settings/launcher/socket/update APIs. |
| Account CRUD/import | Strong standard-library and SQLite support | Could reuse data but would duplicate backend | No benefit | Go remains system of record and validation layer. |
| Password crypto/key management | AES-GCM and Windows DPAPI are available; testable | Also possible but crosses process boundary | Not needed | Go owns vault and DPAPI; ciphertext stays outside account rows. |
| Game event/UI logic | Cannot access Unity object lifecycle directly | Native fit for Unity runtime | Native plugin adds ABI/build cost | Keep Unity-side game behavior in C#. |
| Process launch/window positioning | Go `os/exec` and Win32 calls already exist | P/Invoke possible but duplicates manager language | DLL unnecessary | Keep Go; pass secret with a current-user local named pipe. |
| Game control/telemetry | Go owns server/session aggregation | Unity client owns report generation | No proven performance need | Keep local TCP for ongoing reports/commands; bind loopback by default. |
| Updater | Go HTTP/ZIP handling is already present | No Unity dependency | No | Retain Go. |
| High-performance/native extension | Not demonstrated | Not demonstrated | Could help only at measured bottleneck/required ABI | Defer until profiling identifies a specific CPU/RAM/latency bottleneck. |

## Go / C# / C++ trade-offs

- **Go** fits I/O, persistence, account workflows, process coordination, local servers, and packaging. The current pure-Go SQLite avoids a native SQLite deployment dependency. The main costs are Wails/WebView2 packaging and keeping Go/Unity protocol contracts synchronized.
- **C#** fits Unity API access and game automation. It should remain inside the Unity client where game state and lifecycle are available. The target already uses Mono; the reference uses IL2CPP AOT, so binaries are not drop-in compatible.
- **C/C++ DLL** can provide direct native integration, but introduces ABI, architecture, build, signing, deployment, and crash-isolation costs. No measured target bottleneck or unavailable API justifies it currently.
- **IPC** gives a narrow contract between processes. Use a named pipe for a per-launch credential and keep TCP for established sessions. Do not send the master key, and do not put plaintext passwords in process arguments.

## Compatibility and performance

- Target and reference Unity versions are both `2022.3.62f2`; reference and target Windows clients are x86 in available metadata/build configuration. The reference IL2CPP binaries still cannot be reused as Mono project source.
- No CPU, RAM, startup, or network benchmark was collected. No optimization claim is made. Measure launch latency, per-session memory, socket fan-out, SQLite query timings, and worker goroutine counts before changing architecture.
- Keep user-data backups and data migrations separate from build/package output; never let a source build delete live account/resource data.
