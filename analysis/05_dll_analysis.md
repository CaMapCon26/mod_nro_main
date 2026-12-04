# Reference DLL analysis

Eight DLL entries were identified by filename and PE headers. All PE binaries are x86 except the x64 SQLite interop copy. “Role” is a format/name-based classification, not a validated runtime trace.

| DLL | Type/runtime | Observed role or dependency | Evidence / limitations |
|---|---|---|---|
| `UnityPlayer.dll` | Native Unity PE32, x86 | Unity player runtime | File version confirms Unity `2022.3.62f2`; not loaded or executed |
| `GameAssembly.dll` | Native PE32, x86 | IL2CPP AOT game code | Paired with IL2CPP metadata v31; method bodies not disassembled |
| `baselib.dll` | Native PE32, x86 | Unity native support library (inferred from role/name) | No export/dependency graph parsed |
| `DotNetZip.dll` | Managed/mixed CLI, x86; assembly `DotNetZip` | ZIP/archive support library | Identity only; no methods inspected |
| `Newtonsoft.Json.dll` | Managed/mixed CLI, x86; assembly `Newtonsoft.Json` | JSON support library | Identity only; no methods inspected |
| `System.Data.SQLite.dll` | Managed/mixed CLI, x86; assembly `System.Data.SQLite` | SQLite ADO.NET provider | Identity only; no method/dependency graph inspected |
| `SQLite.Interop.dll` (x64 copy) | Native PE32+, x64 | SQLite native interop for 64-bit process | Architecture only; not loaded |
| `SQLite.Interop.dll` (x86 copy) | Native PE32, x86 | SQLite native interop for 32-bit process | Architecture only; not loaded |

## Compatibility and reuse

- No reference DLL was copied into the target. Unity engine libraries are version/platform coupled; SQLite and helper libraries also require license, version, and deployment review before any reuse.
- Target uses Go's `modernc.org/sqlite` and has no C++ plugin. The existence of a native interop DLL does not demonstrate a performance advantage over the target.
- `GUPS.Obfuscator` appears as a managed assembly name in `ScriptingAssemblies.json`, but is not one of the eight top-level DLLs identified above. Its code/protection was not analyzed or bypassed.
- Exported native functions, imported functions, managed references, license terms, ABI details, and dependency closure remain UNKNOWN because no PE/IL analysis tool is installed.
