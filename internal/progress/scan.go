package progress

import "bytes"

// ScanCRorLF splits progress output on either carriage return or line feed.
// A CRLF pair is consumed as one delimiter so it does not produce an empty
// token between the two bytes. If CR is the last byte in a non-final buffer,
// wait for the next read so a CRLF pair split across reads is handled cleanly.
func ScanCRorLF(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if len(data) == 0 {
		return 0, nil, nil
	}

	cr := bytes.IndexByte(data, '\r')
	lf := bytes.IndexByte(data, '\n')
	idx := -1
	switch {
	case cr >= 0 && lf >= 0:
		if cr < lf {
			idx = cr
		} else {
			idx = lf
		}
	case cr >= 0:
		idx = cr
	case lf >= 0:
		idx = lf
	}

	if idx >= 0 {
		if data[idx] == '\r' {
			if idx+1 == len(data) && !atEOF {
				return 0, nil, nil
			}
			advance = idx + 1
			if advance < len(data) && data[advance] == '\n' {
				advance++
			}
			return advance, data[:idx], nil
		}
		return idx + 1, data[:idx], nil
	}

	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}
