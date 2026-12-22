package pdf

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"testing"
)

func TestAnImageTooLargeToDrawIsRefused(t *testing.T) {
	// The start of a PNG that says it is 10,000 pixels square.
	header := append([]byte("IHDR"), 0, 0, 0x27, 0x10, 0, 0, 0x27, 0x10, 8, 2, 0, 0, 0)
	var data bytes.Buffer
	data.WriteString("\x89PNG\r\n\x1a\n")
	binary.Write(&data, binary.BigEndian, uint32(13))
	data.Write(header)
	binary.Write(&data, binary.BigEndian, crc32.ChecksumIEEE(header))
	if _, _, _, err := picture(data.Bytes()); err == nil || err.Error() != "the image is too large" {
		t.Errorf("a huge image: %v", err)
	}
}
