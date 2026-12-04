# Reference inventory — AutoPro250_v028

**Date:** 2026-12-04  
**Reference:** `P:\nro\code_game\AutoPro250_v028.zip`  
**Access policy:** read-only. No executable was started and no archive entry was modified.

## Archive facts

- SHA-256: `A37BC406D3C56325868855E56E2257AE05B7AFC339E64CE92DF651F8F4AF02B2`.
- ZIP central directory opens successfully and contains 6,335 entries under one top-level folder.
- `AutoPro250.exe`, `AutoManager.exe`, `ControlManager.exe`, `GameAssembly.dll`, `UnityPlayer.dll`, `global-metadata.dat`, `ScriptingAssemblies.json`, `Data/app.data`, `filegame.zip`, `data.unity3d`, and `resources.resource` are present.
- File signatures identify a UnityFS bundle (`data.unity3d`), an FSB5 resource bank (`resources.resource`), an embedded nested ZIP (`filegame.zip`, 33 entries), and a SQLite database (`Data/app.data`).
- The archive contains a user-data subtree with login records and an API-key configuration file. Only their presence and counts were inspected. Their filenames, contents, credentials, and database rows are intentionally omitted from this report.

## Binary and runtime facts

| Artifact | Verified type | Architecture / version |
|---|---|---|
| `AutoPro250.exe` | Native PE Unity player executable | x86 / PE32; Unity `2022.3.62f2` |
| `UnityPlayer.dll` | Native PE Unity runtime | x86 / PE32; Unity `2022.3.62f2` |
| `GameAssembly.dll` | Native PE, consistent with IL2CPP game code | x86 / PE32 |
| `global-metadata.dat` | IL2CPP metadata header signature `0xFAB11BAF` | Metadata format version 31 |
| `AutoManager.exe` | Managed/mixed CLI PE; assembly identity `AutoManager` | x86 / PE32; assembly version `1.0.0.0` |
| `ControlManager.exe` | Managed/mixed CLI PE; assembly identity `ControlManager` | x86 / PE32; assembly version `1.0.0.0` |

The Unity version was read from embedded file-version resources. The metadata header confirms an IL2CPP metadata format; it does not reveal source code or prove that method bodies were recovered.

## File categories

- Five EXE entries and eight DLL entries are present in the top-level application payload.
- The DLL set includes Unity/native runtime components, managed JSON/ZIP/SQLite libraries, and two native SQLite interop binaries. Specific names and classifications are recorded in `05_dll_analysis.md`.
- `filegame.zip` contains 33 entries across INI, DLL, DAT, EXE, JSON, config, resource, Unity bundle, info, and extensionless types. It was inspected as an archive listing only; its contents were not executed.
- The Unity data directory has `ScriptingAssemblies.json`, IL2CPP metadata, UnityFS and resource-bank files, plus other runtime metadata. User-data contents were not opened.

## Safety and evidence limits

- EXEs and DLLs were identified from PE headers and embedded version/assembly metadata only. They were never launched or loaded for execution.
- `Data/app.data` was checked only for the SQLite file signature. No SQL query or row read was made.
- API-key configuration and per-account login files were not opened. No credentials or account identifiers are retained in analysis outputs.
- No Cpp2IL, Il2CppDumper, Ghidra, ILSpy, dnSpyEx, or Unity asset-analysis tool is installed. No tool was installed. Class/method recovery, native call mapping, and asset extraction are therefore unverified and remain UNKNOWN.
- The names of `AutoManager.exe` and `ControlManager.exe` suggest their roles, but their runtime behavior and IPC have not been verified from method bodies or execution traces.
