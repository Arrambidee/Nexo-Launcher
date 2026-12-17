package worlds

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
)

// A tiny NBT reader: enough for level.dat and servers.dat.
// Compounds become map[string]any, lists []any, strings string, numbers int64/float64.

const maxNBT = 64 << 20 // never read more than this from one file

var errNBT = errors.New("bad NBT data")

type nbtReader struct {
	r     *bufio.Reader
	read  int64
	depth int
}

func (n *nbtReader) full(b []byte) error {
	n.read += int64(len(b))
	if n.read > maxNBT {
		return errNBT
	}
	_, err := io.ReadFull(n.r, b)
	return err
}

func (n *nbtReader) u8() (byte, error) {
	var b [1]byte
	err := n.full(b[:])
	return b[0], err
}

func (n *nbtReader) uint(size int) (uint64, error) {
	var b [8]byte
	if err := n.full(b[:size]); err != nil {
		return 0, err
	}
	switch size {
	case 2:
		return uint64(binary.BigEndian.Uint16(b[:2])), nil
	case 4:
		return uint64(binary.BigEndian.Uint32(b[:4])), nil
	default:
		return binary.BigEndian.Uint64(b[:8]), nil
	}
}

func (n *nbtReader) str() (string, error) {
	l, err := n.uint(2)
	if err != nil {
		return "", err
	}
	b := make([]byte, l)
	err = n.full(b)
	return string(b), err
}

func (n *nbtReader) length() (int, error) {
	l, err := n.uint(4)
	if err != nil {
		return 0, err
	}
	if int32(l) < 0 || l > maxNBT {
		return 0, errNBT
	}
	return int(l), nil
}

func (n *nbtReader) value(tag byte) (any, error) {
	switch tag {
	case 1:
		b, err := n.u8()
		return int64(int8(b)), err
	case 2:
		v, err := n.uint(2)
		return int64(int16(v)), err
	case 3:
		v, err := n.uint(4)
		return int64(int32(v)), err
	case 4:
		v, err := n.uint(8)
		return int64(v), err
	case 5:
		v, err := n.uint(4)
		return float64(math.Float32frombits(uint32(v))), err
	case 6:
		v, err := n.uint(8)
		return math.Float64frombits(v), err
	case 7, 11, 12:
		l, err := n.length()
		if err != nil {
			return nil, err
		}
		size := map[byte]int64{7: 1, 11: 4, 12: 8}[tag]
		if int64(l)*size > maxNBT {
			return nil, errNBT
		}
		_, err = io.CopyN(io.Discard, n.r, int64(l)*size) // arrays aren't needed
		n.read += int64(l) * size
		return nil, err
	case 8:
		return n.str()
	case 9:
		et, err := n.u8()
		if err != nil {
			return nil, err
		}
		l, err := n.length()
		if err != nil {
			return nil, err
		}
		if err := n.enter(); err != nil {
			return nil, err
		}
		defer n.leave()
		out := make([]any, 0, min(l, 1024))
		for i := 0; i < l; i++ {
			v, err := n.value(et)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case 10:
		if err := n.enter(); err != nil {
			return nil, err
		}
		defer n.leave()
		out := map[string]any{}
		for {
			t, err := n.u8()
			if err != nil {
				return nil, err
			}
			if t == 0 {
				return out, nil
			}
			name, err := n.str()
			if err != nil {
				return nil, err
			}
			v, err := n.value(t)
			if err != nil {
				return nil, err
			}
			out[name] = v
		}
	}
	return nil, errNBT
}

func (n *nbtReader) enter() error {
	n.depth++
	if n.depth > 64 {
		return errNBT
	}
	return nil
}

func (n *nbtReader) leave() { n.depth-- }

// ReadNBT reads a root compound, gzip or plain.
func ReadNBT(r io.Reader) (map[string]any, error) {
	br := bufio.NewReader(r)
	if head, err := br.Peek(2); err == nil && head[0] == 0x1f && head[1] == 0x8b {
		gz, err := gzip.NewReader(br)
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		br = bufio.NewReader(gz)
	}
	n := &nbtReader{r: br}
	tag, err := n.u8()
	if err != nil {
		return nil, err
	}
	if tag != 10 {
		return nil, errNBT
	}
	if _, err := n.str(); err != nil {
		return nil, err
	}
	v, err := n.value(10)
	if err != nil {
		return nil, err
	}
	return v.(map[string]any), nil
}

// ReadNBTFile opens and reads one NBT file.
func ReadNBTFile(path string) (map[string]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ReadNBT(f)
}
