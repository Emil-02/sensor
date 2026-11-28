package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCSVHeaders(t *testing.T) {
	var out, stderr bytes.Buffer
	in := "\uFEFF\"Nama\",kelas,catatan\r\n\"Sari, S.\",A,\"baris 1\nbaris 2\"\r\n,B,kosong\r\n"
	if code := run([]string{"redact", "--csv", "--mode", "label"}, strings.NewReader(in), &out, &stderr); code != 0 {
		t.Fatal(stderr.String())
	}
	if strings.Contains(out.String(), "Sari") || !strings.HasPrefix(out.String(), "\uFEFFNama,kelas,catatan\n") || !strings.HasSuffix(out.String(), ",A,\"baris 1\nbaris 2\"\n,B,kosong\n") {
		t.Fatalf("hasil %q", out.String())
	}
}
