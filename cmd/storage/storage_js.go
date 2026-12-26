package storage

import (
	"encoding/base64"
	"errors"
	"io/fs"
	"strings"
	"syscall/js"
)

const (
	SaveFailed = "Could not save. This browser is out of space or blocks storage."
	blocked    = "This browser is blocking storage. Careers can't be saved."
)

var errUnavailable = errors.Join(errors.New("browser storage unavailable"), fs.ErrPermission)

func ConfigDir() (string, error) { return "", nil }

// call runs one localStorage method. Browsers throw when storage is blocked
// or full. Reading the property can throw too, and a plain Get would then end
// the program, so fetch it through a call that Go can recover from.
func call(method string, args ...any) (v js.Value, err error) {
	defer func() {
		if recover() != nil {
			err = errUnavailable
		}
	}()
	store := js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
	return store.Call(method, args...), nil
}

// Write replaces a file whole, or fails and leaves the old one.
func Write(path string, data []byte) error {
	_, err := call("setItem", path, base64.StdEncoding.EncodeToString(data))
	return err
}

func Read(path string) ([]byte, error) {
	v, err := call("getItem", path)
	if err != nil {
		return nil, err
	}
	if v.Type() != js.TypeString {
		return nil, fs.ErrNotExist
	}
	return base64.StdEncoding.DecodeString(v.String())
}

// List names the files in a folder, in no fixed order.
func List(dir string) (names []string, err error) {
	defer func() {
		if recover() != nil {
			names, err = nil, errUnavailable
		}
	}()
	store := js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
	for i := range store.Get("length").Int() {
		if name, ok := strings.CutPrefix(store.Call("key", i).String(), dir+"/"); ok {
			names = append(names, name)
		}
	}
	return names, nil
}

func Remove(path string) error {
	_, err := call("removeItem", path)
	return err
}

// Export hands the player a copy of a file as a download.
func Export(name string, data []byte) (where string, err error) {
	defer func() {
		if recover() != nil {
			err = errUnavailable
		}
	}()
	array := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(array, data)
	blob := js.Global().Get("Blob").New([]any{array})
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	link := js.Global().Get("document").Call("createElement", "a")
	link.Set("href", url)
	link.Set("download", name)
	link.Call("click")
	return "your downloads as " + name, nil
}

// OnHide calls f when the page is hidden, loses focus or closes. A closing tab
// gives no later chance to save, so f must finish without waiting.
func OnHide(f func()) {
	handler := js.FuncOf(func(js.Value, []js.Value) any { f(); return nil })
	for _, event := range []string{"blur", "pagehide"} {
		js.Global().Call("addEventListener", event, handler)
	}
	js.Global().Get("document").Call("addEventListener", "visibilitychange", handler)
}

// Warning tells a player before they invest hours in a career that this
// browser won't keep it. It is empty when saving works.
func Warning() string {
	const probe = "pirate-wars/storage-check"
	if Write(probe, []byte("ok")) != nil {
		return blocked
	}
	_, _ = call("removeItem", probe)
	return ""
}
