# IL2CPP analysis

## Verified

- Reference build is x86 PE32, Unity `2022.3.62f2` (verified from `AutoPro250.exe` and `UnityPlayer.dll` version resources).
- `GameAssembly.dll` is a native x86 PE, consistent with IL2CPP AOT code; `global-metadata.dat` begins with IL2CPP sanity value `0xFAB11BAF` and metadata format version 31.
- `ScriptingAssemblies.json` names `Assembly-CSharp`, `GUPS.Obfuscator`, `GUPS.Serialization.Json`, and Unity engine modules. These are assembly-name metadata only.
- No reference binary was executed. No DLL was loaded for execution.

## Not recovered

- No class, field, method, enum, interface, namespace, native address mapping, or call graph was reconstructed from `GameAssembly.dll` or `global-metadata.dat`.
- Metadata version and assembly names do not contain method implementations and do not prove that source code was recovered.
- Cpp2IL, Il2CppDumper, and Ghidra are unavailable on this machine. No tool was installed; static native decompilation and metadata-driven method analysis remain unverified.
- The reference's `GUPS.Obfuscator` assembly name was observed. Its protection behavior was not bypassed or analyzed.

## Next analysis needed

Use an approved local IL2CPP analysis toolchain against copies of the two IL2CPP files in a scratch area, preserving the reference archive. Record tool/version and hashes, extract metadata only, and label all generated C# as reconstructed metadata or pseudocode. Native method bodies and mapping should be claimed only if independently validated.
