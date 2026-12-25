package storage

import (
	"encoding/base64"
	"errors"
	"io/fs"
	"syscall/js"
)

const (
	SaveFailed = "Save failed. This browser is out of space or blocks storage."
	blocked    = "This browser is blocking storage. Your career can't be saved."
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
