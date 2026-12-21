package main

const Dead = -1

type DFA struct {
	Name   string
	Start  int
	Accept map[int]TokenType
	Delta  func(state int, r rune) int
}

func (d DFA) Run(s string) (TokenType, bool) {
	state := d.Start
	for _, r := range s {
		state = d.Delta(state, r)
		if state == Dead {
			return REJECTED, false
		}
	}
	tok, ok := d.Accept[state]
	if !ok {
		return REJECTED, false
	}
	return tok, true
}

func isLetter(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }
func isDigit(r rune) bool  { return r >= '0' && r <= '9' }

func dfaVariable(s string) TokenType {
	d := DFA{
		Name:   "dfaVariable",
		Start:  0,
		Accept: map[int]TokenType{1: VAR},
		Delta: func(st int, r rune) int {
			switch st {
			case 0:
				if isLetter(r) || r == '_' {
					return 1
				}
			case 1:
				if isLetter(r) || isDigit(r) || r == '_' {
					return 1
				}
			}
			return Dead
		},
	}
	t, _ := d.Run(s)
	return t
}

func dfaInteger(s string) TokenType {
	d := DFA{
		Name:   "dfaInteger",
		Start:  0,
		Accept: map[int]TokenType{1: INT_LIT},
		Delta: func(st int, r rune) int {
			if (st == 0 || st == 1) && isDigit(r) {
				return 1
			}
			return Dead
		},
	}
	t, _ := d.Run(s)
	return t
}

func dfaAssignOp(s string) TokenType {
	d := DFA{
		Name:   "dfaAssignOp",
		Start:  0,
		Accept: map[int]TokenType{1: ASSIGN},
		Delta: func(st int, r rune) int {
			if st == 0 && r == '=' {
				return 1
			}
			return Dead
		},
	}
	t, _ := d.Run(s)
	return t
}

func dfaArithOp(s string) TokenType {
	d := DFA{
		Name:   "dfaArithOp",
		Start:  0,
		Accept: map[int]TokenType{1: ARITH_OP},
		Delta: func(st int, r rune) int {
			if st == 0 && (r == '+' || r == '-' || r == '*' || r == '/') {
				return 1
			}
			return Dead
		},
	}
	t, _ := d.Run(s)
	return t
}

func dfaDelimiter(s string) TokenType {
	d := DFA{
		Name:   "dfaDelimiter",
		Start:  0,
		Accept: map[int]TokenType{1: LPAREN, 2: RPAREN, 3: SEMI},
		Delta: func(st int, r rune) int {
			if st != 0 {
				return Dead
			}
			switch r {
			case '(':
				return 1
			case ')':
				return 2
			case ';':
				return 3
			}
			return Dead
		},
	}
	t, _ := d.Run(s)
	return t
}

func Classify(s string) TokenType {
	dfas := []func(string) TokenType{
		dfaVariable, dfaInteger, dfaAssignOp, dfaArithOp, dfaDelimiter,
	}
	for _, f := range dfas {
		if t := f(s); t != REJECTED {
			return t
		}
	}
	return REJECTED
}

func Tokenize(parts []string) ([]TokenType, bool) {
	toks := make([]TokenType, 0, len(parts))
	for _, p := range parts {
		t := Classify(p)
		if t == REJECTED {
			return nil, false
		}
		toks = append(toks, t)
	}
	return toks, true
}
