package request

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// ============================
type ParserState int

const (
	INITIALIZED ParserState = iota
	DONE
)

type Request struct {
	state       ParserState
	RequestLine RequestLine
}

func (r *Request) done() bool {
	return r.state == DONE
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

// ======================
const BUFFER_LENGTH int = 8

func RequestFromReader(reader io.Reader) (*Request, error) {
	r := &Request{state: INITIALIZED}

	buf := make([]byte, BUFFER_LENGTH)
	readToIndex := 0

	for !r.done() {
		// Grow buffer if full
		if readToIndex == len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		// Read into buffer at readToIndex
		n, err := reader.Read(buf[readToIndex:])
		if err == io.EOF {
			r.state = DONE
		} else if err != nil {
			return nil, err
		}

		readToIndex += n

		// Parse only the data we actually have
		consumed, err := r.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}

		if consumed > 0 {
			// Shift remaining bytes to the beginning
			copy(buf, buf[consumed:readToIndex])
			readToIndex -= consumed
		}
	}

	return r, nil
}

const crlf = "\r\n"

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	idx := bytes.Index(data, []byte(crlf))
	if idx == -1 {
		return nil, 0, nil
	}

	requestLineText := string(data[:idx])
	requestLine, err := requestLineFromString(requestLineText)
	if err != nil {
		return nil, 0, err
	}
	return requestLine, idx + 2, nil
}

func requestLineFromString(str string) (*RequestLine, error) {
	parts := strings.Split(str, " ")
	if len(parts) != 3 {
		return nil, fmt.Errorf("poorly formatted request-line: %s", str)
	}

	method := parts[0]
	for _, c := range method {
		if c < 'A' || c > 'Z' {
			return nil, fmt.Errorf("invalid method: %s", method)
		}
	}

	requestTarget := parts[1]

	versionParts := strings.Split(parts[2], "/")
	if len(versionParts) != 2 {
		return nil, fmt.Errorf("malformed start-line: %s", str)
	}

	httpPart := versionParts[0]
	if httpPart != "HTTP" {
		return nil, fmt.Errorf("unrecognized HTTP-version: %s", httpPart)
	}
	version := versionParts[1]
	if version != "1.1" {
		return nil, fmt.Errorf("unrecognized HTTP-version: %s", version)
	}

	return &RequestLine{
		Method:        method,
		RequestTarget: requestTarget,
		HttpVersion:   versionParts[1],
	}, nil
}

func (r *Request) parse(data []byte) (int, error) {
	switch r.state {
	case INITIALIZED:
		requestLine, n, err := parseRequestLine(data)
		if err != nil {
			// something actually went wrong
			return 0, err
		}
		if n == 0 {
			// just need more data
			return 0, nil
		}
		r.RequestLine = *requestLine
		r.state = DONE
		return n, nil
	case DONE:
		return 0, fmt.Errorf("error: trying to read data in a done state")
	default:
		return 0, fmt.Errorf("unknown state")
	}
}
