package common

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
)

var versionRegexp = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)\.(\d+)$`)

// BinaryWriteTo writes v to w in little endian format.
func BinaryWriteTo(w io.Writer, v any) (int64, error) {
	if err := binary.Write(w, binary.LittleEndian, v); err != nil {
		return 0, err
	}
	return int64(binary.Size(v)), nil
}

var zeroPadding [64]byte

// WritePaddingTo writes n zero bytes to w.
func WritePaddingTo(w io.Writer, n int) (int64, error) {
	if n < 0 {
		return 0, errors.New("n cannot be negative number")
	} else if n == 0 {
		return 0, nil
	}
	var buf []byte
	if n <= len(zeroPadding) {
		buf = zeroPadding[:n]
	} else {
		buf = make([]byte, n)
	}
	written, err := w.Write(buf)
	if err != nil {
		return 0, err
	}
	return int64(written), nil
}

// FormatVersionString formats version number in form of "Major.Minor.Patch.Build".
func FormatVersionString(v uint64) string {
	return fmt.Sprintf("%d.%d.%d.%d", (v>>48)&0xffff, (v>>32)&0xffff, (v>>16)&0xffff, v&0xffff)
}

// ParseVersionString parses version string in form of "Major.Minor.Patch.Build" to number.
func ParseVersionString(s string) (uint64, error) {
	r := versionRegexp.FindStringSubmatch(s)
	if len(r) == 0 {
		return 0, fmt.Errorf("invalid version string format; %q", s)
	}
	var v uint64
	for _, c := range r[1:] {
		n, err := strconv.ParseUint(c, 10, 16)
		if err != nil {
			return 0, fmt.Errorf("failed to parse version component; %q: %w", c, err)
		}
		v = (v << 16) | n
	}
	return v, nil
}
