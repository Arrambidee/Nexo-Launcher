package discord

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"testing"
)

func TestFrameRoundTrip(t *testing.T) {
	var b bytes.Buffer
	if err := writeFrame(&b, opFrame, map[string]string{"a": "b"}); err != nil {
		t.Fatal(err)
	}
	if got := b.Bytes()[:4]; !bytes.Equal(got, []byte{1, 0, 0, 0}) {
		t.Fatalf("opcode bytes %v", got)
	}
	op, body, err := readFrame(&b)
	if err != nil || op != opFrame || string(body) != `{"a":"b"}` {
		t.Fatalf("op %d body %s err %v", op, body, err)
	}
}

func TestReadFrameTooLarge(t *testing.T) {
	h := []byte{1, 0, 0, 0, 0xff, 0xff, 0xff, 0x7f}
	if _, _, err := readFrame(bytes.NewReader(h)); err == nil {
		t.Fatal("want error")
	}
}

func TestPayload(t *testing.T) {
	p := payload(42, &Activity{Details: "Minecraft 1.21.1", State: "Survival", Start: 100, LargeImage: "logo", LargeText: "Nexo", ButtonText: "Get Nexo", ButtonURL: "https://x"})
	raw, _ := json.Marshal(p)
	var got struct {
		Cmd  string
		Args struct {
			Pid      int
			Activity map[string]any
		}
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Cmd != "SET_ACTIVITY" || got.Args.Pid != 42 || got.Args.Activity["details"] != "Minecraft 1.21.1" {
		t.Fatalf("%s", raw)
	}
	if _, ok := got.Args.Activity["buttons"]; !ok {
		t.Fatalf("no buttons: %s", raw)
	}
	clear, _ := json.Marshal(payload(1, nil))
	if !bytes.Contains(clear, []byte(`"activity":null`)) {
		t.Fatalf("clear: %s", clear)
	}
}

// fakeDiscord answers like the Discord app: READY to the handshake, then echoes each command.
func fakeDiscord(t *testing.T, srv net.Conn, fail bool) {
	t.Helper()
	go func() {
		defer srv.Close()
		op, _, err := readFrame(srv)
		if err != nil || op != opHandshake {
			return
		}
		_ = writeFrame(srv, opFrame, map[string]any{"cmd": "DISPATCH", "evt": "READY"})
		for {
			_, body, err := readFrame(srv)
			if err != nil {
				return
			}
			if fail {
				_ = writeFrame(srv, opFrame, map[string]any{"evt": "ERROR", "data": map[string]any{"code": 4000, "message": "bad"}})
				continue
			}
			var in map[string]any
			_ = json.Unmarshal(body, &in)
			_ = writeFrame(srv, opFrame, map[string]any{"cmd": in["cmd"], "nonce": in["nonce"]})
		}
	}()
}

func TestHandshakeAndSet(t *testing.T) {
	cli, srv := net.Pipe()
	fakeDiscord(t, srv, false)
	c, err := handshake(cli, "123")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.SetActivity(&Activity{Details: "x"}); err != nil {
		t.Fatal(err)
	}
}

func TestSetActivityError(t *testing.T) {
	cli, srv := net.Pipe()
	fakeDiscord(t, srv, true)
	c, err := handshake(cli, "123")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.SetActivity(&Activity{Details: "x"}); err == nil {
		t.Fatal("want error")
	}
}

func TestPresenceReconnects(t *testing.T) {
	dials := 0
	p := &Presence{dial: func(id string) (*Conn, error) {
		dials++
		cli, srv := net.Pipe()
		if dials == 1 {
			srv.Close() // first connection is dead: Set must dial again
			return &Conn{rw: cli}, nil
		}
		fakeDiscord(t, srv, false)
		return handshake(cli, id)
	}}
	if err := p.Set("123", &Activity{Details: "x"}); err != nil {
		t.Fatal(err)
	}
	if dials != 2 {
		t.Fatalf("dials = %d", dials)
	}
	if err := p.Set("123", nil); err != nil {
		t.Fatal(err)
	}
	if p.conn != nil {
		t.Fatal("conn kept after clear")
	}
}

var _ io.ReadWriteCloser = (net.Conn)(nil)
