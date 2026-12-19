// Package discord shows "what I'm playing" in the Discord app (Rich Presence).
// It talks to the Discord desktop app over its local pipe (\\.\pipe\discord-ipc-N):
// nothing goes over the internet from Nexo, and nothing happens if Discord is closed.
package discord

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

// Frame opcodes of Discord's local RPC protocol.
const (
	opHandshake = 0
	opFrame     = 1
	opClose     = 2
)

// maxFrame guards against a bad length on the pipe.
const maxFrame = 1 << 20

// Activity is what Discord shows under the user's name.
type Activity struct {
	Details    string // first line, e.g. "Minecraft 1.21.1 · Fabric"
	State      string // second line, e.g. the instance name
	Start      int64  // Unix seconds the game started (Discord shows "elapsed")
	LargeImage string // asset key uploaded in the Discord app, or an https URL
	LargeText  string // tooltip of the large image
	ButtonText string // optional link button
	ButtonURL  string
}

func writeFrame(w io.Writer, op uint32, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	buf := make([]byte, 8+len(body))
	binary.LittleEndian.PutUint32(buf[0:4], op)
	binary.LittleEndian.PutUint32(buf[4:8], uint32(len(body)))
	copy(buf[8:], body)
	_, err = w.Write(buf)
	return err
}

func readFrame(r io.Reader) (uint32, []byte, error) {
	var h [8]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return 0, nil, err
	}
	op, n := binary.LittleEndian.Uint32(h[0:4]), binary.LittleEndian.Uint32(h[4:8])
	if n > maxFrame {
		return 0, nil, errors.New("discord: frame too large")
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return 0, nil, err
	}
	return op, body, nil
}

// reply is the part of Discord's answers Nexo reads.
type reply struct {
	Cmd  string `json:"cmd"`
	Evt  string `json:"evt"`
	Data struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"data"`
}

func check(op uint32, body []byte) error {
	if op == opClose {
		var r struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(body, &r)
		return fmt.Errorf("discord closed the connection: %d %s", r.Code, r.Message)
	}
	var r reply
	if err := json.Unmarshal(body, &r); err != nil {
		return err
	}
	if r.Evt == "ERROR" {
		return fmt.Errorf("discord: %d %s", r.Data.Code, r.Data.Message)
	}
	return nil
}

// Conn is one open connection to the Discord app.
type Conn struct {
	rw io.ReadWriteCloser
}

// handshake sends the app ID and waits for READY.
func handshake(rw io.ReadWriteCloser, clientID string) (*Conn, error) {
	if err := writeFrame(rw, opHandshake, map[string]any{"v": 1, "client_id": clientID}); err != nil {
		return nil, err
	}
	op, body, err := readFrame(rw)
	if err != nil {
		return nil, err
	}
	if err := check(op, body); err != nil {
		return nil, err
	}
	return &Conn{rw: rw}, nil
}

// ErrNotRunning means the Discord app isn't open (or not reachable).
var ErrNotRunning = errors.New("discord is not running")

// Dial connects to the running Discord app with the app ID from the Discord
// Developer Portal.
func Dial(clientID string) (*Conn, error) {
	if clientID == "" {
		return nil, errors.New("discord: no app ID")
	}
	for i := 0; i < 10; i++ {
		f, err := os.OpenFile(fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i), os.O_RDWR, 0)
		if err != nil {
			continue
		}
		c, err := handshake(f, clientID)
		if err != nil {
			f.Close()
			return nil, err
		}
		return c, nil
	}
	return nil, ErrNotRunning
}

func nonce() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// payload builds the SET_ACTIVITY body. A nil activity clears it.
func payload(pid int, a *Activity) map[string]any {
	var act any
	if a != nil {
		m := map[string]any{}
		if a.Details != "" {
			m["details"] = a.Details
		}
		if a.State != "" {
			m["state"] = a.State
		}
		if a.Start > 0 {
			m["timestamps"] = map[string]any{"start": a.Start}
		}
		if a.LargeImage != "" {
			as := map[string]any{"large_image": a.LargeImage}
			if a.LargeText != "" {
				as["large_text"] = a.LargeText
			}
			m["assets"] = as
		}
		if a.ButtonText != "" && a.ButtonURL != "" {
			m["buttons"] = []map[string]string{{"label": a.ButtonText, "url": a.ButtonURL}}
		}
		act = m
	}
	return map[string]any{
		"cmd":   "SET_ACTIVITY",
		"args":  map[string]any{"pid": pid, "activity": act},
		"nonce": nonce(),
	}
}

// SetActivity shows a (nil clears it).
func (c *Conn) SetActivity(a *Activity) error {
	if err := writeFrame(c.rw, opFrame, payload(os.Getpid(), a)); err != nil {
		return err
	}
	op, body, err := readFrame(c.rw)
	if err != nil {
		return err
	}
	return check(op, body)
}

// Close ends the connection; Discord clears the activity by itself.
func (c *Conn) Close() error { return c.rw.Close() }

// Presence keeps one connection and reconnects when needed. Errors are kept
// quiet: Discord being closed is normal.
type Presence struct {
	mu   sync.Mutex
	conn *Conn
	dial func(string) (*Conn, error)
}

// NewPresence returns a Presence that connects only when there's something to show.
func NewPresence() *Presence { return &Presence{dial: Dial} }

// Set shows a, or clears it when a is nil or clientID is empty.
func (p *Presence) Set(clientID string, a *Activity) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if a == nil || clientID == "" {
		if p.conn != nil {
			_ = p.conn.SetActivity(nil)
			_ = p.conn.Close()
			p.conn = nil
		}
		return nil
	}
	for try := 0; try < 2; try++ {
		if p.conn == nil {
			c, err := p.dial(clientID)
			if err != nil {
				return err
			}
			p.conn = c
		}
		err := p.conn.SetActivity(a)
		if err == nil {
			return nil
		}
		_ = p.conn.Close() // Discord restarted: dial again once
		p.conn = nil
		if try == 1 {
			return err
		}
	}
	return nil
}
