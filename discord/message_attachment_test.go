package discord

import (
	"encoding/json"
	"testing"
)

func TestAttachmentVoice(t *testing.T) {
	const src = `{"id": "5", "filename": "voice-message.ogg", "size": 9, "flags": 8,
		"duration_secs": 1.5, "waveform": "AAEC/w=="}`
	var a Attachment
	if err := json.Unmarshal([]byte(src), &a); err != nil {
		t.Fatal(err)
	}
	if a.DurationSecs != 1.5 || string(a.Waveform) != "\x00\x01\x02\xff" {
		t.Errorf("decoded a voice message of %v s with %v", a.DurationSecs, a.Waveform)
	}
	if a.Flags != AttachmentIsSpoiler {
		t.Errorf("decoded flags %b", a.Flags)
	}
}
