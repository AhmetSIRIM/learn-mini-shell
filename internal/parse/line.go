package parse

import "fmt"

// ParseLine splits a token stream on unquoted pipes and parses each
// segment as one Command. A single command is just a one-stage pipeline;
// callers get a uniform shape either way.
//
// The split happens on TOKENS, not on the raw string: by the time tokens
// exist, a quoted "|" is already a Word carrying data, so this function
// cannot be fooled by quoting. That property was the whole point of
// building the tokenizer before the operators that depend on it.
func ParseLine(tokens []Token) ([]Command, error) {
	var pipeline []Command
	segment := make([]Token, 0, len(tokens))

	flush := func() error {
		if len(segment) == 0 {
			return fmt.Errorf("syntax error: empty pipeline stage")
		}
		cmd, err := ParseCommand(segment)
		if err != nil {
			return err
		}
		pipeline = append(pipeline, cmd)
		segment = segment[:0]
		return nil
	}

	for _, tok := range tokens {
		if tok.Kind == TokenOp && tok.Text == "|" {
			if err := flush(); err != nil {
				return nil, err
			}
			continue
		}
		segment = append(segment, tok)
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return pipeline, nil
}
