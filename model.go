package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func validate(m Model) error {
	u, e := url.Parse(m.URL)
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || redact(m.URL) != m.URL || redact(m.Name) != m.Name || m.Name == "" || m.Timeout < 5 || m.Timeout > 600 {
		return errors.New("invalid")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback())) {
		return errors.New("https")
	}
	return nil
}

type Call struct {
	Index int    `json:"index,omitempty"`
	ID    string `json:"id"`
	Type  string `json:"type"`
	Fn    struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}
type Delta struct {
	Content string
	Calls   []Call `json:"tool_calls"`
}
type Packet struct {
	Choices []struct {
		Delta, Message Delta
		Finish         string `json:"finish_reason"`
	}
	Usage struct {
		Total int `json:"total_tokens"`
	}
	Error json.RawMessage
}
type Reply struct {
	Text     string
	Calls    []Call
	Usage    int
	ChatOnly bool
}

func request(ctx context.Context, m Model, key string, messages []M, withTools bool, emit func(string)) (Reply, error) {
	var out Reply
	if e := validate(m); e != nil {
		return out, e
	}
	client := http.Client{Timeout: time.Duration(m.Timeout) * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	au, _ := ctx.Value(auditKey{}).(*audit)
	seen := map[string]bool{}
	if au != nil {
		seen = au.blocked
	}
	raw, e := json.Marshal(messages)
	if e != nil {
		return out, e
	}
	var cloned []M
	if json.Unmarshal(raw, &cloned) != nil {
		return out, errors.New("invalid")
	}
	var clean func(any) any
	clean = func(v any) any {
		switch val := v.(type) {
		case string:
			return filter(val, seen)
		case M:
			for k, x := range val {
				val[k] = clean(x)
			}
		case []any:
			for i, x := range val {
				val[i] = clean(x)
			}
		}
		return v
	}
	for _, msg := range cloned {
		clean(msg)
	}
	if au != nil && au.policy.Mode == "local" {
		tr := http.DefaultTransport.(*http.Transport).Clone()
		tr.Proxy = nil
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			h, p, e := net.SplitHostPort(addr)
			if e != nil {
				return nil, e
			}
			if h == "localhost" {
				h = "127.0.0.1"
			}
			if !net.ParseIP(h).IsLoopback() {
				return nil, errors.New("loopbackOnly")
			}
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", net.JoinHostPort(h, p))
		}
		defer tr.CloseIdleConnections()
		client.Transport = tr
	}
	body := M{"model": m.Name, "messages": cloned, "stream": true, "stream_options": M{"include_usage": true}}
	if withTools {
		tools := schemas()
		if au != nil && !au.policy.Memory {
			for i, s := range specs {
				if s.name == "get_environment_memory" {
					tools = append(tools[:i], tools[i+1:]...)
					break
				}
			}
		}
		body["tools"] = tools
	}
	for i := 0; i < 4; i++ {
		b, _ := json.Marshal(body)
		if len(b) > 48000 {
			return out, errors.New("requestLimit")
		}
		if e := au.review(ctx, m, b, len(messages) > 0 && messages[len(messages)-1]["role"] == "tool"); e != nil {
			return out, e
		}
		req, e := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(m.URL, "/")+"/chat/completions", bytes.NewReader(b))
		if e != nil {
			return out, errors.New("invalid")
		}
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		res, e := client.Do(req)
		if e != nil {
			return out, errors.New("network")
		}
		if res.StatusCode != 200 {
			res.Body.Close()
			if res.StatusCode == 400 || res.StatusCode == 422 || res.StatusCode == 501 {
				if body["stream_options"] != nil {
					delete(body, "stream_options")
					continue
				}
				if body["stream"] == true {
					body["stream"] = false
					continue
				}
				if body["tools"] != nil && messages[len(messages)-1]["role"] == "user" {
					delete(body, "tools")
					out.ChatOnly = true
					continue
				}

			}
			return out, fmt.Errorf("Model HTTP %d", res.StatusCode)
		}
		defer res.Body.Close()
		return parseReply(res.Body, out, emit)
	}
	return out, errors.New("network")
}
func parseReply(r io.Reader, out Reply, emit func(string)) (Reply, error) {
	scan := bufio.NewScanner(io.LimitReader(r, 2<<20))
	scan.Buffer(nil, 512<<10)
	finished := false
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if line == "" || strings.HasPrefix(line, ":") || strings.HasPrefix(line, "event:") {
			continue
		}
		stream := strings.HasPrefix(line, "data:")
		line = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if line == "[DONE]" {
			finished = true
			break
		}
		var p Packet
		if json.Unmarshal([]byte(line), &p) != nil || string(p.Error) != "" && string(p.Error) != "null" {
			return out, errors.New("modelFormat")
		}
		if p.Usage.Total > 0 {
			out.Usage = p.Usage.Total
		}
		if len(p.Choices) == 0 {
			continue
		}
		ch := p.Choices[0]
		d := ch.Delta
		if !stream {
			d = ch.Message
			finished = true
		}
		if ch.Finish == "length" || ch.Finish == "content_filter" {
			return out, errors.New("incomplete")
		}
		if ch.Finish == "stop" || ch.Finish == "tool_calls" {
			finished = true
		}
		out.Text += d.Content
		if len(out.Text) > 24000 {
			return out, errors.New("replyLimit")
		}
		if d.Content != "" {
			emit(out.Text)
		}
		for j, x := range d.Calls {
			n := x.Index
			if !stream {
				n = j
			}
			if n < 0 || n >= 6 {
				return out, errors.New("batchLimit")
			}
			for len(out.Calls) <= n {
				out.Calls = append(out.Calls, Call{Type: "function"})
			}
			c := &out.Calls[n]
			c.ID += x.ID
			c.Fn.Name += x.Fn.Name
			c.Fn.Arguments += x.Fn.Arguments
			if len(c.Fn.Arguments) > 12000 || len(c.ID)+len(c.Fn.Name) > 256 {
				return out, errors.New("argumentLimit")
			}
		}
	}
	if !finished || scan.Err() != nil || out.Text == "" && len(out.Calls) == 0 {
		return out, errors.New("modelFormat")
	}
	return out, nil
}
func (a *App) TestModel() (string, error) {
	ctx, e := a.begin()
	if e != nil {
		return "", e
	}
	defer a.end()
	m := a.data.Model
	if e = checkModel(a.data.Privacy, m); e != nil {
		return "", e
	}
	ctx = a.auditContext(ctx, a.data.Privacy)
	r, e := request(ctx, m, secret(modelKey(m)), []M{{"role": "system", "content": "Test only. No VM connected."}, {"role": "user", "content": "Call get_system_info once for a capability test."}}, true, func(string) {})
	if e != nil {
		return "", e
	}
	if len(r.Calls) > 0 && r.Calls[0].Fn.Name == "get_system_info" {
		return "toolOK", nil
	}
	return "chatOK", nil
}
