package journal

import (
	"errors"
	"io"
)

var ErrIncompleteProof = errors.New("run proof truncated")

func WriteProof(writer io.Writer, data []byte) error {
	written := 0
	for written < len(data) {
		n, err := writer.Write(data[written:])
		if n < 0 || n > len(data)-written {
			return ErrIncompleteProof
		}
		written += n
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	if written != len(data) {
		return ErrIncompleteProof
	}
	return nil
}

type ProofBuffer struct {
	Data []byte
}

func (b *ProofBuffer) Write(data []byte) (int, error) {
	b.Data = append(b.Data, data...)
	return len(data), nil
}

func (b *ProofBuffer) Bytes() []byte {
	return append([]byte(nil), b.Data...)
}
