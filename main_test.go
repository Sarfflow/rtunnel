package main

import (
	"os"
	"strings"
	"testing"
)

func TestReadRemoteURLFD(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	const remoteURL = "wss://example.test/proxy/?token=synthetic-secret"
	if _, err := writer.WriteString(remoteURL); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := readRemoteURLFD(int(reader.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	if got != remoteURL {
		t.Fatalf("got %q, want %q", got, remoteURL)
	}
}

func TestReadRemoteURLFDRejectsOversizedInput(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		_, _ = writer.WriteString(strings.Repeat("x", 65536))
		_ = writer.Close()
	}()

	if _, err := readRemoteURLFD(int(reader.Fd())); err == nil {
		t.Fatal("expected oversized remote URL to fail")
	}
}

func TestRemoteURLFDFlagConsumesItsValue(t *testing.T) {
	got := reorderArgs([]string{"--remote-url-fd", "7", "127.0.0.1:18109", "--secure"})
	want := []string{"--remote-url-fd", "7", "--secure", "127.0.0.1:18109"}
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNormalizeRemoteURLDoesNotEchoInvalidInput(t *testing.T) {
	const credential = "synthetic-credential"
	_, err := normalizeRemoteURL("https://example.test/%zz?token=" + credential)
	if err == nil {
		t.Fatal("expected invalid remote URL to fail")
	}
	if strings.Contains(err.Error(), credential) {
		t.Fatal("error exposed the invalid remote URL")
	}
}
