package quality

import (
	"bufio"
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
}

func NewReader(input io.Reader) *Reader {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 256*1024)
	return &Reader{scanner: scanner}
}

// NextRaw returns the next analyzer record as an independently allocated byte
// slice. The returned slice must not be reused across calls: each record gets
// its own buffer so that earlier samples keep their original content even after
// later records are read. Previously the reader returned a shared scratch buffer
// that was overwritten on every call, which made early samples reflect the
// content of later uploads.
func (r *Reader) NextRaw() ([]byte, bool) {
	if !r.scanner.Scan() {
		return nil, false
	}
	return append([]byte(nil), r.scanner.Bytes()...), true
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
