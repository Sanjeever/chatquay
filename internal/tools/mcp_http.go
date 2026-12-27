package tools

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"time"
)

var mcpHTTP = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type httpSession struct {
	// endpoint is fixed for the lifetime of a generation.
	endpoint string
	// bearer is resolved for this endpoint in the OS credential store.
	bearer string
	// id is issued by the server on initialize.
	id string
	// version is the negotiated protocol version.
	version string
	// remaining bounds total response data across discovery and calls.
	remaining int64
}

func (s *httpSession) send(ctx context.Context, method string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, s.endpoint, body)
	if err != nil {
		return nil, errors.New("invalid MCP HTTP request")
	}
	req.Header.Set("Accept", "application/json, text/event-stream")
	if s.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+s.bearer)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if s.id != "" {
		req.Header.Set("MCP-Session-Id", s.id)
	}
	if s.version != "" {
		req.Header.Set("MCP-Protocol-Version", s.version)
	}
	resp, err := mcpHTTP.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("cannot connect to MCP server")
	}
	return resp, nil
}

func (s *httpSession) post(parent context.Context, value any, id int, result any) error {
	data, err := json.Marshal(value)
	if err != nil || len(data) > maxMCPFrame || s.remaining <= 0 {
		return errors.New("MCP request exceeds session limits")
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	resp, err := s.send(ctx, http.MethodPost, bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if id == 0 && resp.StatusCode == http.StatusAccepted {
		return nil
	}
	if id == 0 || resp.StatusCode != http.StatusOK {
		return fmt.Errorf("MCP server returned HTTP %d", resp.StatusCode)
	}
	if s.version == "" {
		s.id = resp.Header.Get("MCP-Session-Id")
		if len(s.id) > 1024 {
			s.id = ""
			return errors.New("invalid MCP session ID")
		}
	}
	r := &io.LimitedReader{R: resp.Body, N: s.remaining + 1}
	defer func() { s.remaining = r.N - 1 }()
	kind, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil {
		return errors.New("missing MCP response content type")
	}
	var raw []byte
	switch kind {
	case "application/json":
		raw, err = io.ReadAll(io.LimitReader(r, maxMCPFrame+1))
	case "text/event-stream":
		raw, err = readMCPEvents(r, id)
	default:
		return errors.New("unsupported MCP response format")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil || len(raw) > maxMCPFrame || r.N == 0 {
		return errors.New("invalid or oversized MCP response")
	}
	var reply struct {
		// JSONRPC is the envelope version.
		JSONRPC string
		// ID correlates the reply with this POST.
		ID int
		// Result holds the requested protocol payload.
		Result json.RawMessage
		// Error is kept out of diagnostics.
		Error json.RawMessage
	}
	if json.Unmarshal(raw, &reply) != nil || reply.JSONRPC != "2.0" || reply.ID != id || len(reply.Error) != 0 || json.Unmarshal(reply.Result, result) != nil {
		return errors.New("MCP request failed")
	}
	return nil
}

func readMCPEvents(r io.Reader, id int) ([]byte, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), maxMCPFrame)
	var frame bytes.Buffer
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) > 0 {
			if data, ok := bytes.CutPrefix(line, []byte("data:")); ok {
				if frame.Len()+len(data)+1 > maxMCPFrame {
					return nil, errors.New("MCP event too large")
				}
				frame.Write(bytes.TrimPrefix(data, []byte(" ")))
				frame.WriteByte('\n')
			}
			continue
		}
		if frame.Len() == 0 {
			continue
		}
		var event struct {
			// ID is absent on server notifications.
			ID int
			// Method distinguishes server requests from results.
			Method string
		}
		if json.Unmarshal(frame.Bytes(), &event) != nil {
			return nil, errors.New("invalid MCP event")
		}
		if event.ID == id && event.Method == "" {
			return frame.Bytes(), nil
		}
		frame.Reset()
	}
	return nil, errors.New("MCP stream ended without a response")
}

func (s *httpSession) close() {
	if s.id == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Session termination is advisory. The server may reject DELETE with 405.
	resp, err := s.send(ctx, http.MethodDelete, nil)
	if err == nil {
		resp.Body.Close()
	}
	s.id = ""
}
