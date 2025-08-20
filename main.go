//go:build js && wasm

package main

import (
    "strconv"
    "syscall/js"
)

func main() {
    document := js.Global().Get("document")
    app := document.Call("querySelector", "#app")
    if app.Truthy() {
        app.Set("innerHTML", `
          <hgroup>
            <h2>WASM-powered counter</h2>
            <p>Click the button to increment a value managed entirely by Go.</p>
          </hgroup>
          <div class="grid">
            <button id="counterBtn" class="contrast">Clicked 0 times</button>
            <input id="nameInput" placeholder="Type your name" />
          </div>
          <p id="greeting" class="secondary"></p>
        `)

        // Counter state
        count := 0
        btn := document.Call("getElementById", "counterBtn")
        onClick := js.FuncOf(func(this js.Value, args []js.Value) any {
            count++
            btn.Set("textContent", "Clicked "+strconv.Itoa(count)+" times")
            return nil
        })
        btn.Call("addEventListener", "click", onClick)

        // Live greeting
        input := document.Call("getElementById", "nameInput")
        greeting := document.Call("getElementById", "greeting")
        onInput := js.FuncOf(func(this js.Value, args []js.Value) any {
            val := input.Get("value").String()
            if val == "" {
                greeting.Set("textContent", "")
            } else {
                greeting.Set("textContent", "Hello, "+val+"! 👋")
            }
            return nil
        })
        input.Call("addEventListener", "input", onInput)
    }

    // Keep running
    select {}
}
