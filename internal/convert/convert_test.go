package convert

import (
	"strings"
	"testing"
)

func TestConvertSingleCardJSON(t *testing.T) {
	t.Parallel()

	data, err := Convert([]Input{{
		Name: "card.json",
		Data: []byte(`{"name":"Alice","description":"Desc"}`),
	}}, Options{
		PositionPresetName: "@duser",
		Compact:            true,
	})
	if err != nil {
		t.Fatalf("Convert returned error: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, `"comment": "Alice"`) {
		t.Fatalf("expected Alice entry, got %q", text)
	}
}

func TestConvertPersonaJSON(t *testing.T) {
	t.Parallel()

	data, err := Convert([]Input{{
		Name:        "personas.json",
		PersonaName: "Bob",
		Data: []byte(`{
			"personas":{"1740236705310-Bob.png":"Bob"},
			"persona_descriptions":{
				"1740236705310-Bob.png":{"description":"Builder"}
			}
		}`),
	}}, Options{
		PositionPresetName: "outlet",
		Compact:            true,
	})
	if err != nil {
		t.Fatalf("Convert returned error: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, `"comment": "Bob"`) || !strings.Contains(text, `"outletName": "stc2stw"`) {
		t.Fatalf("unexpected output %q", text)
	}
}

func TestConvertMassModeMixedInputs(t *testing.T) {
	t.Parallel()

	data, err := Convert([]Input{
		{
			Name: "alice.json",
			Data: []byte(`{"name":"Alice","description":"Analyst"}`),
		},
		{
			Name:        "personas.json",
			PersonaName: "Bob",
			Data: []byte(`{
				"personas":{"1740236705310-Bob.png":"Bob"},
				"persona_descriptions":{
					"1740236705310-Bob.png":{"description":"Builder"}
				}
			}`),
		},
	}, Options{
		PositionPresetName: "bchar",
		Compact:            true,
	})
	if err != nil {
		t.Fatalf("Convert returned error: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, `"comment": "Alice"`) || !strings.Contains(text, `"comment": "Bob"`) {
		t.Fatalf("expected both inputs, got %q", text)
	}
	if strings.Count(text, `"position": 0`) != 2 {
		t.Fatalf("expected both primary entries to use before-char position, got %q", text)
	}
}

func TestConvertSuggestsPersonaSelection(t *testing.T) {
	t.Parallel()

	_, err := Convert([]Input{{
		Name: "personas.json",
		Data: []byte(`{
			"personas":{"1740236705309-Alice.png":"Alice"},
			"persona_descriptions":{"1740236705309-Alice.png":{"description":"Analyst"}}
		}`),
	}}, Options{
		PositionPresetName: "@duser",
		Compact:            true,
	})
	if err == nil || !strings.Contains(err.Error(), "use --persona") {
		t.Fatalf("expected persona hint error, got %v", err)
	}
}

func TestListPersonas(t *testing.T) {
	t.Parallel()

	names, err := ListPersonas([]byte(`{
		"personas":{
			"1740236705309-Alice.png":"Alice",
			"1740236705310-Bob.png":"Bob"
		},
		"persona_descriptions":{}
	}`))
	if err != nil {
		t.Fatalf("ListPersonas returned error: %v", err)
	}
	if len(names) != 2 || names[0] != "Alice" || names[1] != "Bob" {
		t.Fatalf("unexpected names: %#v", names)
	}
}
