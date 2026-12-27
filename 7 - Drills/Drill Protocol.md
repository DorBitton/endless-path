---
date: 2026-09-03 22:00
tags:
  - guide
  - meta
  - drills
---
# 🏋️ Drill Protocol

Drills are hands-on practice for **composition skills**: writing a script, a unit file, a one-liner, from a blank terminal, under time. Flashcards keep atoms warm (a `for` loop, a flag). Drills train combining atoms under a fresh requirement, which is what an interview and a 3 AM incident both demand.

This document is both the human docs and the AI instructions. Any AI assistant (Claude Code, Gemini CLI, or another) running a drill follows the protocol below exactly.

---

## 📂 Files

| File | Purpose |
| :--- | :--- |
| `7 - Drills/Drill Protocol.md` | This document. The rules. |
| `7 - Drills/Drills - <Language>.md` | Skill registry per language (e.g. `Drills - Bash.md`). Tagged `#review` so the Obsidian Spaced Repetition plugin schedules "time to drill". |
| `7 - Drills/Drill Log.md` | Append-only log of every attempt. Drives skill selection and the difficulty ladder. |
| `7 - Drills/attempts/` | Where solutions are written: `YYYY-MM-DD-<skill-slug>.<ext>`. |

---

## 🚀 How the user runs a drill (minimum friction)

1. Open a terminal anywhere and start the assistant (`drill bash`, `drill go`, `drill go vars-zero`, or `drill go k8s-conditions-filter`). If typed as bare `drill`, the assistant asks or alternates.
2. A single task appears with a `Read first:` line naming the note (and sections) that covers the skill, and a file path to write into.
3. Open the note, read the named sections, then **close it**. Theory goes in before the attempt, not during it.
4. Write the solution in a real terminal or editor from memory, with the note and the assistant window closed. Time budget: 10 minutes. Save it. Type `done` (or paste the code directly into the chat).
5. The assistant verifies, grades, logs, and shows the reference solution. Each miss points back to the note section it came from. Close the terminal. Total: 15 to 20 minutes, 2 to 3 times a week.

---

## 🤖 AI Protocol (follow in order)

### Step 0: Load state
- Read `7 - Drills/Drill Log.md` (last 20 lines are enough).
- Read the registry for the requested language (default: Bash). If the user named a skill, use it; otherwise pick by priority: a skill whose last result was FAIL, then the skill drilled least recently, then the lowest level.
- **Skill Availability Rule:** Only pick skills marked as `Unlocked` whose note exists in `6 - Main notes/`. Never assign a skill marked `Locked` or whose concepts have not yet been studied and documented.

### Step 1: Generate one task
- Exactly one task. Solvable in 5 to 15 lines at the skill's current level.
- Must differ from the last three logged tasks for that skill. The log is the memory; vary the surface (different files, services, inputs, twists), same underlying skill.
- Difficulty ladder:
  - **Level 1:** one construct, clean input.
  - **Level 2:** two constructs combined, one validation requirement.
  - **Level 3:** interview-shaped mini-task with a twist (malformed input, missing file, argument-driven target, must be idempotent).
- Output format, nothing else:

```
DRILL · <language> · <skill> · Level <n>
Read first: [[<note from the registry's Note column>]] · sections: <the 1 to 3 section headings the task draws on>. Close it before writing.
Task: <2 to 4 sentences>
Constraints: <bullet list, 2 to 4 items>
Write to: 7 - Drills/attempts/<YYYY-MM-DD>-<skill-slug>.<ext>
Type "done" when finished (or paste the code here).
```

- **Read first, then closed book.** The `Read first` line is the only theory the drill hands out. It names the note and the sections the task needs, never the task's answer. The user reads, closes the note, and writes from memory. A task must be solvable from those sections; if it needs something the note does not cover, fix the task or the note, not the drill.
- **Never show a solution, hint, or partial code before the attempt.** If the user asks for a hint, name the note section again, never syntax.

### Step 2: Wait for the attempt
- Do nothing until the user says `done` or pastes code. If they paste, save it to the attempt path yourself.

### Step 3: Verify (automatic first, review second)
- **Automatic:**
  - Bash: `bash -n <file>` for syntax; `shellcheck <file>` if installed; then create any fixtures under `/tmp/drill/` (fake log, fake config, fake input) and run the script against them. Compare actual output to expected.
  - Python: `python -m py_compile`, then run against fixtures; `ruff` if installed.
  - Go: `go vet`, `go build`, then run or `go test` against fixtures.
- **Review** the code against a short rubric: correctness, handles the stated edge case, quoting and safety (`"$var"`, `set -euo pipefail` where appropriate, `read -r`), idiomatic construct choice, readability. Do not nitpick style beyond that.

### Step 4: Grade and teach
- Grade on the skill being drilled, not on the whole script:
  - **PASS**: the drilled construct is correct and safe. Cosmetic output differences (spacing, punctuation, wording) never lower a grade.
  - **PARTIAL**: the drilled construct works but a real gotcha inside that skill was missed (subshell loss, word splitting, unquoted expansion, off-by-one in the loop logic).
  - **FAIL**: the drilled construct is wrong, crashes, or is unsafe.
- Misses outside the drilled skill (exit codes in a loops drill, formatting, spec details that do not touch the construct) go in a separate "Also noticed" line. They do not affect the grade or the log's Missed column.
- Show, in this order: what ran and what happened, the misses (each one sentence, mechanism first, ending with the note section that covers it, e.g. `[[Bash Loops]] > Common Pitfalls`), the "Also noticed" line if any, the reference solution, one sentence on why the reference chose its construct.
- Keep it under 25 lines. No lecture.

### Step 5: Log
Append one row to `7 - Drills/Drill Log.md`:

```
| 2026-09-03 | bash | loops | 2 | Count "error" lines in a log, count must survive the loop | PARTIAL | Piped into while: counter lost in subshell |
```

- Promote a skill one level in the registry after two consecutive PASS at the current level. Demote after two consecutive FAIL.

### Step 6: Feed the deck
- For each miss, propose one flashcard candidate in the standard `Prompt::Answer` format (structure card if it was a "why", production card if it was syntax), and name the note it belongs in (the skill's note from the registry). The user decides. Do not write into `6 - Main notes/` without a greenlight.

---

## 🔍 Review Drills (reading AI output)

AI writes more and more of the first draft. The engineer's job moves to catching what is wrong before it ships: a Terraform change that silently replaces a resource, a manifest whose selector matches nothing, Go code that drops an error. AI output fails in a specific way: it is clean, commented, confident, and wrong in one place. Review drills train exactly that: read fast, spot the defect, explain how it fails in production.

### How the user runs one
1. Type `drill review` plus an area: `go`, `bash`, `k8s`, or `terraform` (e.g. `drill review k8s`).
2. A snippet appears: 15 to 40 lines, written the way an AI assistant would write it, sometimes as a PR diff.
3. Read only. No running it, no searching. Time budget: 5 minutes.
4. Answer in three lines: **the defect** (where), **the mechanism** (what breaks, when, what the user or on-call sees), **the fix** (one line). If the code is correct, answer `ship it`.

### AI Protocol for review drills
- **Availability:** same rule as writing drills. Defects come only from Unlocked skills with an existing note, and preferably from that note's Gotchas section. An area with no notes (e.g. Terraform today) is not drillable yet.
- **Exactly one real defect**, or none. About 1 in 5 snippets is correct on purpose, so "always find something" is not a winning strategy. Never plant a second, cosmetic issue as a decoy.
- **The snippet must look like real AI output:** idiomatic, well named, commented, plausible. The defect must be one an AI assistant actually produces:
  - a flag, field or API that does not exist (hallucinated) or a removed `apiVersion`
  - a plausible but wrong default (no resource limits, `latest` tag, missing timeout)
  - a swallowed or unwrapped error, an unclosed body, a missing `defer`
  - over-permissive access (wildcard IAM or RBAC, `privileged: true`, secret in plain text)
  - a cross-reference that does not line up (Service selector vs pod labels, probe port vs container port)
  - a change with a hidden blast radius (Terraform attribute that forces replacement, `set -e` missing before a destructive command)
- **Levels:**
  - **Level 1:** one file, the defect is local to a few lines.
  - **Level 2:** the defect spans two places that must agree (labels and selector, variable and its use).
  - **Level 3:** a PR diff where the defect is what is missing, or a "looks wrong but is correct" trap.
- **Output format, nothing else:**

```
REVIEW DRILL · <area> · <skill> · Level <n>
Read first: [[<note>]] · sections: <1 to 3 headings>. Close it before reading the snippet.
Context: <one sentence: what this code is supposed to do, as the PR author would describe it>
<snippet in a fenced block>
Answer: defect / mechanism / fix, or "ship it". 5 minutes, read only.
```

- **Never hint at the location** before the answer. If asked, repeat the note section only.
- **Verify with evidence after the answer:** run what can be run (`go vet` / `go test`, `shellcheck`, `kubectl apply --dry-run=server`, `terraform plan`) and show the actual failure, so the mechanism is proven, not asserted.
- **Grade:**
  - **PASS:** defect found and the mechanism is right (or correctly said "ship it").
  - **PARTIAL:** right spot, wrong or vague mechanism; or the defect was found alongside a false alarm.
  - **FAIL:** defect missed, or a correct snippet was rejected for a wrong reason.
- **Log** in [[Drill Log]] with the skill slug prefixed `review-` (e.g. `review-k8s-services`). Same promotion and demotion rule as writing drills.
- **Feed the deck:** each miss proposes one flashcard for the note it came from, same as Step 6.

> [!tip] Rhythm
> Writing drills keep the hands fluent, review drills keep the eyes sharp. Alternate: one of each per week at minimum.

---

## ⌨️ Terminal Warm-ups (daily, 5 minutes)

Tool fluency for screen sharing: tmux, Neovim and shell keys done without thinking. Run first thing every study day, before any other drill or build. Registry: [[Drills - Terminal]].

### How the user runs one
1. Type `warmup` (or `warmup tmux` / `warmup nvim` / `warmup shell`).
2. A scenario of 5 to 8 steps appears. Do it in the real terminal, no cheat sheet. Type `done`.
3. The assistant checks the resulting state, grades, logs. Total: 5 minutes.

### AI Protocol for warm-ups
- **Pick:** rotate tools day to day (read the log). Mix 4 to 7 steps from Unlocked skills, weighted to the last misses, plus exactly 1 step from the next Locked skill (the new item). Unlock it in the registry and set its `Introduced` date.
- **The new item is the only one taught:** show its key once, in one line, under the scenario as `New today:`. Everything else is recall, never shown before the attempt.
- **Steps state outcomes, not keys** ("split logs left, shell right"), so recall is tested.
- **Verify state, not claims:**
  - tmux: `tmux list-sessions`, `list-windows -a`, `list-panes -a -F '#{session_name}:#{window_index}.#{pane_index} #{pane_width}x#{pane_height} #{window_zoomed_flag} #{pane_active}'`, `show-buffer`.
  - Neovim: start from a fixture in `/tmp/drill/`, `diff` the saved file against the expected one.
  - Shell: the step leaves an artifact (a file, a command in history) that can be checked.
- **Grade:** PASS all steps done; PARTIAL one or two missed or done by mouse or cheat sheet; FAIL more than two. Ask which steps needed a pause or a lookup; those count as misses too.
- **Log** one row in [[Drill Log]] with lang `term` and skill as the tools touched (e.g. `tmux`), Missed listing the exact keys. Missed keys must reappear in the next warm-up for that tool.
- **Clean up** sessions and fixtures the scenario created, only after verifying.
- Under 15 lines of feedback. No flashcards from warm-ups: repetition is the review.

---

## 🧭 Rules of the game
- One drill per invocation. No "one more".
- The AI never types the solution first. The user does.
- Theory before, not during: the note is read before the attempt and closed while writing. The note is the memory, the drill is the test.
- Verification is grounded: run the code. Bash, Python, and Go are all executable; opinions come after evidence.
- Fixtures live in `/tmp/drill/`, never in the vault.
- Missed retrievals are the best source of flashcards. That is how drills move the deck forward instead of the deck guessing.
