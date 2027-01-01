package genericshellscriptutils

import (
	"errors"
	"regexp"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

var ErrVariableNotFound = errors.New("shell variable not found")
var ErrInvalidVariableName = errors.New("invalid shell variable name")

var (
	variableNameRegex        = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	assignmentRegex          = regexp.MustCompile(`^(\s*)((?:export|readonly)\s+)?([A-Za-z_][A-Za-z0-9_]*)=`)
	setRegex                 = regexp.MustCompile(`^\s*set(\s|$)`)
	functionKeywordRegex     = regexp.MustCompile(`^\s*function\s+[^\s(){}]+`)
	functionParenthesesRegex = regexp.MustCompile(`^\s*[^\s(){}=$'"]+\s*\(\s*\)`)
	heredocRegex             = regexp.MustCompile(`(?:^|[^<])<<(-?)\s*(?:'([^']+)'|"([^"]+)"|\\?([A-Za-z_][A-Za-z0-9_]*))`)
)

// A found global assignment of a variable.
type assignment struct {
	lineIndex int

	// Everything in front of the value (indentation, prefix, name and '=').
	beforeValue string

	// Everything after the value (e.g. a trailing comment).
	afterValue string

	value string
}

// Returns the last value set to the global variable varName in the content of a shell script.
//
// Variables inside functions and here-documents are ignored.
// If the variable is not defined an error wrapping ErrVariableNotFound is returned.
func ReadVariableAsString(scriptContent string, varName string) (string, error) {
	err := checkVariableName(varName)
	if err != nil {
		return "", err
	}

	lines, _ := splitLines(scriptContent)

	found, err := findLastGlobalAssignment(lines, varName)
	if err != nil {
		return "", err
	}

	if found == nil {
		return "", tracederrors.TracedErrorf("%w: variable '%s' is not defined in the global scope of the script.", ErrVariableNotFound, varName)
	}

	return found.value, nil
}

// Sets the string variable varName in the content of a shell script.
//
// Returns the new content and whether the content was changed.
//
//   - If the variable is defined its last global definition is overwritten.
//   - If the variable is not defined it is added to the global variable declaration on top of the script.
//   - If the variable already has the requested value the content is returned unchanged.
func WriteStringVariable(scriptContent string, varName string, value string) (string, bool, error) {
	err := checkVariableName(varName)
	if err != nil {
		return "", false, err
	}

	if strings.ContainsAny(value, "\n\r\x00") {
		return "", false, tracederrors.TracedErrorf("The value of variable '%s' must not contain line breaks or NUL characters.", varName)
	}

	lines, trailingNewline := splitLines(scriptContent)

	found, err := findLastGlobalAssignment(lines, varName)
	if err != nil {
		return "", false, err
	}

	if found != nil {
		if found.value == value {
			return scriptContent, false, nil
		}

		lines[found.lineIndex] = found.beforeValue + quoteForShell(value) + found.afterValue
	} else {
		lines = insertLine(lines, varName+"="+quoteForShell(value))
	}

	return joinLines(lines, trailingNewline), true, nil
}

func checkVariableName(varName string) error {
	if varName == "" {
		return tracederrors.TracedErrorEmptyString("varName")
	}

	if !variableNameRegex.MatchString(varName) {
		return tracederrors.TracedErrorf("%w: '%s'", ErrInvalidVariableName, varName)
	}

	return nil
}

func splitLines(content string) ([]string, bool) {
	if content == "" {
		return []string{}, true
	}

	trailingNewline := strings.HasSuffix(content, "\n")

	return strings.Split(strings.TrimSuffix(content, "\n"), "\n"), trailingNewline
}

func joinLines(lines []string, trailingNewline bool) string {
	ret := strings.Join(lines, "\n")

	if trailingNewline && len(lines) > 0 {
		ret += "\n"
	}

	return ret
}

func quoteForShell(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// Removes the content of quoted strings and comments. Used to count braces and to find here-documents.
func stripQuotedAndComment(line string) string {
	var sb strings.Builder

	inSingle := false
	inDouble := false

	for i := 0; i < len(line); i++ {
		c := line[i]

		switch {
		case inSingle:
			if c == '\'' {
				inSingle = false
			}
		case inDouble:
			if c == '\\' {
				i++
			} else if c == '"' {
				inDouble = false
			}
		case c == '\\':
			i++
		case c == '\'':
			inSingle = true
		case c == '"':
			inDouble = true
		case c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return sb.String()
		default:
			sb.WriteByte(c)
		}
	}

	return sb.String()
}

func isFunctionHeader(line string) bool {
	return functionKeywordRegex.MatchString(line) || functionParenthesesRegex.MatchString(line)
}

// Returns the end marker of a here-document started on this line.
func findHeredoc(line string, code string) (string, bool, bool) {
	if !strings.Contains(code, "<<") {
		return "", false, false
	}

	match := heredocRegex.FindStringSubmatch(line)
	if match == nil {
		return "", false, false
	}

	delimiter := match[2] + match[3] + match[4]

	return delimiter, match[1] == "-", true
}

// Finds the last assignment of varName in the global scope.
// Returns nil if there is none.
func findLastGlobalAssignment(lines []string, varName string) (*assignment, error) {
	lastIndex := -1
	lastValueStart := 0

	inFunction := false
	functionOpened := false
	braceDepth := 0

	heredocDelimiter := ""
	heredocStripTabs := false

	for i, line := range lines {
		if heredocDelimiter != "" {
			candidate := strings.TrimSuffix(line, "\r")
			if heredocStripTabs {
				candidate = strings.TrimLeft(candidate, "\t")
			}

			if candidate == heredocDelimiter {
				heredocDelimiter = ""
			}

			continue
		}

		code := stripQuotedAndComment(line)

		if !inFunction && isFunctionHeader(line) {
			inFunction = true
			functionOpened = false
			braceDepth = 0
		}

		if inFunction {
			for j := 0; j < len(code); j++ {
				switch code[j] {
				case '{':
					braceDepth++
					functionOpened = true
				case '}':
					braceDepth--
				}
			}

			if functionOpened && braceDepth <= 0 {
				inFunction = false
			}
		} else {
			loc := assignmentRegex.FindStringSubmatchIndex(line)
			if loc != nil && line[loc[6]:loc[7]] == varName {
				lastIndex = i
				lastValueStart = loc[1]
			}
		}

		delimiter, stripTabs, ok := findHeredoc(line, code)
		if ok {
			heredocDelimiter = delimiter
			heredocStripTabs = stripTabs
		}
	}

	if lastIndex < 0 {
		return nil, nil
	}

	line := lines[lastIndex]

	value, length, err := parseShellValue(line[lastValueStart:])
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to parse the value of variable '%s' in line '%d': %w", varName, lastIndex+1, err)
	}

	return &assignment{
		lineIndex:   lastIndex,
		beforeValue: line[:lastValueStart],
		afterValue:  line[lastValueStart+length:],
		value:       value,
	}, nil
}

// Parses the value of an assignment (the text after the '=').
//
// Returns the value, and the number of bytes which belong to the value.
// No variable expansion is performed.
func parseShellValue(raw string) (string, int, error) {
	var sb strings.Builder

	i := 0
	for i < len(raw) {
		c := raw[i]

		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == ';':
			return sb.String(), i, nil

		case c == '\'':
			closing := strings.IndexByte(raw[i+1:], '\'')
			if closing < 0 {
				return "", 0, tracederrors.TracedError("Unterminated single quote. Only single line values are supported.")
			}

			sb.WriteString(raw[i+1 : i+1+closing])
			i += closing + 2

		case c == '"':
			i++
			closed := false
			for i < len(raw) && !closed {
				d := raw[i]

				switch {
				case d == '"':
					closed = true
					i++
				case d == '\\' && i+1 < len(raw) && strings.IndexByte("\"\\$`", raw[i+1]) >= 0:
					sb.WriteByte(raw[i+1])
					i += 2
				case d == '$' && i+1 < len(raw) && raw[i+1] == '(':
					end := skipParentheses(raw, i+1)
					sb.WriteString(raw[i:end])
					i = end
				default:
					sb.WriteByte(d)
					i++
				}
			}

			if !closed {
				return "", 0, tracederrors.TracedError("Unterminated double quote. Only single line values are supported.")
			}

		case c == '\\':
			if i+1 < len(raw) {
				sb.WriteByte(raw[i+1])
			}
			i += 2

		case c == '$' && i+1 < len(raw) && raw[i+1] == '(':
			end := skipParentheses(raw, i+1)
			sb.WriteString(raw[i:end])
			i = end

		case c == '`':
			closing := strings.IndexByte(raw[i+1:], '`')
			if closing < 0 {
				return "", 0, tracederrors.TracedError("Unterminated backtick. Only single line values are supported.")
			}

			sb.WriteString(raw[i : i+closing+2])
			i += closing + 2

		default:
			sb.WriteByte(c)
			i++
		}
	}

	return sb.String(), len(raw), nil
}

// Returns the index after the parenthesis matching the one at index open.
// If there is no matching parenthesis the length of raw is returned.
func skipParentheses(raw string, open int) int {
	depth := 0

	for i := open; i < len(raw); i++ {
		switch raw[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		case '\'':
			closing := strings.IndexByte(raw[i+1:], '\'')
			if closing < 0 {
				return len(raw)
			}
			i += closing + 1
		case '"':
			i++
			for i < len(raw) && raw[i] != '"' {
				if raw[i] == '\\' {
					i++
				}
				i++
			}
		}
	}

	return len(raw)
}

// Inserts the new line into the global variable declaration on top of the script.
func insertLine(lines []string, newLine string) []string {
	pos, addBlankLine := findInsertPosition(lines)

	ret := make([]string, 0, len(lines)+2)
	ret = append(ret, lines[:pos]...)
	ret = append(ret, newLine)
	if addBlankLine {
		ret = append(ret, "")
	}
	ret = append(ret, lines[pos:]...)

	return ret
}

// Finds the position where a new global variable is inserted.
//
// The header of a script consists of the shebang, comments, blank lines, 'set' lines and global assignments.
// It ends with the first other line (e.g. a command or a function).
func findInsertPosition(lines []string) (int, bool) {
	lastAssignment := -1
	lastSet := -1
	headerEnd := len(lines)

header:
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		switch {
		case trimmed == "" || strings.HasPrefix(trimmed, "#"):
		case setRegex.MatchString(line):
			lastSet = i
		case assignmentRegex.MatchString(line):
			lastAssignment = i
		default:
			headerEnd = i
			break header
		}
	}

	if lastAssignment >= 0 {
		return lastAssignment + 1, false
	}

	pos := 0
	if len(lines) > 0 && strings.HasPrefix(lines[0], "#!") {
		pos = 1
	}

	i := pos
	for i < headerEnd && strings.HasPrefix(strings.TrimSpace(lines[i]), "#") {
		i++
	}

	if i > pos && i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		pos = i + 1
	}

	if lastSet+1 > pos {
		pos = lastSet + 1
	}

	addBlankLine := pos < len(lines) && strings.TrimSpace(lines[pos]) != ""

	return pos, addBlankLine
}
