//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"

	"github.com/deck/stc2stw/internal/convert"
	"github.com/deck/stc2stw/internal/lorebook"
)

func main() {
	listPersonas := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) != 2 {
			return errorResult("expected filename and Uint8Array")
		}

		data, err := bytesFromJS(args[1])
		if err != nil {
			return errorResult(err.Error())
		}

		names, err := convert.ListPersonas(data)
		if err != nil {
			return errorResult(err.Error())
		}

		personas := make([]any, 0, len(names))
		for _, name := range names {
			personas = append(personas, name)
		}

		return js.ValueOf(map[string]any{
			"ok":       true,
			"personas": personas,
		})
	})

	runConvert := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) != 1 {
			return errorResult("expected a conversion payload")
		}

		payload := args[0]
		inputValues := payload.Get("inputs")
		inputs := make([]convert.Input, 0, inputValues.Length())
		for i := 0; i < inputValues.Length(); i++ {
			item := inputValues.Index(i)
			data, err := bytesFromJS(item.Get("data"))
			if err != nil {
				return errorResult(err.Error())
			}

			inputs = append(inputs, convert.Input{
				Name:        item.Get("name").String(),
				Data:        data,
				PersonaName: item.Get("personaName").String(),
			})
		}

		optionsValue := payload.Get("options")

		var upgradeBook *lorebook.Lorebook
		upgradeValue := optionsValue.Get("upgrade")
		if !upgradeValue.IsUndefined() && !upgradeValue.IsNull() {
			upgradeData, err := bytesFromJS(upgradeValue)
			if err != nil {
				return errorResult(fmt.Sprintf("upgrade lorebook: %v", err))
			}
			parsedBook, err := lorebook.Parse(upgradeData)
			if err != nil {
				return errorResult(fmt.Sprintf("upgrade lorebook: %v", err))
			}
			upgradeBook = &parsedBook
		}

		output, err := convert.Convert(inputs, convert.Options{
			PositionPresetName:  optionsValue.Get("position").String(),
			Compact:             !optionsValue.Get("noCompact").Bool(),
			IncludeCreatorNotes: optionsValue.Get("addCreatorNotes").Bool(),
			Upgrade:             upgradeBook,
		})
		if err != nil {
			return errorResult(err.Error())
		}

		return js.ValueOf(map[string]any{
			"ok":     true,
			"output": string(output),
		})
	})

	js.Global().Set("stc2stw", js.ValueOf(map[string]any{
		"listPersonas": listPersonas,
		"convert":      runConvert,
	}))

	select {}
}

func bytesFromJS(value js.Value) ([]byte, error) {
	if value.IsUndefined() || value.IsNull() {
		return nil, fmt.Errorf("missing Uint8Array")
	}

	data := make([]byte, value.Get("byteLength").Int())
	js.CopyBytesToGo(data, value)
	return data, nil
}

func errorResult(message string) js.Value {
	return js.ValueOf(map[string]any{
		"ok":    false,
		"error": message,
	})
}
