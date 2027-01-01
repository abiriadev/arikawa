package discord

import (
	"reflect"
	"testing"
)

func TestCheckpointCardComponent(t *testing.T) {
	c, err := ParseComponent([]byte(`{"type":20,"id":1,"checkpoint_data":{"version":1,"card_color_palette":2,
		"character":{"base":2,"shoes":3,"outfit":4,"face":5,"hat":6,"wearable":7,"aura":null},
		"stats":{"total_voice_minutes":90.5,"num_messages_sent":12,"num_emojis_sent":3,"total_days_played":4,
			"top_guild":{"guild_id":123,"guild_name":"Tea","guild_icon":"abc"},"top_guild_num_days_interacted":5,
			"top_emoji":{"emoji_id":960837203364302878,"emoji_name":"x"},"top_game":null,"power_level":9,"power_level_percentile":50}}}`))
	if err != nil {
		t.Fatal(err)
	}

	want := &CheckpointCardComponent{Data: CheckpointData{
		Version:   CheckpointVersion2026,
		Palette:   2,
		Character: &CheckpointCharacter{Base: 2, Shoes: 3, Outfit: 4, Face: 5, Hat: 6, Wearable: 7},
		Stats: &CheckpointStats{
			VoiceMinutes: 90.5, MessagesSent: 12, EmojisSent: 3, DaysPlayed: 4, TopGuildDays: 5,
			PowerLevel: 9, PowerLevelPct: 50,
			TopGuild: &CheckpointGuild{ID: 123, Name: "Tea", Icon: "abc"},
			TopEmoji: &CheckpointEmoji{ID: 960837203364302878, Name: "x"},
		},
	}}
	if !reflect.DeepEqual(c, want) {
		t.Errorf("parsed %#v", c)
	}
	if c.Type().String() != "CheckpointCard" {
		t.Errorf("it is a %s", c.Type())
	}
}

func TestCheckpointCardComponent2025(t *testing.T) {
	c, err := ParseComponent([]byte(`{"type":20,"id":1,"checkpoint_data":{"version":0,"card_id":4,"num_messages_sent":12,
		"power_level":9.5,"top_game":{"application_id":"5","application_name":"Kites","application_image_id":"abc"}}}`))
	if err != nil {
		t.Fatal(err)
	}

	want := &CheckpointCardComponent{Data: CheckpointData{CardID: 4, Stats: &CheckpointStats{
		MessagesSent: 12, PowerLevel: 9.5, TopGame: &CheckpointGame{ID: 5, Name: "Kites", Icon: "abc"},
	}}}
	if !reflect.DeepEqual(c, want) {
		t.Errorf("parsed %#v", c)
	}
}

func TestCheckpointCardComponentUnreadable(t *testing.T) {
	for _, stats := range []string{`"new"`, `{"top_emoji":{"emoji_id":[]}}`} {
		c, err := ParseComponent([]byte(`{"type":20,"checkpoint_data":{"version":1,"stats":` + stats + `}}`))
		if err != nil {
			t.Fatalf("stats %s fail the message: %v", stats, err)
		}
		if !reflect.DeepEqual(c, &CheckpointCardComponent{}) {
			t.Errorf("stats %s are read as %#v", stats, c)
		}
	}
}
