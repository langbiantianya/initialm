//go:build js && wasm

package lib

import "syscall/js"

// Base64Download 使用浏览器 Data URL 触发 ZIP 下载。
func Base64Download(fileName, b64Data string) {
	document := js.Global().Get("document")
	link := document.Call("createElement", "a")
	link.Set("href", "data:application/zip;base64,"+b64Data)
	link.Set("download", fileName)
	document.Get("body").Call("appendChild", link)
	link.Call("click")
	link.Call("remove")
}
