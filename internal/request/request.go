package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
)

// ============================
type ParserState string

const (
	INITIALIZED ParserState = "init"
	DONE        ParserState = "done"
	ERROR       ParserState = "error"
)

type Request struct {
	state       ParserState
	RequestLine RequestLine
}

func (r *Request) done() bool {
	return r.state == DONE || r.state == ERROR
}

func (r *Request) parse(data []byte) (int, error) {
	consumed := 0

outer:
	for {
		switch r.state {
		case INITIALIZED:
			requestLine, n, err := parseRequestLine(data)
			if err != nil {
				r.state = ERROR
				break outer
			}

			if n == 0 {
				break outer
			}

			r.RequestLine = *requestLine
			r.state = DONE
			break outer
		case DONE:
			break outer
		case ERROR:
			return 0, errors.New("something went wrong")
		}
	}
	return consumed, nil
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
		if readToIndex >= len(buf) { // doesnt this need to be greater or equal?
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

	requestLineText := data[:idx]
	requestLine, err := requestLineFromString(requestLineText)
	if err != nil {
		return nil, 0, err
	}
	return requestLine, idx + len([]byte(crlf)), nil
}

func requestLineFromString(b []byte) (*RequestLine, error) {
	parts := bytes.Split(b, []byte(" "))
	if len(parts) != 3 {
		return nil, fmt.Errorf("poorly formatted request-line: %s", b)
	}

	method := string(parts[0])
	supportedMethods := []string{"GET", "PUT", "POST", "PATCH", "DELETE", "OPTIONS"}
	if found := slices.Contains(supportedMethods, method); !found {
		return nil, fmt.Errorf("Unsupported method found")
	}

	requestTarget := parts[1]

	versionParts := bytes.Split(parts[2], []byte("/"))
	if len(versionParts) != 2 {
		return nil, fmt.Errorf("malformed start-line: %s", b)
	}

	httpPart := versionParts[0]
	if string(httpPart) != "HTTP" {
		return nil, fmt.Errorf("unrecognized HTTP-version: %s", httpPart)
	}
	version := versionParts[1]
	if string(version) != "1.1" {
		return nil, fmt.Errorf("unrecognized HTTP-version: %s", version)
	}

	return &RequestLine{
		Method:        string(method),
		RequestTarget: string(requestTarget),
		HttpVersion:   string(version),
	}, nil
}
