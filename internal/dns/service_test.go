package dns

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestServiceAdd(t *testing.T) {
	t.Parallel()

	t.Run("success with trailing newline", func(t *testing.T) {
		t.Parallel()

		original := "nameserver 1.1.1.1\n"
		svc, resolvPath := newTestService(t, original)

		err := svc.Add("8.8.8.8")
		if err != nil {
			t.Fatalf("Add returned error: %v", err)
		}

		got := readFile(t, resolvPath)
		want := "nameserver 1.1.1.1\nnameserver 8.8.8.8\n"
		if got != want {
			t.Fatalf("unexpected resolv.conf content\nwant: %q\ngot:  %q", want, got)
		}

		backup := readFile(t, resolvPath+".backup")
		if backup != original {
			t.Fatalf("unexpected backup content\nwant: %q\ngot:  %q", original, backup)
		}
	})

	t.Run("success without trailing newline", func(t *testing.T) {
		t.Parallel()

		original := "nameserver 1.1.1.1"
		svc, resolvPath := newTestService(t, original)

		err := svc.Add("9.9.9.9")
		if err != nil {
			t.Fatalf("Add returned error: %v", err)
		}

		got := readFile(t, resolvPath)
		want := "nameserver 1.1.1.1\nnameserver 9.9.9.9\n"
		if got != want {
			t.Fatalf("unexpected resolv.conf content\nwant: %q\ngot:  %q", want, got)
		}
	})

	t.Run("invalid ip", func(t *testing.T) {
		t.Parallel()

		svc, _ := newTestService(t, "nameserver 1.1.1.1\n")

		err := svc.Add("bad-ip")
		if !errors.Is(err, ErrInvalidIp) {
			t.Fatalf("expected ErrInvalidIp, got: %v", err)
		}
	})

	t.Run("already exists", func(t *testing.T) {
		t.Parallel()

		original := "nameserver 1.1.1.1\n"
		svc, resolvPath := newTestService(t, original)

		err := svc.Add("1.1.1.1")
		if !errors.Is(err, ErrAlreadyExists) {
			t.Fatalf("expected ErrAlreadyExists, got: %v", err)
		}

		got := readFile(t, resolvPath)
		if got != original {
			t.Fatalf("file must stay unchanged\nwant: %q\ngot:  %q", original, got)
		}
	})

	t.Run("read resolv conf error", func(t *testing.T) {
		t.Parallel()

		svc := NewService(filepath.Join(t.TempDir(), "missing", "resolv.conf"))

		err := svc.Add("8.8.8.8")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestServiceList(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		content := "search local\nnameserver 1.1.1.1\n\nnameserver 8.8.8.8 # google\noptions ndots:5\n"
		svc, _ := newTestService(t, content)

		got, err := svc.List()
		if err != nil {
			t.Fatalf("List returned error: %v", err)
		}

		if len(got) != 2 || got[0] != "1.1.1.1" || got[1] != "8.8.8.8" {
			t.Fatalf("unexpected servers: %#v", got)
		}
	})

	t.Run("read resolv conf error", func(t *testing.T) {
		t.Parallel()

		svc := NewService(filepath.Join(t.TempDir(), "missing", "resolv.conf"))

		_, err := svc.List()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestServiceRemove(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		original := "nameserver 1.1.1.1\nnameserver 8.8.8.8\n"
		svc, resolvPath := newTestService(t, original)

		err := svc.Remove("1.1.1.1")
		if err != nil {
			t.Fatalf("Remove returned error: %v", err)
		}

		got := readFile(t, resolvPath)
		want := "nameserver 8.8.8.8\n"
		if got != want {
			t.Fatalf("unexpected resolv.conf content\nwant: %q\ngot:  %q", want, got)
		}

		backup := readFile(t, resolvPath+".backup")
		if backup != original {
			t.Fatalf("unexpected backup content\nwant: %q\ngot:  %q", original, backup)
		}
	})

	t.Run("invalid ip", func(t *testing.T) {
		t.Parallel()

		svc, _ := newTestService(t, "nameserver 1.1.1.1\n")

		err := svc.Remove("bad-ip")
		if !errors.Is(err, ErrInvalidIp) {
			t.Fatalf("expected ErrInvalidIp, got: %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		original := "nameserver 1.1.1.1\n"
		svc, resolvPath := newTestService(t, original)

		err := svc.Remove("8.8.8.8")
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got: %v", err)
		}

		got := readFile(t, resolvPath)
		if got != original {
			t.Fatalf("file must stay unchanged\nwant: %q\ngot:  %q", original, got)
		}
	})

	t.Run("read resolv conf error", func(t *testing.T) {
		t.Parallel()

		svc := NewService(filepath.Join(t.TempDir(), "missing", "resolv.conf"))

		err := svc.Remove("8.8.8.8")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func newTestService(t *testing.T, content string) (*Service, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "resolv.conf")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write test resolv.conf: %v", err)
	}

	return NewService(path), path
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file %s: %v", path, err)
	}

	return string(b)
}
