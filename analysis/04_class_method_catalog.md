# Class and method catalog

## Evidence available

The reference's `ScriptingAssemblies.json` lists `Assembly-CSharp`, `GUPS.Obfuscator`, `GUPS.Serialization.Json`, and Unity engine modules. The two auxiliary executables have managed CLI headers and assembly identities `AutoManager` and `ControlManager` (both version `1.0.0.0`).

## Catalog status

| Component | Namespace/class/method data | Status |
|---|---|---|
| IL2CPP `Assembly-CSharp` | Not extracted from IL2CPP metadata | UNKNOWN |
| IL2CPP `GUPS.Obfuscator` | Assembly name only; no protection bypass attempted | UNKNOWN |
| `AutoManager.exe` | Assembly identity only; method/type metadata enumeration unavailable in installed runtime | UNKNOWN |
| `ControlManager.exe` | Assembly identity only; method/type metadata enumeration unavailable in installed runtime | UNKNOWN |
| Unity engine assemblies | Names listed by the player; engine API catalog not needed for feature reconstruction yet | UNKNOWN |

No namespace, class, field, method, enum, interface, class relationship, or native function mapping is claimed as recovered. PowerShell's installed .NET 7 runtime did not provide a usable reflection-only metadata catalog, and ILSpy/dnSpyEx/Cpp2IL/Il2CppDumper/Ghidra are not installed. No executable was launched and no analysis tool was installed.

## Reproduction requirements

Install or provide an approved metadata-only tool (for example ILSpy for the managed helper executables and a compatible IL2CPP metadata parser for `GameAssembly.dll` plus `global-metadata.dat`). The master project requires confirmation before installing analysis tools; none has been installed during this inventory. Any tool output must distinguish names/signatures from recovered source or executable logic.
