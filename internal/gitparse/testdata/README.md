# Fixtures for `internal/gitparse`

Each `.bin` file holds bytes in the form that a git command prints with `-z`. The files were written by hand,
with one command for each file, from the formats that the git manual documents: "Porcelain Format" in
`git-worktree(1)` and the description of `--numstat` with `-z` in `git-diff(1)`. They are not recordings.
Paths and object ids are made up, so no file depends on the machine it was written on.

To rebuild the files, run the commands in this directory with a POSIX shell. Afterwards `git status` shows no
change. In a `printf` format, `\000` is a NUL byte, `\t` a tab and `\n` a newline. `\351` is the byte 0xE9,
which is not valid UTF-8 where it stands, and `\303\251` is the letter é in UTF-8. `--` ends the options of
`printf`, for a format that begins with a dash.

`empty.bin` has no bytes. It is what every one of these commands prints when it has nothing to report.

```sh
printf '' > empty.bin
```

## Name lists

`names-unusual.bin` has eight names in the form that `diff-index`, `diff-files` and `diff-tree` print with
`--name-only -z`, and `ls-files` with `-z`: each name ends with a NUL. The names hold a quote, a leading
dash, a letter outside ASCII, a byte that is not valid UTF-8, a newline, a tab and a space.

```sh
{
  printf '"quoted".txt\000-leading-dash.txt\000caf\303\251.txt\000latin1-\351.txt\000'
  printf 'line\nbreak.txt\000plain.txt\000tab\there.txt\000with space.txt\000'
} > names-unusual.bin
```

## Numstat records

A record is the added count, a tab, the deleted count, a tab, the path and a NUL. For a rename or a copy the
path is empty, and the old and the new name follow as two fields of their own. A binary file has a dash in
place of each count.

`numstat-rename.bin` has an edited file and a renamed one.

```sh
{
  printf '2\t1\tREADME.md\000'
  printf '1\t1\t\000old/name.txt\000new/name.txt\000'
} > numstat-rename.bin
```

`numstat-binary.bin` has a binary file, a renamed binary file and a text file.

```sh
{
  printf -- '-\t-\tlogo.png\000'
  printf -- '-\t-\t\000moved-old.bin\000moved-new.bin\000'
  printf '1\t0\tnotes.txt\000'
} > numstat-binary.bin
```

`numstat-unusual-path.bin` has one file whose name holds a tab, a newline, a space and a byte that is not
valid UTF-8.

```sh
printf '1\t0\ttab\there\nline \351.txt\000' > numstat-unusual-path.bin
```

`numstat-wrong-counts.bin` has 13 records for a file named `file`, and git prints none of them: in each, one
count is not a decimal number, or only one count is a dash. The test reads them one at a time. `printf` uses
its format once for each argument, and `%b` reads `\t` in an argument as a tab.

```sh
printf '%b\tfile\000' 'x\t1' '1\tx' '-\t1' '1\t-' '\t1' '1\t' '+1\t1' '1\t-1' '1.5\t1' '0x1\t1' ' 1\t1' '1 \t1' '1_0\t1' > numstat-wrong-counts.bin
```

## Worktree lists

The output of `git worktree list --porcelain -z`. Each attribute ends with a NUL, and an empty field, which
is one more NUL, ends the record.

`worktree-three.bin` has the main worktree on a branch, a worktree with a detached HEAD, and a worktree whose
directory is gone.

```sh
{
  printf 'worktree /repo/main\000HEAD 1111111111111111111111111111111111111111\000branch refs/heads/main\000\000'
  printf 'worktree /repo/wt/detached\000HEAD 2222222222222222222222222222222222222222\000detached\000\000'
  printf 'worktree /repo/wt/gone\000HEAD 3333333333333333333333333333333333333333\000branch refs/heads/gone\000prunable gitdir file points to non-existent location\000\000'
} > worktree-three.bin
```

`worktree-bare-locked.bin` has a bare repository, which has no HEAD, a worktree that is locked without a
reason, and one that is locked with a reason of two lines.

```sh
{
  printf 'worktree /repo/bare.git\000bare\000\000'
  printf 'worktree /repo/wt/locked\000HEAD 4444444444444444444444444444444444444444\000branch refs/heads/locked-no-reason\000locked\000\000'
  printf 'worktree /repo/wt/reason\000HEAD 5555555555555555555555555555555555555555\000branch refs/heads/locked-with-reason\000locked held for\nreview\000\000'
} > worktree-bare-locked.bin
```

`worktree-unusual-path.bin` has a worktree whose path holds a space, a newline and a byte that is not valid
UTF-8.

```sh
{
  printf 'worktree /repo/main\000HEAD 1111111111111111111111111111111111111111\000branch refs/heads/main\000\000'
  printf 'worktree /repo/wt/odd line\nbreak \351\000HEAD 6666666666666666666666666666666666666666\000branch refs/heads/odd\000\000'
} > worktree-unusual-path.bin
```

`worktree-unknown-attribute.bin` has two attributes that no git prints today, one with a value and one
without. It stands for the output of a later git.

```sh
printf 'worktree /repo/main\000HEAD 1111111111111111111111111111111111111111\000future with a value\000branch refs/heads/main\000future-flag\000\000' > worktree-unknown-attribute.bin
```

`worktree-wrong-head.bin` has a HEAD that is not a full object id. Git prints no such record.

```sh
printf 'worktree /repo/main\000HEAD 1234abc\000\000' > worktree-wrong-head.bin
```
