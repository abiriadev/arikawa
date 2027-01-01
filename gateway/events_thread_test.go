package gateway

import (
	"encoding/json"
	"testing"
)

func TestThreadListSyncMessages(t *testing.T) {
	const src = `{"guild_id": "1", "threads": [{"id": "2", "type": 11}], "members": [],
		"most_recent_messages": [{"id": "3", "channel_id": "2", "content": "words"}]}`
	var ev ThreadListSyncEvent
	if err := json.Unmarshal([]byte(src), &ev); err != nil {
		t.Fatal(err)
	}
	if len(ev.MostRecentMessages) != 1 {
		t.Fatalf("decoded %d messages", len(ev.MostRecentMessages))
	}
	if m := ev.MostRecentMessages[0]; m.ID != 3 || m.ChannelID != 2 || m.Content != "words" {
		t.Errorf("decoded the message %+v", m)
	}
}
