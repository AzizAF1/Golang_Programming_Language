//go:build !solution

package otp

import (
	"io"
)

type reader struct {
	r    io.Reader
	prng io.Reader
}

func NewReader(r io.Reader, prng io.Reader) io.Reader {
	return &reader{r: r, prng: prng}
}
func (x *reader) Read(p []byte) (int, error) {
	n, err := x.r.Read(p)
	buff := make([]byte, n)
	_, _ = x.prng.Read(buff)
	for i := 0; i < n; i++ {
		p[i] ^= buff[i]
	}

	return n, err
}

type writer struct {
	w    io.Writer
	prng io.Reader
}

func NewWriter(w io.Writer, prng io.Reader) io.Writer {
	return &writer{w: w, prng: prng}
}

func (x *writer) Write(p []byte) (n int, err error) {
	//create key buffer
	buff := make([]byte, len(p)) // initialzing a slice of bytes length p with read bytes
	_, _ = x.prng.Read(buff)     // read the bytes in buff generated randomly

	resultBuf := make([]byte, len(p)) // the slice for the encryption process
	// encryption
	for i := range p {
		resultBuf[i] = p[i] ^ buff[i]
	}
	// finishing encryption

	return x.w.Write(resultBuf)
}
