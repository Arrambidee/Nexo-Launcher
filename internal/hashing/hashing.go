// Package hashing computes the file fingerprints Modrinth and CurseForge use
// to identify a mod file.
package hashing

import (
	"crypto/sha1"
	"crypto/sha512"
	"encoding/hex"
	"io"
	"os"
)

// Hashes of one file.
type Hashes struct {
	SHA1        string `json:"sha1"`
	SHA512      string `json:"sha512"`
	Fingerprint uint32 `json:"fingerprint"` // CurseForge murmur2
}

// File computes all hashes of a file in one read.
func File(path string) (Hashes, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Hashes{}, err
	}
	return Bytes(b), nil
}

// Bytes computes all hashes of data.
func Bytes(b []byte) Hashes {
	s1 := sha1.Sum(b)
	s5 := sha512.Sum512(b)
	return Hashes{SHA1: hex.EncodeToString(s1[:]), SHA512: hex.EncodeToString(s5[:]), Fingerprint: Fingerprint(b)}
}

// SHA1Reader hashes a stream.
func SHA1Reader(r io.Reader) (string, error) {
	h := sha1.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// isWhitespace are the bytes CurseForge drops before hashing (tab, LF, CR, space).
func isWhitespace(b byte) bool { return b == 9 || b == 10 || b == 13 || b == 32 }

// Normalize removes the bytes CurseForge ignores.
func Normalize(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if !isWhitespace(c) {
			out = append(out, c)
		}
	}
	return out
}

// Fingerprint is CurseForge's file fingerprint: MurmurHash2 (32-bit, seed 1)
// of the file with whitespace bytes removed.
func Fingerprint(b []byte) uint32 {
	return Murmur2(Normalize(b), 1)
}

// Murmur2 is Austin Appleby's 32-bit MurmurHash2.
func Murmur2(data []byte, seed uint32) uint32 {
	const m uint32 = 0x5bd1e995
	const r = 24
	n := len(data)
	h := seed ^ uint32(n)
	i := 0
	for ; n-i >= 4; i += 4 {
		k := uint32(data[i]) | uint32(data[i+1])<<8 | uint32(data[i+2])<<16 | uint32(data[i+3])<<24
		k *= m
		k ^= k >> r
		k *= m
		h *= m
		h ^= k
	}
	switch n - i {
	case 3:
		h ^= uint32(data[i+2]) << 16
		fallthrough
	case 2:
		h ^= uint32(data[i+1]) << 8
		fallthrough
	case 1:
		h ^= uint32(data[i])
		h *= m
	}
	h ^= h >> 13
	h *= m
	h ^= h >> 15
	return h
}
