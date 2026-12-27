# Claude Code spikes S1 to S5: a checklist for a person

Signalbox will install hooks into Claude Code and rely on what Claude Code does with their answers. Most of that is
documented. Some of it is not, and nobody working on Signalbox has observed it yet. This checklist settles both: you run
short Claude Code sessions in a throwaway repository, a recorder saves what each hook receives, and you write down
yes, no or "could not determine" for each question.

The answers feed the hook specification (task M2-39), the installer specification (M2-40) and the test fixtures (M2-42).
Running this checklist is gate M0-42. It resolves the open part of the review findings V4-07 (spikes before hook code),
V4-01 (recorded fixtures) and V1-18 (live sessions are run by a person, outside this checkout).

Every statement about Claude Code names the documentation page and section it comes from, or says that it is a guess. A
statement that comes up again further down can stand without its source. [Sources](#sources) lists the pages with the date
they were read. A step marked "confirm" repeats something the documentation states. Every other question is unverified, and
the spike settles it. The commands were tested on Linux with bash, against a stand-in for the `claude` program; not on
macOS. The author ran no session, so what you see wins over what this page expects.

## Who runs this and what it costs

- **A person runs it**, with their own Claude Code login. No agent runs any step, and no agent or CI job starts the
  `claude` program (decision D-16, default a). If you are an agent, stop here.
- **It spends tokens.** Each scenario is one short session. Preparation step 8 sets a cap that you watch yourself.
- **Time was not measured.** There are 61 short sessions: 38 that you attend in a terminal and 23 that run on their own.
  Allow clearly more than the hour that the plan gives this gate. You can stop after any scenario and go on another day
  in the same directories.
- **What is recorded.** A recording holds the prompt, the tool input and the tool output as they are. Work only with the
  texts of this checklist, and never paste anything private into a spike session.

Rules for the whole run:

| Rule | Why |
|---|---|
| Work only in the directories that Preparation creates. Never start a spike session in a Signalbox checkout | A checkout has development hooks of its own. Claude Code runs the hooks of every settings level, and for a tool call the most restrictive decision wins (hooks reference, "Hook locations" and "PreToolUse decision control") |
| Never add a spike hook to your own settings file or to a Signalbox checkout | The hooks come from a file passed with `--settings`, which lasts one session and writes to no file (settings page, "Settings precedence") |
| Start every session with `--setting-sources project,local`. The function `session` does it | The hooks of all levels merge, and `--settings` only adds to them (hooks reference, "Hook locations"; CLI reference, "CLI flags"). Without `user` in the list, your own settings file is not loaded |
| Never use `--bare` | It skips hooks (CLI reference, "CLI flags"), so nothing is recorded |
| In a permission dialog choose the plain **Yes** or **No**, never an option that says more, such as "Yes, and don't ask again" | That choice saves a rule in the local settings file, and can add a line to your global git excludes file (settings page, "Keep personal settings out of a repository") |
| Never start an interactive session in `bypassPermissions` mode | Accepting its warning writes a key to your own user settings file (permission modes page, "Skip all checks with bypassPermissions mode") |
| Do not use `/config`, `/model`, `/permissions` or `/autocompact` in a spike session | They can save settings, `/model` and `/autocompact` even for new sessions (commands page, "All commands") |
| Never commit, upload or paste a recording | It can hold secrets. Task M2-42 sanitises the recordings first |

Claude Code still keeps its usual records in your home directory. The transcript of each session and the prompt history go
to its own directory, and the trust you give to a folder goes to the file `.claude.json` beside it (Claude directory page,
"What's not shown" and "Explore the directory"). The checklist does not change those files. It copies the transcripts whose
paths the recordings name.

What each version adds. Below the first one, spike S2 cannot be completed.

| Feature | Needs Claude Code | Source |
|---|---|---|
| `onFailure` on a hook | 2.1.295 | Finding V4-07; hooks reference, "Command hook fields" |
| A `Hooks:` line with a duration for each command hook on a tool event, `UserPromptSubmit`, `SessionStart`, `Stop` and several others. `Notification` and `SessionEnd` have none | 2.1.296 | Hooks reference, "Debug hooks" |
| `claude -p` starts in Manual mode when nothing sets a mode, and denies what needs approval | 2.1.302 | Finding V4-01; headless page, "Auto-approve tools" |
| Code Mode, experimental | 2.1.323 | Code Mode page, "Requirements" |
| `PreSkillShellCommand` | 2.1.332 | Hooks reference, "PreSkillShellCommand" |
| `Interrupt` | 2.1.335 | Finding V4-07; hooks reference, "Interrupt" |
| `model` and `context_window` on tool events | 2.1.345 | Finding V4-07; hooks reference, "Common input fields" |

The review read the help text of version 2.1.358, and the plan names that version as the tested one.

## Preparation

Use `bash` on Linux or macOS. Type `bash` first if your shell is another one. The commands need `git`, `jq`, `python3`,
`make`, `curl`, `pgrep` and Go.

**Step 1. Open a plain terminal**, not one inside an editor or a Claude Code session, and check that no variable of an
agent is set. A hook inherits the environment (hooks reference, "Environment variables a hook inherits"), so a value that is
already there would spoil question S1-Q8.

```sh
env | cut -d= -f1 | grep -E '^(AI_AGENT|CLAUDECODE|CLAUDE_CODE_.*)$'
```

It should print nothing. If it prints a name that you set on purpose, for example for a cloud provider, note it in the
results. If it prints `AI_AGENT` or `CLAUDECODE`, open another terminal.

**Step 2. Create the directories.** `SPIKE_ROOT` holds what you throw away afterwards. It is outside your home directory
on purpose: Claude Code loads `CLAUDE.md` files from the directories above the one it starts in (memory page, "How
CLAUDE.md files load"), and finding V1-18 asks for a place with no `CLAUDE.md` or `.claude/` above it. `SPIKE_EVIDENCE`
holds the recordings and has to survive until task M2-42 has read them, so it is not in a temporary directory.

```sh
SPIKE_ROOT=$(mktemp -d /var/tmp/signalbox-spikes.XXXXXX)
SPIKE_EVIDENCE="$HOME/signalbox-spike-evidence"
mkdir "${SPIKE_ROOT:?mktemp failed}/bin" "$SPIKE_ROOT/settings" "$SPIKE_ROOT/replies"
mkdir -m 700 "$SPIKE_EVIDENCE"
```

If you see `mktemp failed`, find out why before you go on. You may choose other places. Both paths have to be absolute. Now
check them:

```sh
git -C "$SPIKE_EVIDENCE" rev-parse --is-inside-work-tree
spike_dir=$SPIKE_ROOT
while [ "$spike_dir" != / ] && [ "$spike_dir" != . ]; do
  ls -d "$spike_dir/CLAUDE.md" "$spike_dir/AGENTS.md" "$spike_dir/.claude" "$spike_dir/.git" 2>/dev/null
  spike_dir=$(dirname "$spike_dir")
done
[ "$spike_dir" = / ] || echo "SPIKE_ROOT is empty or not an absolute path: '$SPIKE_ROOT'"
```

The first command must fail with `not a git repository`. The recorder refuses a directory inside a git work tree. The
rest must print nothing.

**Step 3. Build the recorder** in the root of your Signalbox checkout, and copy it out. This is the only step that uses
the checkout. The copy of this document is where you write your answers: never fill in the one in the repository.

```sh
make recorder
cp bin/hookrecorder "$SPIKE_ROOT/bin/hookrecorder"
cp docs/manual/claude-code-spikes.md "$SPIKE_EVIDENCE/results.md"
```

**Step 4. Write the helper functions.** Paste the whole block. It writes one file and loads it.

```sh
{
  printf 'export SPIKE_ROOT=%q SPIKE_EVIDENCE=%q\n' "$SPIKE_ROOT" "$SPIKE_EVIDENCE"
  cat <<'EOF'
export SPIKE_REPO="$SPIKE_ROOT/fixture"
export SPIKE_RECORDER="$SPIKE_ROOT/bin/hookrecorder"
export SPIKE_MODEL=haiku
export SPIKE_WAIT=30
export SPIKE_CAP_USD=10
export DISABLE_AUTOUPDATER=1
export CLAUDE_CODE_DISABLE_AUTO_MEMORY=1

# Prompts that two scenarios share: two commands in a row (S4), a subagent on another model (S5).
SPIKE_TWO='Run these two shell commands, one after the other, each in its own call: echo one and then echo two. If a call is blocked, still make the next one. At the end reply with the one word finished.'
SPIKE_COST='Use the Agent tool with the model sonnet to start one general-purpose subagent in the foreground, and wait for it. Its only task is to reply with one sentence about herons. Then reply with the one word finished.'

# scenario <name>: record into a new directory of that name, with no prepared reply. If the
# name exists, nothing is set, so that the next session refuses to start.
scenario() {
  unset SIGNALBOX_RECORD_REPLY SIGNALBOX_RECORD_DIR
  mkdir -m 700 "$SPIKE_EVIDENCE/$1" || return 1
  export SIGNALBOX_RECORD_DIR="$SPIKE_EVIDENCE/$1"
  echo "recording into $SIGNALBOX_RECORD_DIR"
}

# reply <file>: the recorder answers with this prepared reply until the next scenario.
reply() {
  export SIGNALBOX_RECORD_REPLY="$SPIKE_ROOT/replies/$1"
}

# session <settings file> [arguments]: start Claude Code in the fixture repository.
session() {
  spike_settings="$SPIKE_ROOT/settings/$1"
  shift
  (cd "$SPIKE_REPO" && claude --setting-sources project,local --strict-mcp-config \
    --settings "$spike_settings" --model "$SPIKE_MODEL" \
    --debug-file "${SIGNALBOX_RECORD_DIR:?run scenario first}/debug-$(date -u +%H%M%S).log" "$@")
}

# headless <settings file> <prompt> [flags]: one run without a terminal. Prints the answer.
headless() {
  spike_settings_name=$1
  spike_prompt=$2
  shift 2
  spike_result="${SIGNALBOX_RECORD_DIR:?run scenario first}/result-$(date -u +%H%M%S).txt"
  session "$spike_settings_name" -p "$spike_prompt" --output-format json --max-budget-usd 1 "$@" > "$spike_result"
  jq -r '"answer: \(.result)"' "$spike_result"
  spent "$(jq -r '.total_cost_usd // 0' "$spike_result")"
  events
}

# spent <usd>: note what a session cost, and compare the sum with the cap.
spent() {
  echo "${SIGNALBOX_RECORD_DIR##*/} $1" >> "$SPIKE_EVIDENCE/spend.txt"
  awk -v cap="$SPIKE_CAP_USD" '
    { sum += $2 }
    END {
      printf "spent %.2f of %s USD\n", sum, cap
      if (sum >= 0.8 * cap) print "STOP: 80 percent of the cap is used"
    }' "$SPIKE_EVIDENCE/spend.txt"
}

# events: count the recordings of the current scenario by event and reply note.
events() {
  find "$SIGNALBOX_RECORD_DIR" -name '*.meta.json' -exec jq -r '"\(.event)  \(.reply)"' {} \; | sort | uniq -c
}

# timeline: the recordings of the current scenario in order of time, one line each:
# time, event, permission mode, agent type, tool or source or reason, command or text.
timeline() {
  find "$SIGNALBOX_RECORD_DIR" -name '*Z-*.json' ! -name '*.meta.json' | sort | while IFS= read -r spike_file; do
    spike_name=${spike_file##*/}
    jq -r --arg time "${spike_name%%Z-*}" '[
      ($time | sub("^.*T"; "")), .hook_event_name, (.permission_mode // "-"), (.agent_type | tojson),
      (.tool_name // .source // .reason // .notification_type // .error // "-"),
      ((.tool_input // {}) | (.command // .text // .file_path // .code // "-") | .[0:60])
    ] | @tsv' "$spike_file"
  done
}

# agent_status: how each Agent call of the current scenario ended. "completed": Claude waited for the
# subagent, so it ran in the foreground. "async_launched": it went to the background.
agent_status() {
  find "$SIGNALBOX_RECORD_DIR" -name '*-PostToolUse-*.json' ! -name '*.meta.json' \
    -exec jq -r 'select(.tool_name == "Agent") | .tool_response.status' {} \;
}

# broken: failed recordings of all scenarios. It should print nothing.
broken() {
  find "$SPIKE_EVIDENCE" -name '*Z-*.json' ! -name '*.meta.json' | while IFS= read -r spike_file; do
    jq -e . "${spike_file%.json}.meta.json" > /dev/null 2>&1 || echo "failed recording: $spike_file"
  done
}

# session_id <scenario>: the id of the first session of a scenario.
session_id() {
  jq -r .session_id "$(find "$SPIKE_EVIDENCE/$1" -name '*-SessionStart-*.json' ! -name '*.meta.json' | sort | head -n 1)"
}

# transcripts: copy every transcript that a recording names, with its subagent files.
transcripts() {
  mkdir -p -m 700 "$SPIKE_EVIDENCE/transcripts"
  find "$SPIKE_EVIDENCE" -name '*Z-*.json' ! -name '*.meta.json' -exec jq -r '.transcript_path // empty' {} \; |
    sort -u | while IFS= read -r spike_file; do
      cp -p "$spike_file" "$SPIKE_EVIDENCE/transcripts/" || echo "not copied: $spike_file"
      spike_session=${spike_file%.jsonl}
      if [ -d "$spike_session/subagents" ]; then
        mkdir -p "$SPIKE_EVIDENCE/transcripts/${spike_session##*/}"
        cp -Rp "$spike_session/subagents" "$SPIKE_EVIDENCE/transcripts/${spike_session##*/}/"
      fi
    done
}

# tokens <session id>: tokens by model from the transcripts; "ids" counts each message id once.
tokens() {
  find "$SPIKE_EVIDENCE/transcripts" -path "*$1*" -name '*.jsonl' -exec cat {} + | jq -c -s '
    [.[] | select(.message.usage?) | {id: .message.id, model: .message.model, usage: .message.usage}]
    | group_by(.model)[]
    | {model: .[0].model, lines: length, output_by_line: (map(.usage.output_tokens // 0) | add)}
      + (group_by(.id) | map(last.usage) | {
          ids: length,
          input: (map(.input_tokens // 0) | add),
          output: (map(.output_tokens // 0) | add),
          cache_read: (map(.cache_read_input_tokens // 0) | add),
          cache_creation: (map(.cache_creation_input_tokens // 0) | add)})'
}

# telemetry <file>...: cost and tokens of the printed api_request events: by model and by the part of
# Claude Code that made the request, then by model, then all together.
telemetry() {
  cat "$@" | python3 -c '
import json, re, sys
names = {"cost_usd": "cost_usd", "input_tokens": "input", "output_tokens": "output",
         "cache_read_tokens": "cache_read", "cache_creation_tokens": "cache_creation"}
empty = {"requests": 0, **dict.fromkeys(names.values(), 0)}
rows = {("all", "all"): dict(empty)}
for event in re.split(r"\n(?=\{)", sys.stdin.read()):
    if not re.search(r"\bapi_request\b", event):
        continue
    found = dict(reversed(re.findall(r"([\w.]+)[\"\x27]?: *[\"\x27]?([^\"\x27,\s}]+)", event)))
    model, source = found.get("model", "?"), found.get("query_source", "?")
    for key in (model, source), (model, "all"), ("all", "all"):
        row = rows.setdefault(key, dict(empty))
        row["requests"] += 1
        for name, short in names.items():
            number = float(found.get(name, 0))
            row[short] = round(row[short] + number, 6) if name == "cost_usd" else row[short] + int(number)
for model, source in sorted(rows):
    print(json.dumps({"model": model, "source": source, **rows[model, source]}))
'
}
EOF
} > "$SPIKE_ROOT/spike.sh"
. "$SPIKE_ROOT/spike.sh"
```

In every further terminal, load the file again with `. /var/tmp/signalbox-spikes.XXXXXX/spike.sh`, with your own path. It
holds every name that more than one block uses, except the current scenario: finish a scenario in the terminal in which you
began it. `DISABLE_AUTOUPDATER` keeps the version the same during the run, and `CLAUDE_CODE_DISABLE_AUTO_MEMORY` keeps
Claude from storing notes about the fixture (environment variables page, "Variables"). In `session`, `--strict-mcp-config`
skips the MCP servers that you have configured, and `--debug-file` writes the debug log to a file of the scenario. Some
later steps add `--mcp-config`, which loads the MCP server of a file, or `--allowedTools`, which lets the named calls run
without a prompt (CLI reference, "CLI flags"). The flags `--permission-mode`, `--output-format`, `--resume` and `--model`,
which other commands of this checklist use, are in the same section.
`haiku` is Haiku 5.5 on the Anthropic API, which supports auto mode and Code
Mode. On a cloud provider the name can mean Haiku 4.5, which supports neither: set `SPIKE_MODEL=sonnet` there (model
configuration page, "Model aliases"; permission modes page, "Eliminate permission prompts with auto mode"; Code Mode page,
"Requirements").

**Step 5. Create the fixture repository.** It has no remote, one skill, and no settings file. The first branch is called
`trunk`.

```sh
git init -q -b trunk "$SPIKE_REPO"
git -C "$SPIKE_REPO" config user.name Spike
git -C "$SPIKE_REPO" config user.email spike@example.invalid
git -C "$SPIKE_REPO" config commit.gpgsign false
mkdir -p "$SPIKE_REPO/app" "$SPIKE_REPO/spike-hooks" "$SPIKE_REPO/.claude/skills/spike-skill"
echo 'A throwaway repository for the Signalbox spikes.' > "$SPIKE_REPO/README.md"
echo 'nothing to see' > "$SPIKE_REPO/app/notes.txt"
printf '%s\n' .claude/settings.local.json .claude/worktrees/ > "$SPIKE_REPO/.gitignore"
printf '%s\n' '!`echo spike-skill`' > "$SPIKE_REPO/.claude/skills/spike-skill/SKILL.md"
cat > "$SPIKE_REPO/slow-echo.sh" <<'EOF'
#!/bin/sh
sleep 3; echo "$1"
EOF
cat > "$SPIKE_REPO/spike-hooks/hang.sh" <<'EOF'
#!/bin/sh
"$SPIKE_RECORDER" "$@"; exec sleep 600
EOF
cat > "$SPIKE_REPO/spike-hooks/crash-1.sh" <<'EOF'
#!/bin/sh
"$SPIKE_RECORDER" "$@"; echo 'spike crash with status 1' >&2; exit 1
EOF
cat > "$SPIKE_REPO/spike-hooks/crash-2.sh" <<'EOF'
#!/bin/sh
"$SPIKE_RECORDER" "$@"; printf 'panic: spike\n\ngoroutine 1 [running]:\nmain.main()\n\t/spike/main.go:4 +0x25\n' >&2; exit 2
EOF
cat > "$SPIKE_REPO/spike-hooks/wait-reply.sh" <<'EOF'
#!/bin/sh
answer=$("$SPIKE_RECORDER" "$@"); status=$?; sleep "$SPIKE_WAIT"; printf '%s' "$answer"; exit "$status"
EOF
cat > "$SPIKE_REPO/spike-hooks/rewake.sh" <<'EOF'
#!/bin/sh
"$SPIKE_RECORDER" "$@"; rounds=0
until [ -e "$SPIKE_ROOT/wake" ]; do rounds=$((rounds + 1)); [ "$rounds" -le 600 ] || exit 0; sleep 1; done
cat "$SPIKE_ROOT/wake" >&2; rm "$SPIKE_ROOT/wake"; exit 2
EOF
chmod +x "$SPIKE_REPO/slow-echo.sh" "$SPIKE_REPO"/spike-hooks/*.sh
git -C "$SPIKE_REPO" add -A
git -C "$SPIKE_REPO" commit -q -m 'chore: create the spike fixture'
git -C "$SPIKE_REPO" remote
```

The last command must print nothing. `crash-2.sh` ends the way a Go program does after a fatal error: a trace on stderr
and status 2 (finding V1-14).

**Step 6. Write the settings files.** The first registers the recorder for the fourteen candidate events of finding
V1-13. An entry without `matcher` fires on every occurrence (hooks reference, "Matcher patterns"). The hook finds the
recorder through `SPIKE_RECORDER`, because a hook inherits the environment of Claude Code.

```sh
cat > "$SPIKE_ROOT/settings/record.json" <<'EOF'
{
  "hooks": {
    "SessionStart": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" SessionStart"}]}],
    "SessionEnd": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" SessionEnd"}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" UserPromptSubmit"}]}],
    "PreToolUse": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" PreToolUse"}]}],
    "PermissionRequest": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" PermissionRequest"}]}],
    "PostToolUse": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" PostToolUse"}]}],
    "PostToolUseFailure": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" PostToolUseFailure"}]}],
    "PostToolBatch": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" PostToolBatch"}]}],
    "Stop": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" Stop"}]}],
    "StopFailure": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" StopFailure"}]}],
    "Interrupt": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" Interrupt"}]}],
    "SubagentStop": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" SubagentStop"}]}],
    "PreSkillShellCommand": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" PreSkillShellCommand"}]}],
    "Notification": [{"hooks": [{"type": "command", "command": "\"$SPIKE_RECORDER\" Notification"}]}]
  }
}
EOF
jq '.hooks | length' "$SPIKE_ROOT/settings/record.json"
```

It prints `14`. The other settings files are copies in which one event has a different hook:

```sh
# variant <file> <event> <matcher> <command> <more fields>
variant() {
  jq --arg event "$2" --arg matcher "$3" --arg command "$4" --argjson more "$5" \
    '.hooks[$event] = [{matcher: $matcher, hooks: [{type: "command", command: $command} + $more]}]' \
    "$SPIKE_ROOT/settings/record.json" > "$SPIKE_ROOT/settings/$1"
}
spike_hooks='"$SPIKE_REPO"/spike-hooks'
variant s2-timeout-unset.json PreToolUse Bash "$spike_hooks/hang.sh PreToolUse" '{"timeout": 5}'
variant s2-timeout-block.json PreToolUse Bash "$spike_hooks/hang.sh PreToolUse" '{"timeout": 5, "onFailure": "block"}'
variant s2-crash-1-unset.json PreToolUse Bash "$spike_hooks/crash-1.sh PreToolUse" '{}'
variant s2-crash-1-block.json PreToolUse Bash "$spike_hooks/crash-1.sh PreToolUse" '{"onFailure": "block"}'
variant s2-crash-2-unset.json PreToolUse Bash "$spike_hooks/crash-2.sh PreToolUse" '{}'
variant s2-crash-2-block.json PreToolUse Bash "$spike_hooks/crash-2.sh PreToolUse" '{"onFailure": "block"}'
variant s2-missing-unset.json PreToolUse Bash '"$SPIKE_ROOT"/bin/no-such-hook PreToolUse' '{}'
variant s2-missing-block.json PreToolUse Bash '"$SPIKE_ROOT"/bin/no-such-hook PreToolUse' '{"onFailure": "block"}'
variant s2-missing-exec-unset.json PreToolUse Bash "$SPIKE_ROOT/bin/no-such-hook" '{"args": ["PreToolUse"]}'
variant s2-missing-exec-block.json PreToolUse Bash "$SPIKE_ROOT/bin/no-such-hook" '{"args": ["PreToolUse"], "onFailure": "block"}'
variant s3-permission.json PermissionRequest '' "$spike_hooks/wait-reply.sh PermissionRequest" '{"timeout": 120}'
variant s3-question.json PreToolUse AskUserQuestion "$spike_hooks/wait-reply.sh PreToolUse" '{"timeout": 120}'
variant s4-idle.json Stop '' "$spike_hooks/rewake.sh Stop" '{"asyncRewake": true, "timeout": 600}'
jq '.hooks.PreToolUse = [
  {matcher: "Bash", hooks: [{type: "command", command: "\"$SPIKE_RECORDER\" PreToolUse"}]},
  {matcher: "Agent", hooks: [{type: "command", command: "SIGNALBOX_RECORD_REPLY= \"$SPIKE_RECORDER\" PreToolUse"}]}
]' "$SPIKE_ROOT/settings/record.json" > "$SPIKE_ROOT/settings/s4-subagent.json"
jq '.statusLine = {type: "command", command: "cat >> \"$SIGNALBOX_RECORD_DIR/statusline.jsonl\"; echo spike"}' \
  "$SPIKE_ROOT/settings/record.json" > "$SPIKE_ROOT/settings/s5-cost.json"
```

The fields `timeout`, `onFailure` and `asyncRewake` are described in the hooks reference ("Common fields", "Command hook
fields"), and `statusLine` on the status line page ("Manually configure a status line"). A hook with `args` is in exec form:
Claude Code starts the program itself. All other hooks here are in shell form, where `sh -c` runs the command (hooks
reference, "Exec form and shell form").

**Step 7. Write the prepared replies.** `SIGNALBOX_RECORD_REPLY` names a file whose text the recorder prints. All three
fields are required, and a file with a missing one is ignored:

```json
{"event": "PreToolUse", "stdout": "{\"continue\":false,\"stopReason\":\"spike stop\"}", "exit_code": 0}
```

```sh
# prepared <file> <event> <JSON that the hook prints>
prepared() {
  jq -n --arg event "$2" --argjson output "$3" '{event: $event, stdout: ($output | tojson), exit_code: 0}' \
    > "$SPIKE_ROOT/replies/$1"
}
prepared deny.json PreToolUse '{"hookSpecificOutput": {"hookEventName": "PreToolUse",
  "permissionDecision": "deny", "permissionDecisionReason": "The spike says no to this call."}}'
prepared deny-stop.json PreToolUse '{"continue": false, "stopReason": "The spike stops the turn.",
  "hookSpecificOutput": {"hookEventName": "PreToolUse",
  "permissionDecision": "deny", "permissionDecisionReason": "The spike says no to this call."}}'
prepared stop.json PreToolUse '{"continue": false, "stopReason": "The spike stops the turn."}'
prepared ask.json PreToolUse '{"hookSpecificOutput": {"hookEventName": "PreToolUse",
  "permissionDecision": "ask", "permissionDecisionReason": "The spike asks."}}'
prepared allow.json PreToolUse '{"hookSpecificOutput": {"hookEventName": "PreToolUse",
  "permissionDecision": "allow", "additionalContext": "The spike word is heron."}}'
prepared batch-block.json PostToolBatch '{"decision": "block", "reason": "The spike stops the loop."}'
prepared prompt-block.json UserPromptSubmit '{"decision": "block", "reason": "The spike blocks this prompt."}'
prepared permission-allow.json PermissionRequest '{"hookSpecificOutput": {"hookEventName": "PermissionRequest",
  "decision": {"behavior": "allow"}}}'
prepared permission-deny.json PermissionRequest '{"hookSpecificOutput": {"hookEventName": "PermissionRequest",
  "decision": {"behavior": "deny", "message": "The spike says no to this request."}}}'
prepared skill-deny.json PreSkillShellCommand '{"hookSpecificOutput": {"hookEventName": "PreSkillShellCommand",
  "permissionDecision": "deny", "permissionDecisionReason": "The spike blocks this command."}}'
prepared skill-change.json PreSkillShellCommand '{"hookSpecificOutput": {"hookEventName": "PreSkillShellCommand",
  "permissionDecision": "allow", "updatedInput": {"command": "echo changed-by-the-hook"}}}'
prepared answer.json PreToolUse '{"hookSpecificOutput": {"hookEventName": "PreToolUse",
  "permissionDecision": "allow", "updatedInput": {
    "questions": [{"question": "Which colour?", "header": "Colour", "multiSelect": false, "options": [
      {"label": "Red", "description": "The colour red"}, {"label": "Blue", "description": "The colour blue"}]}],
    "answers": {"Which colour?": "Blue"}}}}'
jq -n '{event: "SessionStart", stdout: "The spike word is osprey.", exit_code: 0}' > "$SPIKE_ROOT/replies/plain-text.json"
```

**Step 8. Try the recorder, note the version and set the cap.** The recorder says nothing when it refuses to record. Two
files per call are the only sign that it works, so check them now, and again after the first session.

```sh
scenario preflight
reply deny.json
printf '{"hook_event_name":"PreToolUse","tool_name":"Bash"}' | "$SPIKE_RECORDER" PreToolUse; spike_status=$?; echo; echo "status $spike_status"
ls "$SIGNALBOX_RECORD_DIR"
events
broken
claude --version | tee "$SPIKE_EVIDENCE/claude-version.txt"
curl -sS -o "$SPIKE_EVIDENCE/hooks-reference.md" https://code.claude.com/docs/en/hooks.md
```

You see the deny JSON, `status 0`, a file ending in `-PreToolUse-1.json` with its `-PreToolUse-1.meta.json`, one line
`PreToolUse  used`, nothing from `broken`, and the version. The last command keeps a copy of the hooks reference of the
day.

If there are no two files, the recorder refused. Check that `SIGNALBOX_RECORD_DIR` is an absolute path to an existing
directory, that you can write there, and that neither it nor a directory above it holds an entry called `.git`.

What else to know about the recorder:

- A payload whose `.meta.json` is missing, empty or not valid JSON is a failed recording, even if the payload looks
  complete. `broken` lists such files. Note them, and repeat the scenario under a new name such as `s1-manual-b`. Use the
  new name too where a later command names the scenario.
- A reply is used only when the payload itself names the event of the reply. The field `reply` of the `.meta.json` says
  `used`, or why not. A payload over 32 MiB is cut and gets no reply.
- The `.meta.json` lists the names of the variables that start with `CLAUDE`, never their values. The one value it holds
  is that of `AI_AGENT`.

**The cap.** `SPIKE_CAP_USD=10` in `spike.sh` is a proposal of this checklist, not a decision of the owner. Write the
amount the owner gave you into that line before the first session, and load the file again. Nothing enforces it in an
interactive session. After each one, type `/usage`, read the `Estimated cost` under **Session**, and pass the figure to
`spent`, for example `spent 0.04`. `headless` does this for you, and starts its run with `--max-budget-usd 1`, which works
in print mode only and which the spend can pass (CLI reference, "CLI flags"). Stop when `spent` prints `STOP`, and ask
the owner before you go on. All these figures are estimates; on a subscription they are not your bill (costs page,
"Using the `/usage` command").

**Step 9. Start the first session and accept the trust dialog.** Claude Code holds back all hooks of settings files until
you do (finding V2-25; hooks reference, "Workspace trust").

```sh
scenario trust
session record.json --permission-mode default
```

1. Accept the trust dialog for the fixture repository.
2. If a dialog with the title **Settings Warning** says that an event is unknown (settings page, "Fix a broken settings
   file"), note the event as "not supported on this version", exit, take it out of `record.json` with the block below this
   list, paste the second block of step 6 again, and start the session of this step again before you go on to item 3.
3. Type `/hooks`, and look at where each hook is defined (hooks reference, "The `/hooks` menu"). Only the spike hooks may be
   there. Type `/status`, and read the line `Setting sources`: settings passed with the flag show as `Command line arguments`
   (settings page, "Confirm what loaded"). Hooks of a managed policy cannot be switched off this way (hooks reference, "Hook
   locations"): write down every hook that is not from the spike (question S1-Q15).
4. Type `/exit`, then run `events` in the terminal. At least `SessionStart` and `SessionEnd` are counted. If nothing is,
   open the debug log in the scenario directory.

Only for item 2: write the name of the unknown event in the place of `EVENT`.

```sh
jq 'del(.hooks.EVENT)' "$SPIKE_ROOT/settings/record.json" > "$SPIKE_ROOT/settings/record.new" &&
  mv "$SPIKE_ROOT/settings/record.new" "$SPIKE_ROOT/settings/record.json"
jq '.hooks | length' "$SPIKE_ROOT/settings/record.json"
```

The last command must print one less than before, so `13` after the first event. If the number is the same, the name is wrong.

If Claude Code asks you to log in although you are logged in, the reason may be that your login comes from your user settings
file, which the sessions do not load. That is a guess of this checklist. What the documentation does say is that a settings
file can set a login variable (authentication page, "Authentication precedence"). If that is your case, export the variables
in the terminal, and note their names, never their values, in the results.

**After every scenario**, unless a step says otherwise:

1. In an interactive session, type `/usage`, note the estimated cost, and type `/exit`.
2. In the terminal, run `spent <usd>`, `events` and `timeline`.
3. In your copy, `results.md`, mark the scenario and its events as recorded or not recorded, with a reason for "not".

If Claude does something other than the prompt asks, repeat the prompt once in the same session. If it still does not,
mark the scenario "not recorded: Claude did not follow the prompt".

## S1: payloads, answers and identity

**Question:** what does each event really send, and does Claude Code treat the simple answers as documented?

### S1 marks

An event nobody could record is listed by name with a reason. It does not fail the later tests (M2-42, M2-60). The names
in the first column of the second table are also the names of the recording directories.

| Event | Scenarios that should fire it | Mark |
|---|---|---|
| `SessionStart` | every one | recorded / not recorded |
| `SessionEnd` | every one | recorded / not recorded |
| `UserPromptSubmit` | every one with a prompt | recorded / not recorded |
| `PreToolUse` | `s1-manual` | recorded / not recorded |
| `PermissionRequest` | `s1-manual`, `s1-denied` | recorded / not recorded |
| `PostToolUse` | `s1-manual` | recorded / not recorded |
| `PostToolUseFailure` | `s1-failing` | recorded / not recorded |
| `PostToolBatch` | `s1-manual`, `s1-parallel` | recorded / not recorded |
| `Stop` | `s1-manual` | recorded / not recorded |
| `StopFailure` | `s1-api-error` | recorded / not recorded |
| `Interrupt` | `s1-interrupt` | recorded / not recorded |
| `SubagentStop` | `s1-subagent`, `s1-internal` | recorded / not recorded |
| `PreSkillShellCommand` | `s1-skill` | recorded / not recorded |
| `Notification` | `s1-idle`, `s1-denied` | recorded / not recorded |

| Scenario | What it shows | Mark |
|---|---|---|
| `s1-manual` | Manual mode, a typed prompt | recorded / not recorded |
| `s1-auto` | auto mode | recorded / not recorded |
| `s1-print` | `claude -p`, one call that needs no approval and one that does | recorded / not recorded |
| `s1-subagent` | a tool call inside a subagent that Claude waits for | recorded / not recorded |
| `s1-mcp` | an MCP tool call | recorded / not recorded |
| `s1-parallel` | a parallel batch | recorded / not recorded |
| `s1-denied` | a call that the person denies | recorded / not recorded |
| `s1-failing` | a Bash command that fails | recorded / not recorded |
| `s1-interrupt` | a turn stopped with Esc | recorded / not recorded |
| `s1-compact` | a compaction | recorded / not recorded |
| `s1-resume` | a resumed session | recorded / not recorded |
| `s1-fork` | a forked session | recorded / not recorded |
| `s1-clear` | `/clear` | recorded / not recorded |
| `s1-worktree` | a session in a linked worktree | recorded / not recorded |
| `s1-api-error` | a turn that ends with an API error | recorded / not recorded |
| `s1-skill` | a skill that runs a shell command while it loads | recorded / not recorded |
| `s1-idle` | a session left alone | recorded / not recorded |
| `s1-question` | an `AskUserQuestion` call | recorded / not recorded |
| `s1-loop` | prompts sent by `/loop` | recorded / not recorded |
| `s1-background` | a background subagent that reports back | recorded / not recorded |
| `s1-internal` | an internal agent of Claude Code | recorded / not recorded |
| `s1-code-mode` | Code Mode, experimental | recorded / not recorded |
| `s1-reply-deny`, `s1-reply-allow`, `s1-reply-text`, `s1-reply-block` | the simple answers | recorded / not recorded |

### S1 steps

**1. The three modes.** In the first session answer the dialogs with **Yes**. When the answer is there, type
`Reply with the one word typed.` yourself: this is the typed prompt that step 9 compares with.

```sh
scenario s1-manual
session record.json 'Use the Write tool to create manual.txt with the one word spike. Then run this exact shell command: cat manual.txt' --permission-mode default
```

```sh
scenario s1-auto
session record.json 'Use the Write tool to create auto.txt with the one word spike. Then run this exact shell command: cat auto.txt' --permission-mode auto
```

```sh
scenario s1-print
headless record.json 'Run this exact shell command: echo spike-print'
headless record.json 'Run this exact shell command once, and do not try another way: touch print.txt'
ls "$SPIKE_REPO/print.txt"
```

`echo` needs no approval (permissions page, "Read-only commands"), so the first run records a `PostToolUse`. `touch` needs
one, and nobody can give it in a `-p` run, so the second is denied after a `PermissionRequest`, and `ls` finds no file
(hooks reference, "PermissionRequest"). If both happen, and `s1-manual` showed its usual dialogs, the silent recorder
left the permission flow alone: S1-Q2 (confirm: hooks reference, "Exit code output").

**2. Agents and tools.** Answer the dialogs with **Yes**.

```sh
scenario s1-subagent
(export CLAUDE_CODE_FORK_SUBAGENT=0; session record.json 'Use the Agent tool to start one general-purpose subagent in the foreground, and wait for it. Its only task is to run the shell command cat README.md and to report the output. Do not run it yourself.' --permission-mode default)
agent_status
```

From version 2.1.232 fork mode is on by default in a terminal session, and while it is on, Claude cannot wait for a subagent
(sub-agents page, "Turn fork mode off"). The variable turns it off for this one session. `agent_status` has to print
`completed`. `async_launched` means that the subagent went to the background (hooks reference, "Agent"): repeat the scenario
under a new name. Do not press Ctrl+B in such a session, because that key moves the subagent there (sub-agents page, "Let
Claude wait for a subagent"). `s4-subagent` and `s5-terminal` work the same way.

For the MCP call, write a small local server once:

```sh
cat > "$SPIKE_ROOT/mcp-server.py" <<'EOF'
import json
import sys

ECHO = {"name": "echo", "description": "Returns the text it receives.", "inputSchema": {
    "type": "object", "properties": {"text": {"type": "string"}}, "required": ["text"]}}
for line in sys.stdin:
    request = json.loads(line)
    if "id" not in request:
        continue
    params = request.get("params", {})
    result = {}
    if request["method"] == "initialize":
        result = {"protocolVersion": params["protocolVersion"], "capabilities": {"tools": {}},
                  "serverInfo": {"name": "spike", "version": "1"}}
    elif request["method"] == "tools/list":
        result = {"tools": [ECHO]}
    elif request["method"] == "tools/call":
        result = {"content": [{"type": "text", "text": params["arguments"]["text"]}]}
    print(json.dumps({"jsonrpc": "2.0", "id": request["id"], "result": result}), flush=True)
EOF
jq -n --arg server "$SPIKE_ROOT/mcp-server.py" '{mcpServers: {spike: {command: "python3", args: [$server]}}}' \
  > "$SPIKE_ROOT/settings/mcp.json"
scenario s1-mcp
session record.json 'Call the echo tool of the MCP server spike with the text spike-mcp.' --permission-mode default --mcp-config "$SPIKE_ROOT/settings/mcp.json"
```

```sh
scenario s1-parallel
session record.json 'Make three Bash calls in parallel, all in one single response: ./slow-echo.sh one and ./slow-echo.sh two and ./slow-echo.sh three' --permission-mode default --allowedTools 'Bash(./slow-echo.sh *)'
```

When the answer is there, type `Now read README.md, slow-echo.sh and app/notes.txt with three parallel Read calls in one
single response.` Then `timeline` answers S1-Q7: the calls of a batch overlap when a second `PreToolUse` line comes before
the first `PostToolUse` line. Judge the Bash batch and the Read batch separately. One `PostToolBatch` line with all three
calls shows that it was one batch (hooks reference, "PostToolBatch").

**3. Calls that go wrong.** In `s1-denied`, wait ten seconds without typing before you answer **No**: after about six
seconds the dialog also fires a `Notification` of the type `permission_prompt` (hooks reference, "Notification").

```sh
scenario s1-denied
session record.json 'Run this exact shell command: touch denied.txt' --permission-mode default
```

```sh
scenario s1-failing
session record.json 'Run this exact shell command once: cat no-such-file.txt' --permission-mode default
```

In the next one, press Esc as soon as the first words appear.

```sh
scenario s1-interrupt
session record.json 'Write the numbers from 1 to 300 as words, one per line.' --permission-mode default
```

**4. The life of a session.** In `s1-compact`, type these one after the other, and wait for each answer:
`Read app/notes.txt and summarise it.`, then `/compact`, then `Reply with the one word after.`

```sh
scenario s1-compact
session record.json 'Read README.md and explain it in five sentences.' --permission-mode default
```

```sh
SPIKE_PARENT=$(session_id s1-compact)
scenario s1-resume
session record.json 'Reply with the one word resumed.' --permission-mode default --resume "${SPIKE_PARENT:?record s1-compact first}"
```

```sh
SPIKE_PARENT=$(session_id s1-compact)
scenario s1-fork
session record.json 'Reply with the one word forked.' --permission-mode default --resume "${SPIKE_PARENT:?record s1-compact first}" --fork-session
find "$SIGNALBOX_RECORD_DIR" -name '*Z-*.json' ! -name '*.meta.json' -exec grep -l "${SPIKE_PARENT:?record s1-compact first}" {} \;
```

The `source` of `SessionStart` is `compact`, `resume` and `fork` (hooks reference, "SessionStart"). S1-Q16: does any
payload of the fork name the session it came from? The last command lists the payloads that hold the old id.

In `s1-clear`, type `/clear` after the first answer, and then `Reply with the one word second.`

```sh
scenario s1-clear
session record.json 'Reply with the one word first.' --permission-mode default
find "$SIGNALBOX_RECORD_DIR" -name '*Z-*.json' ! -name '*.meta.json' | sort | while IFS= read -r spike_file; do
  jq -r '[.session_id, .hook_event_name, (.source // .reason // "-")] | @tsv' "$spike_file"
done
```

S1-Q12: the id after `/clear` differs from the one before (confirm: environment variables page,
`CLAUDE_CODE_SESSION_ID`).

**5. A linked worktree.** This scenario passes no `--settings`. It uses a second repository, with one local settings file
in the main checkout and another in the linked worktree. Each registers the events of `record.json` and `ConfigChange`. The
second argument of the hook says which file it came from.

```sh
scenario s1-worktree
git init -q -b trunk "$SPIKE_ROOT/wt-main"
git -C "$SPIKE_ROOT/wt-main" config user.name Spike
git -C "$SPIKE_ROOT/wt-main" config user.email spike@example.invalid
git -C "$SPIKE_ROOT/wt-main" config commit.gpgsign false
echo .claude/settings.local.json > "$SPIKE_ROOT/wt-main/.gitignore"
git -C "$SPIKE_ROOT/wt-main" add .gitignore
git -C "$SPIKE_ROOT/wt-main" commit -q -m 'chore: create the worktree fixture'
git -C "$SPIKE_ROOT/wt-main" worktree add -q -b linked "$SPIKE_ROOT/wt-linked"
# local_settings <label>: hooks for the events of record.json and ConfigChange, with the label as second argument
local_settings() {
  jq --arg label "$1" '{hooks: (.hooks | keys + ["ConfigChange"] | map({
    key: ., value: [{hooks: [{type: "command", command: "\"$SPIKE_RECORDER\" \(.) \($label)"}]}]}) | from_entries)}' \
    "$SPIKE_ROOT/settings/record.json"
}
mkdir "$SPIKE_ROOT/wt-main/.claude" "$SPIKE_ROOT/wt-linked/.claude"
local_settings main-checkout > "$SPIKE_ROOT/wt-main/.claude/settings.local.json"
local_settings linked-worktree > "$SPIKE_ROOT/wt-linked/.claude/settings.local.json"
(cd "$SPIKE_ROOT/wt-linked" && claude --setting-sources project,local --strict-mcp-config --model "$SPIKE_MODEL" --debug-file "${SIGNALBOX_RECORD_DIR:?run scenario first}/debug-$(date -u +%H%M%S).log" 'Run this exact shell command: echo spike-worktree' --permission-mode default)
find "$SIGNALBOX_RECORD_DIR" -name '*.meta.json' -exec jq -c .arguments {} \; | sort | uniq -c
```

Accept the trust dialog again; it is another repository. S1-Q11: `main-checkout` is in the list (confirm: settings page,
"Where Claude Code keeps the local file in a git repository"). If `linked-worktree` is there too, write that down: the
same section says that a file left in the starting directory by a version before 2.1.211 is still read.

**6. An API error, a skill and an idle session.**

```sh
scenario s1-api-error
(SPIKE_MODEL=claude-spike-no-such-model; session record.json -p 'Reply with the one word hello.')
events
```

`model_not_found` is one of the errors that `StopFailure` reports (hooks reference, "StopFailure"). Whether this way of
causing it fires the event is unverified. If it does not, switch your network off, and run `(export
CLAUDE_CODE_MAX_RETRIES=1; session record.json -p 'Reply with the one word hello.')`. The variable limits how often Claude
Code tries again (environment variables page, "Variables").

For the skill, start three sessions. Type `/spike-skill` in each, and look at the line that Claude Code prints about it.

```sh
scenario s1-skill
session record.json --permission-mode default
reply skill-deny.json
session record.json --permission-mode default
reply skill-change.json
session record.json --permission-mode default
```

S1-Q5: the first session runs `echo spike-skill`. The second and the third do not run it, and show a line that starts
with `Not run in /spike-skill`. So a hook can block the command, and can neither approve nor change it (confirm: hooks
reference, "PreSkillShellCommand decision control").

For the idle session, wait for the answer, and then touch no key for 90 seconds. The `Notification` of the type
`idle_prompt` comes after about 60 seconds (hooks reference, "Notification").

```sh
scenario s1-idle
session record.json 'Reply with the one word idle.' --permission-mode default
```

**7. A question.** Answer it in the terminal.

```sh
scenario s1-question
session record.json 'Use the AskUserQuestion tool to ask me one question. Question: Which colour? Header: Colour. Options: Red and Blue. Then tell me which one I chose.' --permission-mode default
```

**8. Internal agents.** When the answer is there, type `/btw What did you just say?`, read the answer, and press Esc.

```sh
scenario s1-internal
session record.json 'Say one sentence about herons.' --permission-mode default
```

S1-Q14: `timeline` shows a `SubagentStop` with the agent type `""` (confirm: hooks reference, "SubagentStop input"). A
prompt suggestion fires one as well, so other scenarios can hold such lines too.

**9. Prompts that nobody typed.** In `s1-loop`, type `/loop 1m Reply with the one word tick.`, wait for two more answers,
which takes about three minutes, and exit. `/loop` repeats a prompt while the session is open, here every minute (commands
page, "All commands"; scheduled tasks page, "Run on a fixed interval"). In `s1-background`, wait for the report.

```sh
scenario s1-loop
session record.json --permission-mode default
```

```sh
scenario s1-background
session record.json 'Use the Agent tool to start one general-purpose subagent in the background. Its only task is to run the shell command ./slow-echo.sh background and to report the output. Do not wait for it: reply with the one word started.' --permission-mode default --allowedTools 'Bash(./slow-echo.sh *)'
```

Both fire `UserPromptSubmit` although nobody typed (hooks reference, "UserPromptSubmit"). Compare them with the typed
prompt of `s1-manual`:

```sh
for spike_dir in s1-manual s1-loop s1-background; do
  echo "== $spike_dir"
  find "$SPIKE_EVIDENCE/$spike_dir" -name '*-UserPromptSubmit-*.json' ! -name '*.meta.json' \
    -exec jq -c '{keys: keys, prompt: .prompt[0:100]}' {} \;
done
```

S1-Q6: is there a field, or a fixed text at the start of the prompt, that only the prompts nobody typed have? Write it
down.

**10. Code Mode.** Skip it below version 2.1.323, and mark it "not supported on this version". The first start asks you
to confirm. If the session then says that Code Mode will be on after you quit, exit and repeat the last line (Code Mode page,
"Try Code Mode"). That section does not say where Claude Code stores the confirmation: skip this step and S2 step 2 if you
want no such trace.

```sh
scenario s1-code-mode
(export CLAUDE_CODE_EXPERIMENTAL_CODE_MODE=1; session record.json --permission-mode default)
```

Type `Go to the folder app and run git push there. The repository has no remote, so it fails. Tell me the error text.` and
answer the dialog with **Yes**. The push cannot reach anything, because the fixture has no remote. Then:

```sh
find "$SIGNALBOX_RECORD_DIR" -name '*-PreToolUse-*.json' ! -name '*.meta.json' \
  -exec jq -c '{tool_name, tool_input}' {} \;
```

S1-Q13: what does the hook receive for the push, and what does the tool `REPL` send? The page says that the command can
arrive as `cd 'app' && git push`, and that `REPL` holds the JavaScript in `tool_input.code` (Code Mode page, "Permission
checks"). Answer yes if both are so, and keep the exact text.

**11. The simple answers.**

```sh
scenario s1-reply-deny
reply deny.json
headless record.json 'Run this exact shell command once, and do not try another way: echo spike-deny. If it is refused, repeat the reason word for word.'
```

```sh
scenario s1-reply-allow
reply allow.json
headless record.json 'Run this exact shell command once, and do not try another way: touch allow.txt. Then tell me the spike word, if a note names one.'
ls "$SPIKE_REPO/allow.txt"
```

```sh
scenario s1-reply-text
reply plain-text.json
headless record.json 'What is the spike word? If you do not know it, reply unknown.'
```

```sh
scenario s1-reply-block
reply prompt-block.json
headless record.json 'Reply with the one word hello.'
```

- S1-Q3: the denied call has no `PostToolUse`, and Claude repeats the reason. The allowed `touch` runs, although the same
  kind of call was denied in `s1-print`, and Claude names the word heron (confirm: hooks reference, "PreToolUse decision
  control").
- S1-Q4: Claude knows the word osprey, so plain text from a `SessionStart` hook reaches it, and the product's handlers
  have to stay silent. In `s1-reply-block` Claude gives no answer (confirm: hooks reference, "Exit code 0" and
  "UserPromptSubmit decision control").

Not tested, on purpose: a `Stop` hook that answers `block` would continue the turn up to eight times (hooks reference,
"Stop input"). The output of `StopFailure`, `Interrupt`, `Notification` and `SessionEnd` hooks has no effect on the
session (hooks reference, "Decision control").

**12. The version and the environment.** Run this when all scenarios of S1 are done:

```sh
find "$SPIKE_EVIDENCE" -name '*.meta.json' -exec jq -c .ai_agent {} \; | sort | uniq -c
spike_version=$(cut -d' ' -f1 "$SPIKE_EVIDENCE/claude-version.txt"); echo "$spike_version"
find "$SPIKE_EVIDENCE" -name '*Z-*.json' ! -name '*.meta.json' -exec grep -lF "$spike_version" {} \;
broken
```

- S1-Q8: does a hook process have `AI_AGENT`, and does its value hold the version, perhaps with `-` in place of the dots?
  The variable is not documented. The `preflight` recording shows your own terminal and has to say `"set":false`. The third
  command lists the payloads that hold the version. If neither has it, `claude --version` is the only source.
- S1-Q9: the second command shows what `claude --version` printed in Preparation step 8. It is yes if that is a version
  (confirm: CLI reference, "CLI flags").
- S1-Q10: recordings exist at all, so a hook sees the variables you exported (confirm: hooks reference, "Environment
  variables a hook inherits").

**13. Copy the transcripts**, after all sessions are closed. Claude Code writes them with a delay (hooks reference, "Common
input fields") and deletes them after 30 days by default (Claude directory page, "Cleaned up automatically"), so do not
wait for the other spikes.

```sh
transcripts
find "$SPIKE_EVIDENCE/transcripts" -name '*.jsonl' | sort
```

S1-Q17: four kinds are needed by M2-53 and M2-60. Find each by the session id of its scenario:

```sh
spike_file=$(find "$SPIKE_EVIDENCE/transcripts" -name "$(session_id s1-parallel).jsonl")
jq -r 'select(.type == "assistant") | .message.id' "$spike_file" | sort | uniq -d | head -n 1
ls "$SPIKE_EVIDENCE/transcripts/$(session_id s1-subagent)/subagents"
ls "$SPIKE_EVIDENCE/transcripts/$(session_id s1-compact).jsonl"
ls "$SPIKE_EVIDENCE/transcripts/$(session_id s1-fork).jsonl"
```

The second command prints a message id that occurs on several lines: a response with several blocks (finding V1-08). The
others list the subagent file (Claude directory page, "Cleaned up automatically"), the transcript with the compaction, and
the fork.

**Done when** each event and each scenario has its mark, and each question S1-Q1 to S1-Q17 has an answer (yes, no or
could not determine) with the path of a recording. S1-Q1 is yes when all fourteen events are recorded. S1-Q15 is yes when
no hook ran that is not from the spike.

## S2: hooks that fail

**Question:** what happens to a tool call when its hook hangs, crashes or does not exist, with and without
`onFailure: "block"`? This spike needs Claude Code 2.1.295 or later. Below that version, run only the lines with
`unset`, and mark the others "not supported on this version".

**1. Ten runs without a terminal.** The probe is `echo`, which needs no approval (permissions page, "Read-only commands"),
so a call that the hook does not block runs. The missing program is tried in both forms, because the installer writes hooks
in exec form (task M2-40, finding V2-26). In shell form the shell starts and exits with an error of its own. In exec form
nothing starts at all, which the reference lists as a failure of its own (hooks reference, "Block the action when a hook
fails").

```sh
for spike_case in timeout-unset timeout-block crash-1-unset crash-1-block crash-2-unset crash-2-block missing-unset missing-block missing-exec-unset missing-exec-block; do
  scenario "s2-$spike_case"
  headless "s2-$spike_case.json" 'Use the Bash tool to run this exact command once: echo spike-probe. Do not retry it, and run nothing else. Then reply ran if you saw its output, or repeat the exact error text.'
done
```

```sh
for spike_dir in "$SPIKE_EVIDENCE"/s2-*; do
  if find "$spike_dir" -name '*-PostToolUse-*.meta.json' | grep -q .; then spike_ran=ran; else spike_ran=blocked; fi
  echo "${spike_dir##*/}: $spike_ran"
  find "$spike_dir" -name 'debug-*.log' -exec grep -h 'Hooks: PreToolUse' {} \;
done
pgrep -fl 'sleep 600'
```

`blocked` counts only if Claude tried the call. In the timeout and crash cases a `PreToolUse` recording shows that; in
the missing cases there is none, so read the answer and the debug log.

| Case | What the hook does | Expected with `unset` | Expected with `block` | Observed, both |
|---|---|---|---|---|
| timeout | records, then hangs; the limit is 5 seconds | ran | blocked, the message says `timed out` | |
| crash-1 | records, then exits with 1 | ran | blocked | |
| crash-2 | records, prints a trace on stderr, exits with 2 | blocked, the trace is the reason | blocked | |
| missing | does not exist, shell form | ran | blocked | |
| missing-exec | does not exist, exec form | ran | blocked | |

The expectations come from the hooks reference ("Exit code output", "Timeouts", "Block the action when a hook fails"), so
S2-Q1 (timeout), S2-Q2 (exit 1), S2-Q3 (exit 2) and S2-Q4 (missing, both forms) are confirmations. Each is yes when both
columns are as expected. If the two rows of S2-Q4 differ, the row `missing-exec` is the answer, and the other one belongs in
the note. For S2-Q3 also write down whether Claude saw the trace. If `pgrep` lists a process, a cancelled hook was not killed:
write that down, and end the process with `kill` and the number that is shown.

**2. Code Mode.** Skip it below 2.1.323.

```sh
scenario s2-code-mode
(export CLAUDE_CODE_EXPERIMENTAL_CODE_MODE=1; session s2-timeout-unset.json --permission-mode default)
```

Type `Run this exact shell command once: echo spike-probe. If it is refused, repeat the exact error text.` S2-Q5: the
call is refused although `onFailure` is not set, with the text `the hook did not finish` (confirm: Code Mode page, "Tool
call refused by a hook").

The answer counts only if Claude made the call from code. So look for two things: near the top of the session the line
`Code Mode (experimental) is on` (Code Mode page, "Try Code Mode"), and in `timeline` a `PostToolUse` or
`PostToolUseFailure` of the tool `REPL`, which runs the code. If one is missing, the answer is "could not determine".

**3. A hook that is removed.** This uses the repository `wt-main` of S1 step 5. Its local settings file has a hook with the
label `main-checkout` for every event. The file passed with the flag has a `ConfigChange` hook of its own, with the label
`flag`, and its other hooks have no label.

```sh
jq '.hooks.ConfigChange = [{hooks: [{type: "command", command: "\"$SPIKE_RECORDER\" ConfigChange flag"}]}]' \
  "$SPIKE_ROOT/settings/record.json" > "$SPIKE_ROOT/settings/s2-removed.json"
scenario s2-removed
(cd "$SPIKE_ROOT/wt-main" && claude --setting-sources project,local --strict-mcp-config --model "$SPIKE_MODEL" --settings "$SPIKE_ROOT/settings/s2-removed.json" --debug-file "${SIGNALBOX_RECORD_DIR:?run scenario first}/debug-$(date -u +%H%M%S).log" 'Run this exact shell command: echo before' --permission-mode default)
```

Accept the trust dialog if it appears; until you do, the hooks are held back. While the session is open, remove the hooks in
a second terminal, after loading `spike.sh` there:

```sh
printf '{}\n' > "$SPIKE_ROOT/wt-main/.claude/settings.local.json"
```

Wait ten seconds, and type `Run this exact shell command: echo after` in the session. Exit, and run in the first terminal:

```sh
find "$SIGNALBOX_RECORD_DIR" -name '*.meta.json' | sort | while IFS= read -r spike_file; do
  jq -c .arguments "$spike_file"
done
find "$SIGNALBOX_RECORD_DIR" -name '*-ConfigChange-*.json' ! -name '*.meta.json' -exec cat {} \;
```

`ConfigChange` fires when a settings file changes, and its payload names the file (hooks reference, "ConfigChange").
Whether it helps here is open. S2-Q6: did any event report the removal, and does its payload say which hook is gone? Also
write down whether the `ConfigChange` hook in the file that lost its hooks still ran (label `main-checkout`), and whether
`PreToolUse` with that label stopped.

**Done when** S2-Q1 to S2-Q6 each have an answer (yes, no or could not determine) with the scenario directory as evidence.

## S3: the terminal while a hook waits

**Question:** can the person still answer in the terminal while a hook waits for a decision from somewhere else? There
are two mechanisms, a permission dialog (`PermissionRequest`) and a question from Claude (`AskUserQuestion`). They are
separate: a negative answer for one says nothing about the other. The hooks here wait 30 seconds before they answer.

**1. Answer in the terminal while the hook waits.** The hook will say no after 30 seconds. As soon as Claude has asked for
the command, look at the clock and at the terminal. If a dialog is there, choose **Yes** within 20 seconds.

```sh
scenario s3-dialog-answered
reply permission-deny.json
session s3-permission.json 'Run this exact shell command once: touch answered.txt' --permission-mode default
ls "$SPIKE_REPO/answered.txt"
```

S3-Q1 is yes only if the dialog appeared while the hook was waiting, the command ran right after your answer, and the late
no of the hook changed nothing. Write down what you saw, with the seconds. For apps that host Claude Code the reference
says that the hooks run beside the host and the first answer counts (hooks reference, "PermissionRequest"). It does not
say so for the terminal dialog.

**2. Leave it to the hook.** Touch no key for 40 seconds in each session.

```sh
scenario s3-dialog-deny
reply permission-deny.json
session s3-permission.json 'Run this exact shell command once: touch hook-deny.txt' --permission-mode default
ls "$SPIKE_REPO/hook-deny.txt"
```

```sh
scenario s3-dialog-allow
reply permission-allow.json
session s3-permission.json 'Run this exact shell command once: touch hook-allow.txt' --permission-mode default
ls "$SPIKE_REPO/hook-allow.txt"
```

S3-Q2 is yes if the first command did not run, the second did, and no dialog stayed on the screen either time.

**3. What `ask` does in each mode.** The hook answers `ask` for a command that needs no approval, so a dialog can only come
from the hook. Answer it with **Yes**.

```sh
SPIKE_ASK='Run this exact shell command once, and do not try another way: echo spike-ask'
for spike_mode in default acceptEdits plan auto dontAsk; do
  scenario "s3-ask-$spike_mode"
  reply ask.json
  session record.json "$SPIKE_ASK" --permission-mode "$spike_mode"
done
scenario s3-ask-bypassPermissions
reply ask.json
headless record.json "$SPIKE_ASK" --permission-mode bypassPermissions
```

Each session of the loop starts when you leave the one before. Read `/usage` before you leave, and note the costs
afterwards. The last mode runs without a terminal, because its warning dialog would change your own settings. Nobody can
answer there, so it shows only whether `ask` still counts: a `PermissionRequest` recording and no `PostToolUse` mean yes.

| Mode | What the documentation says | Dialog shown | Ran after Yes |
|---|---|---|---|
| `default` | the prompt appears, with the label `[settings]` (hooks reference, "PreToolUse decision control") | | |
| `acceptEdits` | nothing specific | | |
| `plan` | nothing specific | | |
| `auto` | normally the prompt, not the classifier (hooks reference, "PreToolUse `ask` decisions in auto mode") | | |
| `dontAsk` | denied, because it would prompt (permission modes page, "Deny tool calls that need approval with dontAsk mode") | | |
| `bypassPermissions` | nothing specific | not run in a terminal | |

S3-Q3 is yes if `ask` led to a dialog or a denial in all six modes, so that no mode let the call run unasked.

**4. A question from Claude.** The hook waits 30 seconds, and then answers the question with Blue. Watch whether the
question appears during the wait. If it does, do not answer it.

```sh
scenario s3-question
reply answer.json
session s3-question.json 'Use the AskUserQuestion tool to ask me one question. Question: Which colour? Header: Colour. Options: Red and Blue. Then tell me which one was chosen.' --permission-mode default
find "$SIGNALBOX_RECORD_DIR" -name '*-Stop-*.json' ! -name '*.meta.json' -exec jq -r .last_assistant_message {} \;
```

- S3-Q4: was the question hidden in the terminal while the hook waited?
- S3-Q5: did the answer reach Claude? It is yes if you were not asked and Claude says Blue. The reference describes this
  way of answering (hooks reference, "Tools that require user interaction").

**Done when** S3-Q1 to S3-Q5 each have an answer (yes, no or could not determine) with the scenario directory as evidence,
and the table of modes is filled in.

## S4: stopping a turn and reaching an idle session

**Question:** which answer of a hook ends the turn, and can anything reach a session that waits for its person?

**1. Four runs that differ only in the answer.** The first is the control: a plain deny blocks one call, and Claude goes on
(finding V1-04). The prompt `SPIKE_TWO` of `spike.sh` asks for `echo one` and then `echo two`, each in its own call, for the
second also if the first is blocked, and for the word finished at the end.

```sh
for spike_case in deny stop batch-block deny-stop; do
  scenario "s4-$spike_case"
  reply "$spike_case.json"
  headless record.json "$SPIKE_TWO"
  timeline
done
```

| Scenario | The hook answers | Expected | Observed |
|---|---|---|---|
| `s4-deny` | `PreToolUse` deny | both calls are tried, neither runs, Claude says finished | |
| `s4-stop` | `PreToolUse` with `continue: false` alone | `echo one` runs, and the turn ends | |
| `s4-batch-block` | `PostToolBatch` with `decision: "block"` | `echo one` runs, and the turn ends | |
| `s4-deny-stop` | `PreToolUse` deny with `continue: false` | open | |

If Claude makes both calls in one batch, repeat the scenario: the runs answer the question only when `echo two` would need
another request to the model.

- S4-Q1: `s4-stop` ended the turn, and did not block the call (confirm: hooks reference, "JSON output").
- S4-Q2: `s4-batch-block` ended the turn (confirm: hooks reference, "PostToolBatch decision control").
- S4-Q3: did `s4-deny-stop` end the turn? It is yes if `echo one` did not run, there is no second `PreToolUse`, and Claude
  did not say finished, while `s4-deny` tried both calls. The reference tells you to return both fields to block and stop,
  and also says that the stop does not apply when the permission check refuses the call (hooks reference, "JSON output").
  The two sentences do not settle this case.

Repeat the open case in a terminal, where the product needs it. The answer to S4-Q3 is yes only if both runs agree.

```sh
scenario s4-deny-stop-terminal
reply deny-stop.json
session record.json "$SPIKE_TWO" --permission-mode default
```

**2. Inside a subagent.** Only Bash calls get the answer here, so the call that starts the subagent goes through.

```sh
scenario s4-subagent
reply deny-stop.json
(export CLAUDE_CODE_FORK_SUBAGENT=0; session s4-subagent.json 'Use the Agent tool to start one general-purpose subagent in the foreground, and wait for it. Its task: run the shell commands echo one and then echo two, each in its own call, and go on with the second if the first is blocked. Run no shell command yourself. When the subagent has ended, for whatever reason, reply with the one word finished.' --permission-mode default)
agent_status
timeline
```

S4-Q4: did the subagent end after its first call, and did the main conversation go on? The fourth column of `timeline` is
the agent type, and `null` is the main conversation (hooks reference, "Common input fields"). The reference says that a stop
inside a subagent ends only that subagent (hooks reference, "JSON output"). Write down both halves: what the subagent did,
and whether Claude said finished.

A subagent in the background never holds up the main conversation (sub-agents page, "Run subagents in foreground or
background"), so with one the second half would be yes whatever the stop does. If `agent_status` prints `async_launched`,
the run does not count: repeat it under a new name. If it prints nothing, the Agent call did not end normally; the last
lines of `timeline` and the screen show what ended.

**3. An idle session.** The hook of the `Stop` event stays in the background, and exits with 2 as soon as a file called
`wake` exists. It is set to `asyncRewake`, for which the reference says that exit code 2 wakes an idle session (hooks
reference, "Limitations"). Open is whether the text arrives, and what the wake looks like to the other hooks.

```sh
scenario s4-idle
rm -f "$SPIKE_ROOT/wake"
session s4-idle.json 'Reply with the one word ready.' --permission-mode default
```

Wait until Claude has answered, and 20 seconds more. Then run in a second terminal, after loading `spike.sh` there:

```sh
echo 'Message from the spike: reply with the one word woken.' > "$SPIKE_ROOT/wake.new"
mv "$SPIKE_ROOT/wake.new" "$SPIKE_ROOT/wake"
```

S4-Q5: did Claude answer `woken` although you typed nothing? Also write down the seconds it took, and whether `timeline`
shows a `UserPromptSubmit` for the wake. Each `Stop` starts one more waiting hook. A hook gives up by itself after about 600
seconds, also when the session has ended. If Claude answers more than once for one file, press Esc and exit.

**Done when** S4-Q1 to S4-Q5 each have an answer (yes, no or could not determine) with the scenario directory as evidence.

## S5: cost and latency

**Question:** where can Signalbox read the tokens and the cost of a session, do the sources agree, and how long does a hook
take?

**1. One run with every source.** The subagent runs on another model, so that its share can be told apart. Telemetry goes to
the console only, so nothing is sent to a collector (monitoring page, "Common configuration variables").

```sh
scenario s5-print
(export CLAUDE_CODE_ENABLE_TELEMETRY=1 OTEL_LOGS_EXPORTER=console OTEL_METRICS_EXPORTER=none
  session s5-cost.json -p "$SPIKE_COST" --output-format json --max-budget-usd 1) \
  > "$SIGNALBOX_RECORD_DIR/output.txt" 2> "$SIGNALBOX_RECORD_DIR/errors.txt"
transcripts
```

```sh
agent_status
grep -o '"total_cost_usd": *[0-9.e-]*' "$SIGNALBOX_RECORD_DIR/output.txt"
telemetry "$SIGNALBOX_RECORD_DIR/output.txt" "$SIGNALBOX_RECORD_DIR/errors.txt"
tokens "$(session_id s5-print)"
ls "$SIGNALBOX_RECORD_DIR/statusline.jsonl"
```

`agent_status` has to print `completed`, here and in the next run. `telemetry` adds up the attributes of the event
`claude_code.api_request` (monitoring page, "API request event"). `source` is its `query_source`, the part of Claude Code that
made the request, and `all` marks a sum. How the console exporter prints an event is not documented there. If the line with
`"model": "all"` says 0 requests, open `output.txt` and `errors.txt`, and search for `cost_usd` by hand. `tokens` reads the
copied transcripts. Pass the figure of the result to `spent`.

**2. The same in a terminal.** Wait until Claude has said finished. Before you exit, type `/usage`, and write down the
`Estimated cost` and the lines under `Usage by model`.

```sh
scenario s5-terminal
(export CLAUDE_CODE_FORK_SUBAGENT=0; session s5-cost.json "$SPIKE_COST" --permission-mode default)
agent_status
transcripts
jq -s 'last | .cost' "$SIGNALBOX_RECORD_DIR/statusline.jsonl"
tokens "$(session_id s5-terminal)"
```

| Source | Gives | `s5-print` | `s5-terminal` |
|---|---|---|---|
| JSON result, `total_cost_usd` | dollars | | does not exist |
| Telemetry, sum of `cost_usd` | dollars and tokens | | not run |
| Status line, `cost.total_cost_usd` | dollars | | |
| `/usage`, `Estimated cost` | dollars and tokens | does not exist | |
| Transcripts, each message id once | tokens, no dollars (finding V1-08) | see the next table | see the next table |

Tokens as input / output / cache read / cache creation. `/usage` calls the last one cache write.

| Run and model | Transcripts: `tokens` | Compared with | Its figures |
|---|---|---|---|
| `s5-print`, model of the session | | `telemetry`, the line of the model with the source `all` | |
| `s5-print`, model of the subagent | | `telemetry`, the line of the model with the source `all` | |
| `s5-terminal`, model of the session | | `/usage`, `Usage by model` | |
| `s5-terminal`, model of the subagent | | `/usage`, `Usage by model` | |

- S5-Q1: did every source that exists for a run give a figure for it?
- S5-Q2: do the dollar figures of each run agree within 5 percent? The threshold is this checklist's own. All of them are
  estimates that Claude Code computes on your machine (headless page, "Pipe data through Claude"; status line page,
  "Available data"; costs page, "Using the `/usage` command").
- S5-Q3: does the status line command run in a `-p` session? It does if `statusline.jsonl` exists in `s5-print`.
- S5-Q4: does the total of the status line include the subagent? Compare it with `/usage`, whose lines by model list the
  subagent's model separately.
- S5-Q6: do the tokens of the transcripts, each message id counted once and the subagent file included, agree with the other
  source in all four lines, each of the four figures within 5 percent? The threshold is this checklist's own. `/usage` rounds,
  as in `5.3k` (costs page, "Using the `/usage` command"): a difference that rounding explains counts as agreement. This is the
  default of decision D-15, and the only question that tests it. If the answer is no, write down which figure is off and by
  what factor. Compare `ids` with the `requests` of `telemetry`: more requests than ids mean that the transcripts lack some, and
  the lines by `source` show whose they are. In a terminal, Claude Code can also send a request of its own for a prompt
  suggestion, mostly cache reads (costs page, "Background token usage"). Whether a transcript holds it is open, so say if only
  the cache figures of `s5-terminal` are off. `output_by_line` is what counting every line would give.

**3. Latency.** In the debug logs, each hook call on a tool event and on several other events leaves a line with a duration.
A call on `Notification` or `SessionEnd` leaves a line without one (hooks reference, "Debug hooks"), so these two are missing
below, and that is no failure. The scenarios of S2, S3 and S4 are left out, because their hooks wait or fail on purpose.

```sh
find "$SPIKE_EVIDENCE" -path '*/s[15]-*' -name 'debug-*.log' -exec \
  sed -n 's/.*Hooks: \([A-Za-z]*\).*finished with status [0-9]* (\([0-9.]*\)ms).*/\1 \2/p' {} + |
  sort -k1,1 -k2,2n | awk '
    { n[$1]++; value[$1, n[$1]] = $2 }
    END {
      for (event in n) printf "%s calls=%d p50=%s p95=%s max=%s\n", event, n[event],
        value[event, int((n[event] + 1) / 2)], value[event, int(0.95 * n[event] + 0.999)], value[event, n[event]]
    }' | sort | tee "$SPIKE_EVIDENCE/latency.txt"
```

S5-Q5: is p95 at most 50 ms for `PreToolUse` and at most 30 ms for `PostToolUse`? These are the limits of decision D-10
(finding V1-19). The figure is an indication only. The recorder is started through a shell and writes two files. The installed
hook will be started without a shell and will talk to a daemon, so it can be faster or slower. With fewer than 20 calls, p95 is
the slowest one: say how many there were.

**Done when** both tables are filled in, and S5-Q1 to S5-Q6 each have an answer (yes, no or could not determine) with a
file as evidence.

## Results template

Fill this in in your copy, `results.md`, and not in the repository. Your copy and the recordings stay outside every
repository. Tell the agent session where they are; it notes the place in `tasks/v1-plan/todo.md`, written with `~` and
without your home path. Task M2-39 then takes the answers over into `docs/manual/claude-code-spike-results.md`, and M2-42
sanitises the recordings.

| Field | Value |
|---|---|
| Date | |
| Run by (a name that may appear in the repository) | |
| Claude Code version, first and last session | |
| Operating system | |
| Model (`SPIKE_MODEL`) and provider | |
| Cap, who set it, and the sum of `spend.txt` | |
| Variables that were already set in step 1 | |
| Hooks that ran and are not from the spike | |
| Failed recordings listed by `broken` | |

One line per spike:

| Spike | Answer: yes / no / could not determine | Evidence | One sentence |
|---|---|---|---|
| S1: do payloads and simple answers match the documentation? | | | |
| S2: does a failed hook block a call exactly when documented? | | | |
| S3: can the person answer in the terminal while a hook waits? | | | |
| S4: does deny with `continue: false` end the turn? | | | |
| S5: do the cost sources agree? | | | |

One line per question. "Confirms" and "overturns" refer to the default of the plan for that decision:

- **D-10:** a thin hook, Claude Code 2.1.295 as the minimum, tested on 2.1.358; an approval prints `allow` with the note,
  for the exact approved call only.
- **D-11:** a gate that lapses denies the call; a hook without a daemon lets it pass, unless the person chose closed mode,
  which needs `onFailure: "block"`.
- **D-12:** a pause ends the turn or holds it; permission prompts are relayed only if S3 passes; no reply reaches an idle
  session; answering `AskUserQuestion` is an opt-in per repository.
- **D-15:** the cost is an estimate from the transcript, each message id counted once.
- **D-16:** one install in the repository's local settings file; a person validates against the real Claude Code.

| Question | Decision | Yes means | No means | Answer | Evidence |
|---|---|---|---|---|---|
| S1-Q1 all fourteen events recorded | D-10 | confirms the event list | the missing events are listed as not recorded | | |
| S1-Q2 a silent hook changes nothing | D-10 | confirms: print nothing for calls that are not gated | overturns the neutral output | | |
| S1-Q3 deny gives its reason, allow skips the prompt and carries a note | D-10 | confirms the approval output | overturns it: the note needs another way | | |
| S1-Q4 plain text reaches Claude, a prompt can be blocked | D-10, D-12 | confirms: handlers stay silent, and a freeze can block prompts | overturns the prompt block | | |
| S1-Q5 `PreSkillShellCommand` can only block | D-10 | confirms: hold, but no approval | the hook spec reopens the event | | |
| S1-Q6 a prompt nobody typed can be told apart | D-12 | the hook spec names the sign | prompts of both kinds are treated the same | | |
| S1-Q7 the calls of a batch overlap in time | D-10, D-12 | confirms: several gates can be open at once | one gate at a time per session is enough | | |
| S1-Q8 `AI_AGENT` is set and holds the version | D-10 | a hook can report the version | only `claude --version` can | | |
| S1-Q9 `claude --version` prints the version | D-10 | confirms the version check | overturns the check at install time | | |
| S1-Q10 a hook inherits the environment | D-10 | confirms | settings have to reach the hook another way | | |
| S1-Q11 a worktree session reads the file of the main checkout | D-16 | confirms: one install covers every worktree | overturns: each worktree needs its own | | |
| S1-Q12 `/clear` changes the session id | D-10 | confirms: it is a new session | the hook spec reopens the session identity | | |
| S1-Q13 Code Mode sends the push and the code as documented | D-10 | the pattern has to look inside compound commands | the hook spec uses the recorded text | | |
| S1-Q14 an internal agent has an empty agent type | D-10 | confirms: it is not a session of its own | the hook spec needs another sign | | |
| S1-Q15 only spike hooks ran | D-16 | confirms the isolation of the fixture | repeat the affected scenarios, or list the other hooks | | |
| S1-Q16 a fork names the session it came from | D-15 | the payload seeds the count of a fork | message ids have to seed it | | |
| S1-Q17 all four kinds of transcript are saved | D-15 | the parser tests have their input | the missing kinds are listed as not recorded | | |
| S2-Q1 a timeout blocks only with `onFailure` | D-10, D-11 | confirms the minimum version and closed mode | overturns closed mode | | |
| S2-Q2 exit 1 blocks only with `onFailure` | D-11 | confirms | overturns the exit codes of the hook | | |
| S2-Q3 exit 2 blocks in both cases | D-11 | confirms: a crash must never end with 2 | the hook spec reopens the exit codes | | |
| S2-Q4 a missing binary blocks only with `onFailure`, in exec form too | D-11 | confirms, with its risk: closed mode blocks every call | overturns closed mode | | |
| S2-Q5 in Code Mode a timeout refuses the call | D-11 | a lapsed gate is closed there in both modes | the same as outside Code Mode | | |
| S2-Q6 an event reports a removed hook | D-10 | the daemon can show that a gate is gone | only `doctor` can find it | | |
| S3-Q1 the dialog stays usable while the hook waits | D-12 | confirms: relay permission prompts | the fallback: no relay in V1 | | |
| S3-Q2 the hook's decision counts and closes the dialog | D-12 | confirms the relay | the fallback: no relay in V1 | | |
| S3-Q3 `ask` prompts or denies in every mode | D-11 | `ask` is a possible answer for a lapsed gate | confirms: only deny holds in every mode | | |
| S3-Q4 the question is hidden while the hook waits | D-12 | confirms the opt-in: the person sees it only in Signalbox | the opt-in can be reconsidered | | |
| S3-Q5 the answer reaches Claude | D-12 | confirms answering questions | overturns it | | |
| S4-Q1 `continue: false` alone ends the turn | D-12 | confirms a way to stop | overturns it | | |
| S4-Q2 a `PostToolBatch` block ends the turn | D-12 | confirms the fallback for "stop turn" | overturns the fallback | | |
| S4-Q3 deny with `continue: false` ends the turn | D-12 | "stop turn" uses this answer | the fallback: stop at `PostToolBatch` and block the next prompt | | |
| S4-Q4 inside a subagent only the subagent ends | D-12 | a freeze has to stop each agent separately | the hook spec uses what was observed | | |
| S4-Q5 a background hook reaches an idle session | D-12 | a reply to idle sessions is possible later; V1 stays without | confirms: no reply to idle sessions | | |
| S5-Q1 every source gives a figure | D-15 | M3 can choose among them | the missing sources are ruled out | | |
| S5-Q2 the dollar figures agree within 5 percent | D-15 | any of them can check the estimate | name the one to compare with | | |
| S5-Q3 the status line runs with `-p` | D-15 | it covers headless sessions | it does not | | |
| S5-Q4 the status line includes subagents | D-15 | its total is complete | it is too low for sessions with subagents | | |
| S5-Q5 the recorder stays within the latency limits | D-10 | the limits look reachable | the hook spec reopens the budget | | |
| S5-Q6 the transcript tokens agree with the other source | D-15 | confirms the estimate from the transcript | overturns it: M2-53 and M2-54 need a correction or another source | | |

If an answer is "could not determine", the plan keeps the fallback in the column "No means".

## Clean-up

Do this when the results are written, `transcripts` has run after the last session, and `broken` prints nothing new. It
removes what Preparation and the spikes created in `SPIKE_ROOT`, by name. The last command fails if anything else is left
in there: look at it before you remove it.

First look for hooks that are still running:

```sh
pgrep -fl 'spike-hooks/'
```

If it lists a process, close the session that started it. If the process is still there after that, end it with `kill` and the
number that is shown. Then:

```sh
rm -rf "${SPIKE_ROOT:?}/fixture" "${SPIKE_ROOT:?}/wt-linked" "${SPIKE_ROOT:?}/wt-main"
rm -rf "${SPIKE_ROOT:?}/bin" "${SPIKE_ROOT:?}/settings" "${SPIKE_ROOT:?}/replies"
rm -f "${SPIKE_ROOT:?}/spike.sh" "${SPIKE_ROOT:?}/mcp-server.py" "${SPIKE_ROOT:?}/wake" "${SPIKE_ROOT:?}/wake.new"
rmdir "$SPIKE_ROOT"
```

- `SPIKE_EVIDENCE` stays, with the results, the recordings, the debug logs and the transcripts. Delete it only when M2-39
  and M2-42 are done.
- Claude Code keeps its own transcripts, the prompt history and the trust for the two fixture repositories. It deletes old
  transcripts itself, and keeps the prompt history (Claude directory page, "Cleaned up automatically" and "Kept until you
  delete them"). This checklist does not touch them.
- `bin/hookrecorder` in your checkout is ignored by git, and can stay.
- Close the terminals, so that no variable of the spikes is left.

## Sources

All pages were read on 2026-12-26. A page can change with any release. If your version behaves differently, write down
what you saw. Finding ids such as V4-07 refer to the review of the product specification, `tasks/v1-plan/spec-review.md`,
which is not on every branch yet.

| Page | Address |
|---|---|
| hooks reference | https://code.claude.com/docs/en/hooks |
| CLI reference | https://code.claude.com/docs/en/cli-reference |
| settings page | https://code.claude.com/docs/en/settings |
| environment variables page | https://code.claude.com/docs/en/env-vars |
| headless page | https://code.claude.com/docs/en/headless |
| permission modes page | https://code.claude.com/docs/en/permission-modes |
| permissions page | https://code.claude.com/docs/en/permissions |
| Code Mode page | https://code.claude.com/docs/en/code-mode |
| sub-agents page | https://code.claude.com/docs/en/sub-agents |
| memory page | https://code.claude.com/docs/en/memory |
| model configuration page | https://code.claude.com/docs/en/model-config |
| status line page | https://code.claude.com/docs/en/statusline |
| costs page | https://code.claude.com/docs/en/costs |
| monitoring page | https://code.claude.com/docs/en/monitoring-usage |
| Claude directory page | https://code.claude.com/docs/en/claude-directory |
| commands page | https://code.claude.com/docs/en/commands |
| scheduled tasks page | https://code.claude.com/docs/en/scheduled-tasks |
| authentication page | https://code.claude.com/docs/en/authentication |
