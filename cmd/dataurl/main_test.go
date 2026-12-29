package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/vincent-petithory/dataurl"
)

func TestEncodeMediaTypeParameters(t *testing.T) {
	for _, tt := range []struct{ mediaType, want string }{
		{"text/html; charset=utf-8", "data:text/html;charset=utf-8;base64,SGk="},
		{"text/plain; name=\"a b.txt\"", "data:text/plain;name=a%20b.txt;base64,SGk="},
		{"application/octet-stream", "data:application/octet-stream;base64,SGk="},
	} {
		var out bytes.Buffer
		if err := encode(strings.NewReader("Hi"), &out, dataurl.EncodingBase64, tt.mediaType); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != tt.want {
			t.Errorf("encoding %q: got %q, want %q", tt.mediaType, got, tt.want)
		}
	}
}
