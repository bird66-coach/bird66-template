package core

// The size of the knowledge base against the model's context (FR-37). All of it goes to the
// model on every turn, so it has a budget. The size is an estimate, made here and not asked
// of the vendor: to ask is to send the text before the operator has published it. The
// vendor's own figures are that a million tokens is about 2.5 million characters, or 555 words
// for each thousand tokens. Bytes are counted in place of characters: they are the same for plain English and
// more for every other script, which leans to refusing.

// Tokens is about how many tokens n bytes of text are, rounded up.
func Tokens(n int) int { return (2*n + 4) / 5 }

// TokenBytes is the most bytes of text that are no more than so many tokens.
func TokenBytes(tokens int) int { return tokens * 5 / 2 }

// Budget is how much of a model's window the knowledge base may fill: half. The persona, the
// course, the conversation and the answer need the rest, and an estimate must be allowed to
// be wrong. It is a ceiling on what a turn costs too.
func Budget(window int) int { return window / 2 }

// Words is about how many words so many tokens are, for showing.
func Words(tokens int) int { return tokens * 555 / 1000 }
