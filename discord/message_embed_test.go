package discord

import (
	"encoding/json"
	"testing"
)

func TestEmbedComponents(t *testing.T) {
	const src = `{"url": "https://example.com/", "type": "components", "components": [
		{"type": 17, "id": 1, "accent_color": 411053, "components": [
			{"type": 10, "id": 2, "content": "words"}
		]}
	]}`
	var e Embed
	if err := json.Unmarshal([]byte(src), &e); err != nil {
		t.Fatal(err)
	}
	if e.Type != ComponentsEmbed || len(e.Components) != 1 {
		t.Fatalf("decoded %+v", e)
	}
	box, ok := e.Components[0].(*ContainerComponent)
	if !ok || box.AccentColor != 411053 || len(box.Components) != 1 {
		t.Fatalf("the container is %+v", e.Components[0])
	}
	if text, ok := box.Components[0].(*TextDisplayComponent); !ok || text.Content != "words" {
		t.Fatalf("the text is %+v", box.Components[0])
	}
}
