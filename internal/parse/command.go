package parse

import "fmt"

// Command is one evaluable simple command: what to run plus where its
// stdio should come from and go to. Empty paths mean "inherit from the
// shell". Redirection is representation, not action: files are opened by
// the evaluator, not the parser, so parsing stays side-effect free.
type Command struct {
	Argv      []string
	InPath    string
	OutPath   string
	AppendOut bool
}

// ParseCommand lifts redirection operators out of the token stream: words
// stay in argv, while each > >> < consumes the following word as its
// target. Redirects may appear anywhere in the line (POSIX allows
// `> out echo hi`), which is why this is a pass over tokens and not a
// suffix check.
//
// Last redirect of a kind wins.
// TODO: bash opens and truncates EVERY > target, not just the winning
//  one; observable with `echo x > a > b` (a exists, empty). We skip the
//  losers entirely, a deliberate simplification.
// TODO (Assumption): a redirect with no command (`> file`) is rejected,
//  though POSIX allows it as a way to create or truncate a file.
func ParseCommand(tokens []Token) (Command, error) {
	var cmd Command
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if tok.Kind == TokenWord {
			cmd.Argv = append(cmd.Argv, tok.Text)
			continue
		}
		switch tok.Text {
		case "|":
			// ParseLine owns pipe splitting; a | reaching this function is
			// a caller bug surfaced loudly instead of mis-parsed quietly.
			return Command{}, fmt.Errorf("syntax error: unexpected |")
		case ">", ">>", "<":
			if i+1 >= len(tokens) || tokens[i+1].Kind != TokenWord {
				return Command{}, fmt.Errorf("syntax error: %s needs a file name", tok.Text)
			}
			target := tokens[i+1].Text
			i++
			switch tok.Text {
			case ">":
				cmd.OutPath, cmd.AppendOut = target, false
			case ">>":
				cmd.OutPath, cmd.AppendOut = target, true
			case "<":
				cmd.InPath = target
			}
		}
	}
	if len(cmd.Argv) == 0 {
		return Command{}, fmt.Errorf("syntax error: redirect without a command")
	}
	return cmd, nil
}
