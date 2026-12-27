@AGENTS.md

# Claude Code notes

Everything above comes from `AGENTS.md`, which Codex and other agents read too. Keep shared rules there; this file holds only what is Claude Code specific.

- Full reference: `/engineering-playbook`. Starter companions: `/qspec` (high-risk specs), `/qcheck` (independent review), and the read-only `code-reviewer` subagent (`.claude/agents/code-reviewer.md`).
- Path-scoped rules live in `.claude/rules/` (for example `.claude/rules/api.md` loads only when editing matching paths).
- Hooks in `.claude/settings.json` invoke readable scripts in `.claude/hooks/` for best effort destructive-command and branch checks and task-state restoration. No `Stop` or `PostToolUse` hook is installed. Harness permissions and sandboxing remain the security boundary. Do not edit hook configuration unless the task is about hooks.
- The guard (`.claude/hooks/guard-bash.sh`) blocks `git commit` when `main` or `master` is checked out in the directory the session started in, or in the directory given with `git -C`. It checks before the command runs and does not follow `cd`: create the task branch in a separate command first, and commit in a linked worktree with `git -C <absolute worktree path> commit`. It also checks each line of a Bash heredoc as a command, so write SQL and test fixtures with the file tools.
- After compaction or on resume, `.claude/hooks/session-start.sh` prints `tasks/lessons.md` and lists each task's `todo.md`. Read the notes for your task before acting.
