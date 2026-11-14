package tally

import (
	"bufio"
	"io"
)

// Sanitizer is a streaming reader that removes characters Tally sometimes emits but
// XML 1.0 forbids: raw control bytes and numeric references like "&#4;".
type Sanitizer struct {
	r   *bufio.Reader
	out []byte
}

// NewSanitizer wraps r.
func NewSanitizer(r io.Reader) *Sanitizer { return &Sanitizer{r: bufio.NewReaderSize(r, 32*1024)} }

func badCtl(n int) bool { return n < 0x20 && n != 0x09 && n != 0x0A && n != 0x0D }

func (s *Sanitizer) Read(p []byte) (int, error) {
	for len(s.out) < len(p) {
		b, err := s.r.ReadByte()
		if err != nil {
			if len(s.out) > 0 {
				break
			}
			return 0, err
		}
		if b < 0x20 && badCtl(int(b)) {
			continue
		}
		if b != '&' {
			s.out = append(s.out, b)
			continue
		}
		// Possible numeric reference: look ahead without consuming beyond it.
		peek, _ := s.r.Peek(8)
		if len(peek) >= 2 && peek[0] == '#' {
			n, i, ok := 0, 1, false
			for ; i < len(peek); i++ {
				c := peek[i]
				if c >= '0' && c <= '9' {
					n = n*10 + int(c-'0')
					continue
				}
				ok = c == ';' && i > 1
				break
			}
			if ok && badCtl(n) {
				s.r.Discard(i + 1)
				continue
			}
		}
		s.out = append(s.out, b)
	}
	n := copy(p, s.out)
	s.out = s.out[n:]
	return n, nil
}
