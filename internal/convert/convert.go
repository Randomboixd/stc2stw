package convert

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/deck/stc2stw/internal/card"
	"github.com/deck/stc2stw/internal/lorebook"
	"github.com/deck/stc2stw/internal/persona"
)

type Input struct {
	Name        string
	Data        []byte
	PersonaName string
}

type Options struct {
	PositionPresetName  string
	Compact             bool
	IncludeCreatorNotes bool
	Upgrade             *lorebook.Lorebook
}

func Convert(inputs []Input, options Options) ([]byte, error) {
	if len(inputs) == 0 {
		return nil, fmt.Errorf("expected at least one input")
	}

	preset, err := lorebook.ResolvePositionPreset(options.PositionPresetName)
	if err != nil {
		return nil, err
	}

	parsedCards := make([]card.Card, 0, len(inputs))
	for _, input := range inputs {
		parsedCard, err := ParseInput(input)
		if err != nil {
			return nil, err
		}
		parsedCards = append(parsedCards, parsedCard)
	}

	book := lorebook.BuildManyWithOptions(parsedCards, preset, lorebook.BuildOptions{
		Compact:             options.Compact,
		IncludeCreatorNotes: options.IncludeCreatorNotes,
	})
	if options.Upgrade != nil {
		book, _ = lorebook.Upgrade(*options.Upgrade, book)
	}

	return lorebook.Marshal(book)
}

func ParseInput(input Input) (card.Card, error) {
	ext := strings.ToLower(filepath.Ext(input.Name))
	switch ext {
	case ".png":
		if strings.TrimSpace(input.PersonaName) != "" {
			return card.Card{}, fmt.Errorf("--persona requires a json persona export input")
		}
		return card.ParsePNG(input.Data)
	case ".json":
		if strings.TrimSpace(input.PersonaName) != "" {
			return persona.ParseJSON(input.Data, input.PersonaName)
		}
		if persona.LooksLikeExportJSON(input.Data) {
			return card.Card{}, fmt.Errorf("input looks like a persona export; use --persona \"<Name>\" to select one persona")
		}
		return card.ParseJSON(input.Data)
	default:
		return card.Card{}, fmt.Errorf("unsupported input extension %q", ext)
	}
}

func ListPersonas(data []byte) ([]string, error) {
	return persona.ListNames(data)
}
