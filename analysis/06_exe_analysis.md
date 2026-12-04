# Reference executable analysis

| Executable | Verified format | Version / identity | Role assessment |
|---|---|---|---|
| `AutoPro250.exe` | Native x86 PE32 | Unity `2022.3.62f2` | Unity player executable is strongly supported by matching UnityPlayer version and paired IL2CPP data directory. In-app feature behavior is not recovered. |
| `AutoManager.exe` | Managed/mixed CLI PE32 | Assembly `AutoManager`, version `1.0.0.0` | Name suggests an account manager, but UI, operations, storage, and IPC are unverified. |
| `ControlManager.exe` | Managed/mixed CLI PE32 | Assembly `ControlManager`, version `1.0.0.0` | Name suggests a control helper, but its protocol and runtime behavior are unverified. |

## Static facts

- No executable was run.
- PE headers show x86/PE32 for all three files. The two helper EXEs have CLI headers; the player EXE does not.
- The Unity player has a neighboring Unity data tree, IL2CPP metadata v31, and a matching UnityPlayer build version.
- The archive also contains local TCP/configuration assets, but their presence does not establish which executable consumes them or how they communicate.

## Unknowns

- Main windows, tabs, dialogs, buttons, workflows, process ownership, auto-start behavior, shutdown behavior, inter-process protocol, and helper executable dependencies.
- No method catalog or call graph was available because a .NET metadata/decompiler tool is not installed. Names alone are insufficient evidence to mark their behavior as confirmed.
- No runtime tracing or executable launch was performed, by design.
