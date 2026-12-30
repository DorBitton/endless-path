---
date: 2026-09-03 22:00
tags:
  - drills
  - log
---
# Drill Log

Append-only. One row per attempt. The AI reads the tail of this file to pick the next skill and to avoid repeating a task. See [[Drill Protocol]].

| Date | Lang | Skill | Level | Task | Result | Missed |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- |
| 2026-09-03 | bash | args | 1 | Validate two arguments, usage to stderr, report copy target | PARTIAL | Omitted $1 in message; duplicated gt/lt branches instead of -ne |
| 2026-09-06 | bash | exit-status | 1 | Ping target with 1s timeout, branch on exit status | PARTIAL | Indirect $? test instead of direct 'if cmd', unquoted $1 |
| 2026-09-08 | bash | conditionals | 1 | Check path type (-f/-d) with [[ ]], stderr on miss | PASS | None |
| 2026-09-11 | bash | loops | 1 | Read hosts file line by line with read -r, numbered output, total after loop | PASS | None (also noticed: numbering started at 0, missing-file branch exits 0) |
| 2026-09-12 | bash | files-logs | 1 | Delete .log files older than 7 days in $1 with one find, print each, validate directory | PARTIAL | Two separate find runs (list, then delete) instead of -print -delete: what is printed is not guaranteed to be what is deleted |
| 2026-10-08 | bash | functions | 1 | Check regular file in function, return status, call in if | PARTIAL | Function echoed output instead of pure status return; called bare instead of inside if condition |
| 2026-10-16 | go | vars-zero | 1 | Probe health check state using zero values, package var, and short declaration | PASS | None |
| 2026-10-18 | go | numeric-types | 1 | Calculate node CPU metrics with cross-type arithmetic and bool threshold | PARTIAL | Omitted availableCores, skipping int to int64 cross-type conversion |
| 2026-10-27 | go | slices | 1 | Pre-allocate string slice with make(0, 4), append 3 items, print len and cap | PASS | None |
| 2026-12-27 | term | tmux | 1 | Incident layout: new session from inside, rename window, 3-pane split, copy-mode search and yank, zoom, second window, last-window, switch session, kill session | FAIL | Every step looked up (first warm-up). Keys: Ctrl-b :new -s, Ctrl-b , , Ctrl-b % and ", Ctrl-b [ ?text v y, Ctrl-b z, Ctrl-b c, Ctrl-b Tab, Ctrl-b s or ( ), tmux kill-session -t |
| 2026-12-27 | go | vars-zero | 1 | Deployment before/after config: package var, zero-value print, short declaration for name, reassign replicas and image | PARTIAL | Misread the task (skipped the deployment name), so := was not shown. Not a knowledge gap: := used correctly in the Oct attempt |
| 2026-12-29 | term | nvim | 1 | Config edit: delete line, open line below, ci" (new), yank line and paste at end, undo/redo, gg dd, save and quit | FAIL | Cheat sheet (help-vim) used during the attempt, steps not specified. Paste went above `# end` (P, or cursor on wrong line, instead of G then p). ci" shown on request (new item, not a miss). Recheck: dd o yy G p u Ctrl-r gg :wq |
| 2026-12-30 | term | shell, tmux | 1 | Log count: new window + rename, left/right split, mkdir then cd with Alt-. (new), rerun with !! and redirect, Ctrl-r rerun, history to file, zoom | PARTIAL | Step 1: made a new session, not a new window named `warmup` (Ctrl-b c, Ctrl-b ,). Step 4: !$ used before !! (!$ / Alt-. give the last argument, !! the whole command). Recheck: Ctrl-b c, Ctrl-b , and !! vs !$ |
| 2026-12-30 | go | strings-runes | 1 | Alert label "disk 🔥 92%": byte count, character count, each character with its starting byte position | PASS | None |
| 2026-12-29 | go | maps | 1 | Pod restart counts: make, add entries, comma-ok lookup for a zero-value key and a missing key, delete, len | PASS | None (also noticed: stale comment `// 0, false` on the api-0 line, real output is 0, true) |
