//go:build !windows

package auth

// Nexo targets Windows; elsewhere (tests on other systems) the file is plain, 0600.
func protect(plain []byte) ([]byte, error) { return plain, nil }
func unprotect(enc []byte) ([]byte, error) { return enc, nil }
