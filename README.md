# learn-mini-shell

A small interactive Unix shell written in Go, standard library only. This is a
teaching repository: the primary deliverable is the git history. Each pull
request is a chapter, each commit a mini-lesson, meant to be read in order like
a guided tutorial.

## What this teaches

How a shell actually works under the hood: the REPL loop, why tokenizing must
be quote-aware before you can safely detect operators, how PATH resolution and
process exec work, why some commands (cd, exit) can only be builtins, and how
redirection and pipes are just file descriptor plumbing around child processes.

The mental model: a shell is a loop that reads a line, splits it into tokens
(respecting quotes), decides who runs the command (builtin vs external), wires
up stdin/stdout (files for redirection, pipes between siblings), and waits.

## Suggested reading order

Read the PRs in order; within each PR, read commits oldest first.

1. `milestone/01-repl` - REPL loop and basic command-line parsing
2. `milestone/02-tokenizer` - Quote-aware tokenizer (quotes, escaping)
3. `milestone/03-exec` - Exec an external command via PATH
4. `milestone/04-builtins` - Builtins: cd, pwd, exit, echo
5. `milestone/05-redirection` - Redirection: `>`, `<`, `>>`
6. `milestone/06-pipes` - Pipes
7. `milestone/07-polish` - Error handling and polish
8. `docs/self-review` - Self-review and known limitations

Note the ordering: quoting lands before redirection and pipes on purpose.
Operator detection must be quote-aware (a quoted `|` is data, not an
operator); building pipes on a naive whitespace tokenizer ships a known bug.

## Trade-offs

| Decision | Chosen | Alternative | Why |
|---|---|---|---|
| Parsing | Hand-rolled tokenizer | Lexer/parser generator | The tokenizer IS the lesson; generators hide it |
| Exec | os/exec | Raw fork/execve via syscall | Portable and idiomatic; raw syscalls noted as TODOs |
| Builtins dispatch | Map of name to func | Interface per builtin | Flat and readable at this scale |
| Job control | Not implemented | Full process groups + signals | Out of scope; marked with a TODO where it would live |
| Dependencies | stdlib only | readline/liner libs | Teaching focus; line editing is not the lesson |

## Run

```sh
go run ./cmd/minish
```

An example session showing everything the shell knows:

```
minish> echo "hello | world" > greeting.txt
minish> cat < greeting.txt
hello | world
minish> cat greeting.txt | tr a-z A-Z | tr -d '|'
HELLO  WORLD
minish> cd /tmp
minish> pwd
/private/tmp
minish> exit 0
```

## Test

```sh
go test ./...
```

## Known limitations

Deliberate scope cuts, each marked with a TODO at the relevant site:

- No job control: no process groups, no Ctrl-Z, fg, bg, or `&`.
- No variables or expansion: `$VAR`, `$?`, globbing, and tilde do not exist.
- No stderr redirection (`2>`, `2>&1`) and no fd duplication.
- Pipeline status is last-stage only; no pipefail, no PIPESTATUS.
- Builtins work only outside pipelines; stages are always externals.
- Unterminated quotes are an error instead of a PS2 continuation prompt.
- Lines cap at bufio.Scanner's 64KiB default.
- The prompt prints even when stdin is not a terminal.

The self-review chapter (final PR) discusses what a production shell
would do about each.

## References

- https://pkg.go.dev/os/exec
- https://pkg.go.dev/bufio
- https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html (POSIX shell command language)
- https://github.com/codecrafters-io/build-your-own-x
