package bus

import (
	"bufio"
	"io"
)

// cacheCursor is the byte source a cache decode reads through: the
// mmap fast path uses bytesCursor, the streaming fallback readCounter.
type cacheCursor interface {
	next(n int) ([]byte, error)
	pos() int64
}

// bytesCursor reads a cache from an in-memory byte slice, the mmap
// fast path.
type bytesCursor struct {
	data []byte
	off  int
}

func (c *bytesCursor) next(n int) ([]byte, error) {
	if n < 0 || c.off+n > len(c.data) {
		return nil, ErrCacheInvalid
	}

	b := c.data[c.off : c.off+n]
	c.off += n

	return b, nil
}

func (c *bytesCursor) pos() int64 {
	return int64(c.off)
}

// readCounter reads a cache through a buffered reader, tracking the
// byte position so alignment padding can be computed.
type readCounter struct {
	r *bufio.Reader
	n int64
}

func (c *readCounter) next(n int) ([]byte, error) {
	b := make([]byte, n)

	if _, err := io.ReadFull(c.r, b); err != nil {
		return nil, ErrCacheInvalid
	}

	c.n += int64(n)

	return b, nil
}

func (c *readCounter) pos() int64 {
	return c.n
}

// ensureDrained rejects a cache with trailing bytes after the last
// section.
func (c *readCounter) ensureDrained() error {
	if _, err := c.r.ReadByte(); err == nil {
		return ErrCacheInvalid
	}

	return nil
}
