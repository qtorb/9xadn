//go:build js && wasm

package main

import (
	"encoding/json"
	"github.com/qtorb/9xadn/core"
	"syscall/js"
)

func main() {
	js.Global().Set("replay", js.FuncOf(func(_ js.Value, a []js.Value) any {
		l, s, err := core.Parse(a[0].String(), a[1].Int())
		if err != nil {
			return ""
		}
		out, _ := json.Marshal([]any{l, s})
		return string(out)
	}))
	select {}
}
