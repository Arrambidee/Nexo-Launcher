package gamelogs

import (
	"io"
	"os"
	"path/filepath"
)

// ConsoleFile is the game's console output for the last start (written by launch.Start).
const ConsoleFile = "logs/nexo-launch.log"

// maxChunk is the most one console read returns.
const maxChunk = 256 * 1024

// Chunk is new console text since a byte offset.
type Chunk struct {
	Text   string `json:"text"`
	Offset int64  `json:"offset"` // pass it back to get only what came after
	Reset  bool   `json:"reset"`  // the file was rewritten (a new start): drop what you showed
}

// ConsoleSince returns the console output written after offset. Offset 0 on a long file
// starts near its end. A file shorter than offset means the game started again.
func ConsoleSince(gameDir string, offset int64) (Chunk, error) {
	f, err := os.Open(filepath.Join(gameDir, filepath.FromSlash(ConsoleFile)))
	if os.IsNotExist(err) {
		return Chunk{Offset: 0, Reset: offset > 0}, nil
	}
	if err != nil {
		return Chunk{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return Chunk{}, err
	}
	size := st.Size()
	reset := false
	if offset > size || offset < 0 {
		offset, reset = 0, true
	}
	if offset == 0 && size > maxChunk {
		offset = size - maxChunk
	}
	n := size - offset
	if n > maxChunk {
		n = maxChunk
	}
	buf := make([]byte, n)
	if _, err := f.ReadAt(buf, offset); err != nil && err != io.EOF {
		return Chunk{}, err
	}
	return Chunk{Text: string(buf), Offset: offset + n, Reset: reset}, nil
}
