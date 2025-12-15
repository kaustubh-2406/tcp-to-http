package headers

import (
	"bytes"
	"fmt"
	"strings"
)

var crlf = []byte("\r\n")
var crlfLength = len(crlf)

var InvalidFieldLine = fmt.Errorf("Invalid field line")
var InvalidFieldName = fmt.Errorf("Invalid field name")
var ParsingFailed = fmt.Errorf("Parsing failed")

type Headers map[string]string

func (h *Headers) Append(fieldName, fieldValue string) {
	formattedFieldname := strings.ToLower(fieldName)

	value, found := h.Get(formattedFieldname)
	if found {
		fieldValue = value + ", " + fieldValue
	}

	(*h)[formattedFieldname] = fieldValue
}

func (h *Headers) Get(fieldName string) (string, bool) {
	formattedFieldname := strings.ToLower(fieldName)
	value, ok := (*h)[formattedFieldname]
	return value, ok
}

func (h *Headers) Parse(data []byte) (n int, done bool, err error) {
	consumed := 0
	emptyNewFieldLine := false

	for !emptyNewFieldLine {
		headerIdx := bytes.Index(data, crlf)
		if headerIdx == -1 {
			return consumed, false, nil
		}

		// check if its last line
		if headerIdx == 0 {
			emptyNewFieldLine = true
			consumed += crlfLength
			return consumed, true, nil
		}

		header := data[:headerIdx]
		readCount, err := parseHeaderLine(h, header)
		if err != nil {
			return 0, false, ParsingFailed
		}
		readThisIteration := readCount + crlfLength
		consumed += readThisIteration
		data = data[readThisIteration:]
	}

	return consumed, false, nil
}

func NewHeaders() Headers {
	return make(Headers)
}

// =========
func parseHeaderLine(h *Headers, headerLine []byte) (int, error) {
	parts := bytes.SplitN(headerLine, []byte(":"), 2)
	if len(parts) != 2 {
		return 0, InvalidFieldLine
	}

	fieldname := parts[0]
	valid := validateFieldName(fieldname)
	if !valid {
		return 0, InvalidFieldName
	}

	fieldvalue := parts[1]
	fieldvalue = bytes.TrimSpace(fieldvalue)

	h.Append(string(fieldname), string(fieldvalue))
	return len(headerLine), nil
}

// Uppercase letters: A-Z
// Lowercase letters: a-z
// Digits: 0-9
// Special characters: !, #, $, %, &, ', *, +, -, ., ^, _, `, |, ~
func validateFieldName(fieldname []byte) bool {
	if len(fieldname) <= 0 || fieldname[len(fieldname)-1] == ' ' {
		return false
	}

	valid := true
	supportedChars := []byte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!#$%&'*+-.^_`|~")

	for _, b := range fieldname {
		if bytes.IndexByte(supportedChars, b) == -1 {
			valid = false
			break
		}
	}

	return valid
}
