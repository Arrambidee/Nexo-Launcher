package hashing

import (
	"os"
	"path/filepath"
	"testing"
)

// Reference values from the independent "murmurhash" npm package (v2).
func TestMurmur2Vectors(t *testing.T) {
	cases := []struct {
		in           string
		seed1, seed0 uint32
	}{
		{"", 1540447798, 0},
		{"a", 626045324, 2456313694},
		{"ab", 1692487918, 446775395},
		{"abc", 1621425345, 324500635},
		{"abcd", 3376380438, 646393889},
		{"Hello, world!", 1671593801, 1077681669},
		{"The quick brown fox jumps over the lazy dog", 504383975, 556214736},
	}
	for _, c := range cases {
		if got := Murmur2([]byte(c.in), 1); got != c.seed1 {
			t.Errorf("Murmur2(%q,1)=%d want %d", c.in, got, c.seed1)
		}
		if got := Murmur2([]byte(c.in), 0); got != c.seed0 {
			t.Errorf("Murmur2(%q,0)=%d want %d", c.in, got, c.seed0)
		}
	}
}

func TestFingerprintIgnoresWhitespace(t *testing.T) {
	if Fingerprint([]byte("a b\tc\r\n")) != Murmur2([]byte("abc"), 1) {
		t.Error("whitespace must be removed before hashing")
	}
	if Fingerprint([]byte("abc")) != 1621425345 {
		t.Error("fingerprint of abc")
	}
}

func TestFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.jar")
	os.WriteFile(p, []byte("abc"), 0o644)
	h, err := File(p)
	if err != nil {
		t.Fatal(err)
	}
	if h.SHA1 != "a9993e364706816aba3e25717850c26c9cd0d89d" {
		t.Errorf("sha1 %s", h.SHA1)
	}
	if h.SHA512[:16] != "ddaf35a193617aba" {
		t.Errorf("sha512 %s", h.SHA512)
	}
	if h.Fingerprint != 1621425345 {
		t.Errorf("fingerprint %d", h.Fingerprint)
	}
}
