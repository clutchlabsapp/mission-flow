package jsvm

import (
	"errors"
	"fmt"
)

// capMemory rewrites a WebAssembly module so its one memory can grow to at
// most pages (64 KB each). QuickJS's own memory limit misses some ways a
// script can allocate, so this is the limit that holds: past it, the script
// gets an out-of-memory error rather than the server running short.
func capMemory(wasm []byte, pages uint64) ([]byte, error) {
	if len(wasm) < 8 || string(wasm[:4]) != "\x00asm" {
		return nil, errors.New("not a WebAssembly module")
	}
	for i := 8; i < len(wasm); {
		id := wasm[i]
		size, body, err := readLEB(wasm, i+1)
		if err != nil {
			return nil, err
		}
		end := body + int(size)
		if end > len(wasm) {
			return nil, errors.New("truncated section")
		}
		if id != 5 { // the memory section
			i = end
			continue
		}
		count, j, err := readLEB(wasm, body)
		if err != nil || count != 1 || j >= end {
			return nil, fmt.Errorf("expected one memory, found %d", count)
		}
		flags := wasm[j]
		initial, _, err := readLEB(wasm, j+1)
		if err != nil {
			return nil, err
		}
		if initial > pages {
			return nil, fmt.Errorf("the module needs %d pages to start", initial)
		}
		section := append(leb(1), flags|1) // bit 1: a maximum follows
		section = append(section, leb(initial)...)
		section = append(section, leb(pages)...)
		out := append([]byte{}, wasm[:i]...)
		out = append(out, 5)
		out = append(out, leb(uint64(len(section)))...)
		out = append(out, section...)
		return append(out, wasm[end:]...), nil
	}
	return nil, errors.New("the module has no memory section")
}

func readLEB(b []byte, i int) (uint64, int, error) {
	var value uint64
	for shift := uint(0); shift < 64; shift += 7 {
		if i >= len(b) {
			return 0, 0, errors.New("truncated number")
		}
		c := b[i]
		i++
		value |= uint64(c&0x7f) << shift
		if c&0x80 == 0 {
			return value, i, nil
		}
	}
	return 0, 0, errors.New("number too long")
}

func leb(value uint64) []byte {
	var out []byte
	for {
		c := byte(value & 0x7f)
		value >>= 7
		if value == 0 {
			return append(out, c)
		}
		out = append(out, c|0x80)
	}
}
