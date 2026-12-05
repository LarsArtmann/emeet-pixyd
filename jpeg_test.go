//go:build linux

package main

import (
	"bufio"
	"bytes"
	"testing"
)

func assertJPEGBytes(t *testing.T, frame, expected []byte) {
	t.Helper()

	if string(frame) != string(expected) {
		t.Errorf("expected %x, got %x", expected, frame)
	}
}

func TestExtractJPEGFrame(t *testing.T) {
	t.Parallel()

	minimal := []byte{0xFF, 0xD8, 0xFF, 0xD9}

	tests := []struct {
		name  string
		input []byte
		want  []byte
		stale bool
	}{
		{name: "minimal frame", input: minimal, want: minimal},
		{
			name:  "payload",
			input: []byte{0xFF, 0xD8, 0x42, 0x43, 0x44, 0xFF, 0xD9},
			want:  []byte{0xFF, 0xD8, 0x42, 0x43, 0x44, 0xFF, 0xD9},
		},
		{
			name:  "garbage before SOI",
			input: []byte{0x00, 0x01, 0x02, 0xFF, 0xD8, 0xAA, 0xFF, 0xD9},
			want:  []byte{0xFF, 0xD8, 0xAA, 0xFF, 0xD9},
		},
		{
			name:  "double FF before SOI",
			input: []byte{0xFF, 0xFF, 0xD8, 0x42, 0xFF, 0xD9},
			want:  []byte{0xFF, 0xD8, 0x42, 0xFF, 0xD9},
		},
		{
			name:  "FF inside payload",
			input: []byte{0xFF, 0xD8, 0xFF, 0x00, 0xFF, 0xD9},
			want:  []byte{0xFF, 0xD8, 0xFF, 0x00, 0xFF, 0xD9},
		},
		{name: "buffer reset discards stale bytes", input: minimal, want: minimal, stale: true},
		{name: "empty input", input: nil, want: nil},
		{name: "no EOI", input: []byte{0xFF, 0xD8, 0x42, 0x43}, want: nil},
		{name: "no SOI", input: []byte{0x42, 0x43, 0x44}, want: nil},
		{name: "FF then EOF", input: []byte{0xFF}, want: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			buf := &bytes.Buffer{}
			if tc.stale {
				buf = bytes.NewBuffer(make([]byte, maxStreamBufferSize+100))
			}

			frame, err := extractJPEGFrame(bufio.NewReader(bytes.NewReader(tc.input)), buf)

			if tc.want == nil {
				if err == nil {
					t.Fatal("expected an error, got a frame")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			assertJPEGBytes(t, frame, tc.want)
			assertJPEGMarkers(t, frame)
		})
	}
}

func assertJPEGMarkers(t *testing.T, frame []byte) {
	t.Helper()

	if frame[0] != 0xFF || frame[1] != 0xD8 {
		t.Errorf("missing SOI")
	}

	if frame[len(frame)-2] != 0xFF || frame[len(frame)-1] != 0xD9 {
		t.Errorf("missing EOI")
	}
}

func BenchmarkExtractJPEGFrame(b *testing.B) {
	data := make([]byte, 0, 104)

	data = append(data, 0xFF, 0xD8)
	for range 100 {
		data = append(data, 0x42)
	}

	data = append(data, 0xFF, 0xD9)

	b.ResetTimer()

	for b.Loop() {
		br := bufio.NewReader(bytes.NewReader(data))
		buf := &bytes.Buffer{}
		_, _ = extractJPEGFrame(br, buf)
	}
}
