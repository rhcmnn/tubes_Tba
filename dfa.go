package main

// DFAType merepresentasikan jenis token yang dikenali oleh masing-masing DFA.
type DFAType string

const (
	TokenVariable  DFAType = "Variable"
	TokenInteger   DFAType = "Integer"
	TokenAssignOp  DFAType = "AssignOp"
	TokenArithOp   DFAType = "ArithOp"
	TokenDelimiter DFAType = "Delimiter"
	TokenInvalid   DFAType = "Invalid"
)

// ============================================================================
// 1. DFA VARIABLE
// Transisi:
//   q0 --(A-Z, a-z, _)--> q1 | selain itu --> q2
//   q1 --(A-Z, a-z, 0-9, _)--> q1 | selain itu --> q2
//   q2 --(apa pun)--> q2
// Accepting state: q1
// ============================================================================

func RunDFACharVariable(state int, ch rune) int {
	switch state {
	case 0: // q0
		if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == '_' {
			return 1 // q1
		}
		return 2 // q2
	case 1: // q1
		if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '_' {
			return 1 // q1
		}
		return 2 // q2
	default: // q2
		return 2 // q2
	}
}

func IsValidVariable(input string) bool {
	if len(input) == 0 {
		return false
	}
	state := 0
	for _, ch := range input {
		state = RunDFACharVariable(state, ch)
	}
	return state == 1
}

// ============================================================================
// 2. DFA INTEGER
// Transisi:
//   q0 --(0-9)--> q1 | selain digit --> q2
//   q1 --(0-9)--> q1 | selain digit --> q2
//   q2 --(apa pun)--> q2
// Accepting state: q1
// ============================================================================

func RunDFACharInteger(state int, ch rune) int {
	switch state {
	case 0: // q0
		if ch >= '0' && ch <= '9' {
			return 1 // q1
		}
		return 2 // q2
	case 1: // q1
		if ch >= '0' && ch <= '9' {
			return 1 // q1
		}
		return 2 // q2
	default: // q2
		return 2 // q2
	}
}

func IsValidInteger(input string) bool {
	if len(input) == 0 {
		return false
	}
	state := 0
	for _, ch := range input {
		state = RunDFACharInteger(state, ch)
	}
	return state == 1
}

// ============================================================================
// 3. DFA ASSIGNOP
// Transisi:
//   q0 --(=)--> q1 | selain = --> q2
//   q1 --(apa pun)--> q2
//   q2 --(apa pun)--> q2
// Accepting state: q1
// ============================================================================

func RunDFACharAssignOp(state int, ch rune) int {
	switch state {
	case 0: // q0
		if ch == '=' {
			return 1 // q1
		}
		return 2 // q2
	case 1: // q1
		return 2 // q2
	default: // q2
		return 2 // q2
	}
}

func IsValidAssignOp(input string) bool {
	if len(input) == 0 {
		return false
	}
	state := 0
	for _, ch := range input {
		state = RunDFACharAssignOp(state, ch)
	}
	return state == 1
}

// ============================================================================
// 4. DFA ARITHOP
// Transisi:
//   q0 --(+, -, *, /)--> q1 | selain +, -, *, / --> q2
//   q1 --(apa pun)--> q2
//   q2 --(apa pun)--> q2
// Accepting state: q1
// ============================================================================

func RunDFACharArithOp(state int, ch rune) int {
	switch state {
	case 0: // q0
		if ch == '+' || ch == '-' || ch == '*' || ch == '/' {
			return 1 // q1
		}
		return 2 // q2
	case 1: // q1
		return 2 // q2
	default: // q2
		return 2 // q2
	}
}

func IsValidArithOp(input string) bool {
	if len(input) == 0 {
		return false
	}
	state := 0
	for _, ch := range input {
		state = RunDFACharArithOp(state, ch)
	}
	return state == 1
}

// ============================================================================
// 5. DFA DELIMITER
// Transisi:
//   q0 --((, ), ;)--> q1 | selain (, ), ; --> q2
//   q1 --(apa pun)--> q2
//   q2 --(apa pun)--> q2
// Accepting state: q1
// ============================================================================

func RunDFACharDelimiter(state int, ch rune) int {
	switch state {
	case 0: // q0
		if ch == '(' || ch == ')' || ch == ';' {
			return 1 // q1
		}
		return 2 // q2
	case 1: // q1
		return 2 // q2
	default: // q2
		return 2 // q2
	}
}

func IsValidDelimiter(input string) bool {
	if len(input) == 0 {
		return false
	}
	state := 0
	for _, ch := range input {
		state = RunDFACharDelimiter(state, ch)
	}
	return state == 1
}

// ============================================================================
// FUNGSI BANTUAN UNTUK MEMANGGIL SEMUA DFA
// ============================================================================

func MatchDFA(dfaType DFAType, input string) bool {
	switch dfaType {
	case TokenVariable:
		return IsValidVariable(input)
	case TokenInteger:
		return IsValidInteger(input)
	case TokenAssignOp:
		return IsValidAssignOp(input)
	case TokenArithOp:
		return IsValidArithOp(input)
	case TokenDelimiter:
		return IsValidDelimiter(input)
	default:
		return false
	}
}

func ClassifyToken(token string) DFAType {
	switch {
	case IsValidVariable(token):
		return TokenVariable
	case IsValidInteger(token):
		return TokenInteger
	case IsValidAssignOp(token):
		return TokenAssignOp
	case IsValidArithOp(token):
		return TokenArithOp
	case IsValidDelimiter(token):
		return TokenDelimiter
	default:
		return TokenInvalid
	}
}
