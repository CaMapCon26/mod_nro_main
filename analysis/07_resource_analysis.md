# Reference resource analysis

| Resource | Signature / structure | Assessment |
|---|---|---|
| `data.unity3d` | Starts with `UnityFS`; about 112 MB | UnityFS asset bundle. Its serialized objects and assets were not parsed because Unity asset-analysis tools are absent. |
| `resources.resource` | Starts with `FSB5`; about 7.3 MB | FMOD FSB5 audio-bank signature. Individual sounds were not extracted or played. |
| `filegame.zip` | ZIP signature; 33 nested entries; about 120 MB | Nested archive with INI, DLL, DAT, EXE, JSON, config, resource, Unity bundle, info, and extensionless entries. Entry contents were not extracted or executed. |
| `ScriptingAssemblies.json` | JSON; 2,650 bytes | Assembly-name metadata lists `Assembly-CSharp`, GUPS assemblies, and Unity modules. No code bodies. |
| `global-metadata.dat` | IL2CPP sanity value `0xFAB11BAF`, format version 31 | Metadata header only; class/method catalog not recovered. |
| `Data/app.data` | SQLite signature | Schema-only inspection found `Users` (`id`, `username`, `password`, `server`, `note`, `proxy`) and `SettingView` (`column_name`, `setting_value`). `sqlite_sequence` is SQLite-managed. No rows or values were read. |
| `Data/*.ini` and user files | Nine INI entries; user-data directory present | Names/values are omitted. API-key configuration and login files were not opened. |

## Relevance to target

- Target's SQLite account/settings schema matches the reference schema shape. The target's current committed baseline uses a different storage protection level for the `password` value; see `09_architecture_recommendation.md` and the security work already in progress.
- Unity assets may contain game UI, sprites, audio, scenes, and other player resources, but contents have not been verified. Do not copy or repackage them until licensing, provenance, and target compatibility are checked.
- `filegame.zip` may contain client components. No contained executable or DLL was started or copied into the primary project.
