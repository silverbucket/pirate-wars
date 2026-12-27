package storage

import (
	"bytes"
	"errors"
	"io/fs"
	"syscall/js"
	"testing"
)

// Node has no localStorage, so install one. Full makes writes throw, as a
// browser does at its quota. Blocked makes reading the property itself throw.
func fakeStorage(t *testing.T, mode string) {
	t.Helper()
	js.Global().Call("eval", `(mode) => {
		const kept = new Map();
		const store = {
			getItem: k => kept.has(k) ? kept.get(k) : null,
			setItem: (k, v) => { if (globalThis.storageFull) throw new Error("QuotaExceededError"); kept.set(k, String(v)); },
			removeItem: k => kept.delete(k),
		};
		globalThis.storageFull = false;
		Object.defineProperty(globalThis, "localStorage", { configurable: true, get() {
			if (mode === "blocked") throw new Error("SecurityError");
			return mode === "missing" ? null : store;
		}});
	}`).Invoke(mode)
	t.Cleanup(func() { js.Global().Call("eval", "delete globalThis.localStorage") })
}

func TestFullBrowserKeepsTheOldFile(t *testing.T) {
	fakeStorage(t, "working")
	if _, err := Read("pirate-wars/none"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing file: %v", err)
	}
	if Warning() != "" {
		t.Fatal("warned about working storage")
	}
	want := []byte{0, 255, 128, '\n', 'a'}
	if err := Write("pirate-wars/a", want); err != nil {
		t.Fatal(err)
	}
	js.Global().Set("storageFull", true)
	if err := Write("pirate-wars/a", []byte("new")); err == nil {
		t.Fatal("a full browser reported success")
	}
	if got, err := Read("pirate-wars/a"); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("failed write changed the old file: %v %v", got, err)
	}
	if Warning() == "" {
		t.Fatal("no warning about a full browser")
	}
}

func TestBrowserWithoutStorage(t *testing.T) {
	for _, mode := range []string{"blocked", "missing"} {
		fakeStorage(t, mode)
		if Warning() != blocked {
			t.Fatalf("%s: warning %q", mode, Warning())
		}
		if err := Write("a", nil); err == nil {
			t.Fatalf("%s: write reported success", mode)
		}
		// A blocked store must not pass for an empty one.
		if _, err := Read("a"); err == nil || errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("%s: read said %v", mode, err)
		}
	}
}
