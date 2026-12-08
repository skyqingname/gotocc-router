package service

import (
	"bytes"
	"strconv"
	"strings"
)

// rawJSONMaySpell reports whether any JSON string in raw can decode to text
// containing literal. literal must consist of characters whose only JSON
// escape is \uXXXX (letters, digits, '-', '_'), so a decoded occurrence is
// either verbatim in raw or involves a \u escape of one of its characters.
// A false result therefore proves absence without decoding the document.
func rawJSONMaySpell(raw []byte, literal string) bool {
	if bytes.Contains(raw, []byte(literal)) {
		return true
	}
	for {
		at := bytes.Index(raw, []byte(`\u`))
		if at < 0 {
			return false
		}
		raw = raw[at+2:]
		code, err := strconv.ParseUint(string(raw[:min(4, len(raw))]), 16, 16)
		if err != nil || strings.ContainsRune(literal, rune(code)) {
			return true
		}
	}
}
