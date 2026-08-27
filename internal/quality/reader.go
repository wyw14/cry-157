package quality

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-157/internal/model"
)

type Reader struct {
	scanner *bufio.Scanner
	scratch []byte
}

func NewReader(input io.Reader) *Reader {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 256*1024)
	return &Reader{scanner: scanner, scratch: make([]byte, 0, 256*1024)}
}

func (r *Reader) NextRaw() ([]byte, bool) {
	if !r.scanner.Scan() {
		return nil, false
	}
	raw := r.scanner.Bytes()
	if cap(r.scratch) < len(raw) {
		r.scratch = make([]byte, len(raw))
	} else {
		r.scratch = r.scratch[:len(raw)]
	}
	copy(r.scratch, raw)
	return bytes.Clone(r.scratch), true
}

func (r *Reader) Err() error {
	return r.scanner.Err()
}

func ParseSample(runID uuid.UUID, raw []byte, at time.Time) (model.QualitySample, error) {
	values := make(map[string]float64)
	for _, item := range strings.Split(string(raw), ",") {
		parts := strings.SplitN(strings.TrimSpace(item), "=", 2)
		if len(parts) != 2 {
			return model.QualitySample{}, errors.New("quality record field is invalid")
		}
		value, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return model.QualitySample{}, err
		}
		values[parts[0]] = value
	}
	if len(values) == 0 {
		return model.QualitySample{}, errors.New("quality record is empty")
	}
	return model.QualitySample{ID: uuid.New(), RunID: runID, Observed: at, Values: values, Raw: append([]byte(nil), raw...)}, nil
}
