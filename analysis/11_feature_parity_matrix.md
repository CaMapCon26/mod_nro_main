# Feature parity matrix

Reference behavior is **UNKNOWN** unless a file signature/schema directly verifies it. Target status is based on source inspection; “PARTIAL” means implementation is visible but this pass has not completed runtime verification.

| Feature | Reference | Target | Status | Priority |
|---|---|---|---|---|
| Account CRUD | `AutoManager.exe` exists; exact operations UNKNOWN | Add/list/change/delete/reset APIs present | PARTIAL | P1 |
| Bulk account import | UNKNOWN | Eight formats implemented | PARTIAL | P1 |
| Whole-account export/restore | UNKNOWN | No general export/restore API found | MISSING | P2 |
| Password encryption/key storage | SQLite `Users.password` column exists; algorithm UNKNOWN | HEAD uses 3DES fixed-key; AES-GCM/DPAPI vault and migration are in-progress worktree changes, unverified | PARTIAL | P0 |
| Export/import encrypted password | UNKNOWN | Current worktree has ciphertext export/import UI/API | PARTIAL | P1 |
| Game launch | Unity IL2CPP player exists; launch flow UNKNOWN | Selected/all/range launch and PID/title checks | PARTIAL | P1 |
| Game close/terminate | UNKNOWN | No exposed close-game API found | MISSING | P2 |
| Login/relogin | UNKNOWN | Unity source parses login args and has cooldown files; no end-to-end run in this analysis | PARTIAL | P0 |
| Password command-line protection | UNKNOWN | HEAD includes HEX-encoded plaintext in argument; named-pipe redesign exists in uncommitted worktree | PARTIAL | P0 |
| Multi-instance/session tracking | UNKNOWN | Multiple launches, active PID map, socket sessions | PARTIAL | P1 |
| CAPTCHA integration | UNKNOWN | CAPTCHA key check/config helpers present; provider runtime untested | PARTIAL | P2 |
| Automation | UNKNOWN | Up SKH manager plus game-client automation source | PARTIAL | P1 |
| Local control/telemetry | UNKNOWN | TCP protocol and status/session APIs present | PARTIAL | P1 |
| Config and DB schema | SQLite `Users`/`SettingView`; matching table/column shape verified | Same table/column shape in source | PARTIAL (schema match only) | P1 |
| Updater | UNKNOWN | HTTPS updater and archive safety code present | PARTIAL | P2 |
| UI flows | Helper names only; UI unknown | Four Wails frontend tabs | PARTIAL | P1 |
| Reuse reference player binaries | x86 IL2CPP / Unity 2022.3.62f2 | Unity Mono source project, same Unity release | INCOMPATIBLE (binary/runtime integration) | P3 |

## Implementation implications

- Do not copy a reference DLL or asset merely because its filename/format is recognized.
- Improve P0 security and login transport first; confirm it with tests and a client build.
- P1 parity items need reference method/UI evidence before implementation claims can be made.
- The current evidence does not justify saying the target has complete reference parity.
