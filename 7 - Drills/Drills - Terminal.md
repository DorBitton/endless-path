---
date: 2026-12-27 10:30
tags:
  - review
  - drills
  - terminal
---
# Drills - Terminal

Skill registry for the daily terminal warm-up: tmux, Neovim and shell keys, done from muscle memory. Read by the AI following [[Drill Protocol]] > Terminal Warm-ups. When this note shows up in Spaced Repetition reviews, it means: the warm-up is due today (it is due every study day anyway).

The goal is screen-share fluency: in an interview or an incident, no pause to remember which key splits a pane.

Levels:
* **Level 1:** Steps name the outcome plainly ("split into left and right").
* **Level 2:** Steps describe a situation and leave the keys to choose ("keep the logs visible while you fix the config").
* **Level 3:** Timed (2 minutes) and combined across tools (tmux + nvim + shell in one scenario).

Promotion rule: Two consecutive PASS at current level promotes to next level; two consecutive FAIL demotes.

Source of truth for keys: the dotfiles cheat sheets (`help-tmux`, `help-vim`) and the dotfiles configs. Keys taught here must work in that setup.

---

## 🪟 tmux

| Skill (slug) | Status | What mastery looks like | Level | Introduced |
| :--- | :---: | :--- | :---: | :--- |
| `tmux-sessions` | Unlocked | Create, name, detach, list, switch, rename and kill sessions, from outside and inside tmux | 1 | known |
| `tmux-windows` | Unlocked | Create, rename, jump to, cycle and kill windows | 1 | known |
| `tmux-panes` | Unlocked | Split both ways, move with `h/j/k/l`, zoom, kill | 1 | known |
| `tmux-copy` | Unlocked | Copy mode, vi selection, yank to clipboard, paste | 1 | known |
| `tmux-copy-search` | Unlocked | Search scrollback in copy mode (`/`, `?`, `n`) | 1 | 2026-12-27 |
| `tmux-resize-layout` | Locked | Resize panes (`Ctrl-b Ctrl-<arrow>`), cycle layouts (`Ctrl-b Space`), break a pane into a window (`Ctrl-b !`) | 1 | |
| `tmux-sync` | Locked | Type into all panes at once (`:setw synchronize-panes`) | 1 | |

## ✏️ Neovim

| Skill (slug) | Status | What mastery looks like | Level | Introduced |
| :--- | :---: | :--- | :---: | :--- |
| `nvim-basics` | Unlocked | Modes, save and quit, `hjkl w b 0 $ gg G :N`, `dd yy p o O u Ctrl-r`, `/` `n` `N` | 1 | known |
| `nvim-text-objects` | Unlocked | `ciw`, `ci"`, `di(`, `dap`, `yi{` | 1 | 2026-12-29 |
| `nvim-dot-repeat` | Locked | Make one change, repeat it with `.` on the next matches (`n.`) | 1 | |
| `nvim-substitute` | Locked | `:%s/old/new/g`, with `c` to confirm, on a visual range | 1 | |
| `nvim-visual-block` | Locked | `Ctrl-v`, insert or delete a column across lines | 1 | |
| `nvim-macros` | Locked | Record `qa ... q`, replay `@a`, `5@a` | 1 | |
| `nvim-lazyvim-nav` | Locked | Find file, grep project, go to definition, hover docs, back (LazyVim keymaps) | 1 | |

## 🐚 Shell

| Skill (slug) | Status | What mastery looks like | Level | Introduced |
| :--- | :---: | :--- | :---: | :--- |
| `shell-history` | Unlocked | `Ctrl-r` search, `!!`, `Alt-.` last argument | 1 | 2026-12-30 |
| `shell-line-editing` | Locked | `Ctrl-a`, `Ctrl-e`, `Ctrl-w`, `Ctrl-u`, `Alt-b/f`, `Ctrl-x Ctrl-e` to edit in nvim | 1 | |

Unlock order: one new skill per warm-up day, rotating tool (tmux, then nvim, then shell), taking the first Locked skill in that tool's table. Set `Introduced` to the date it was unlocked.
