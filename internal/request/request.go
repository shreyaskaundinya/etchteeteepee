package request

import (
	"errors"
	"fmt"
	"io"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	stateMachine := NewFSM()

	b := make([]byte, 8)

	for {
		nRead, err := reader.Read(b)
		if err != nil {
			if errors.Is(err, io.EOF) {
				err := stateMachine.processToken(EOF)
				if err != nil {
					return nil, err
				}

				return stateMachine.Request, nil
			}

			return nil, err
		}

		nProcessed, err := stateMachine.parse(b[:nRead])
		if err != nil {
			return nil, err
		}

		if nProcessed != nRead {
			return nil, fmt.Errorf("UNPROCESSED processed != read [%d != %d]; %q", nProcessed, nRead, string(b))
		}
	}
}

type State uint32

const (
	StateNil State = iota
	StateMethod
	StateEndpoint
	StateHTTPVersion
	StateBlackHole
	StateEOF
)

type fsm struct {
	currState    State
	Request      *Request
	TokenContext string
}

func NewFSM() *fsm {
	return &fsm{
		Request:   &Request{},
		currState: StateMethod,
	}
}

func (f *fsm) processEOF(token string) error {
	if token != EOF {
		return errors.New("panic: NOT EOF TOKEN")
	}

	f.currState = StateEOF
	f.TokenContext = ""

	return nil
}

func (f *fsm) processHTTPVersion() error {
	f.TokenContext = f.TokenContext[:len(f.TokenContext)-1]

	if len(f.TokenContext) < 6 {
		return errors.New("[StateHTTPVersion] invalid token length")
	}

	if f.TokenContext[:4] != "HTTP" {
		return errors.New("[StateHTTPVersion] http version doesnt start with HTTP")
	}

	f.Request.RequestLine.HttpVersion = f.TokenContext[5:]

	return nil
}

const (
	EOF = "~~EOF~~"
)

func (f *fsm) processToken(token string) error {
	switch f.currState {
	case StateEOF:
		return errors.New("[StateEOF] cannot process tokens beyond EOF")
	case StateMethod:
		switch token {
		case EOF:
			f.Request.RequestLine.Method = f.TokenContext
			return f.processEOF(token)
		case " ":
			switch f.TokenContext {
			case "GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS":
				break
			default:
				return errors.New("[StateMethod] unknown method")
			}

			f.Request.RequestLine.Method = f.TokenContext
			f.currState = StateEndpoint
			f.TokenContext = ""

			return nil
		default:
			f.TokenContext += token
			return nil
		}
	case StateEndpoint:
		switch token {
		case EOF:
			f.Request.RequestLine.RequestTarget = f.TokenContext

			return f.processEOF(token)
		case " ":
			f.Request.RequestLine.RequestTarget = f.TokenContext
			f.currState = StateHTTPVersion
			f.TokenContext = ""

			return nil
		default:
			f.TokenContext += token
		}
	case StateHTTPVersion:
		switch token {
		case EOF:
			err := f.processHTTPVersion()
			if err != nil {
				return err
			}

			return f.processEOF(token)
		case "\n":
			if f.TokenContext[len(f.TokenContext)-1] != '\r' {
				return errors.New("[StateHTTPVersion] does not end with registered nurse")
			}

			err := f.processHTTPVersion()
			if err != nil {
				return err
			}

			f.currState = StateBlackHole
		default:
			f.TokenContext += token
		}
	case StateBlackHole:
		return nil
	default:
		return errors.New("[FSM] entered wrong state")
	}

	return nil
}

func (f *fsm) parse(request []byte) (int, error) {
	for i := range len(request) {
		c := request[i]

		err := f.processToken(string(c))
		if err != nil {
			return i, err
		}
	}

	return len(request), nil
}
