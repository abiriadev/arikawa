package discord

import "github.com/diamondburned/arikawa/v3/utils/json"

// CheckpointVersion is the year a checkpoint card is of.
type CheckpointVersion int

const (
	CheckpointVersion2025 CheckpointVersion = iota
	CheckpointVersion2026
)

// CheckpointCardComponent is the card of a user's Checkpoint, Discord's recap
// of their year, as shared in a message.
//
// It is undocumented: only Discord's own clients send it.
type CheckpointCardComponent struct {
	Data CheckpointData `json:"checkpoint_data"`
}

// CheckpointData is what a checkpoint card shows.
type CheckpointData struct {
	Version CheckpointVersion `json:"version"`
	// CardID is the number of the picture on a card of 2025.
	CardID int `json:"card_id"`
	// Palette is the number of the colors of a card of 2026.
	Palette int `json:"card_color_palette"`
	// Character is the figure on the card, or nil for a card without one.
	Character *CheckpointCharacter `json:"character"`
	// Stats are the numbers on the card, or nil for a card without them. One of
	// 2025, which has them beside its own fields, always has them here.
	Stats *CheckpointStats `json:"stats"`
}

// UnmarshalJSON unmarshals the data, and the numbers of a card of 2025 into
// Stats.
func (d *CheckpointData) UnmarshalJSON(b []byte) error {
	type data CheckpointData

	if err := json.Unmarshal(b, (*data)(d)); err != nil {
		return err
	}
	if d.Version != CheckpointVersion2025 {
		return nil
	}

	d.Stats = new(CheckpointStats)
	return json.Unmarshal(b, d.Stats)
}

// CheckpointCharacter names the parts a figure is made of, each by its number.
type CheckpointCharacter struct {
	Base     int `json:"base"`
	Shoes    int `json:"shoes"`
	Outfit   int `json:"outfit"`
	Face     int `json:"face"`
	Hat      int `json:"hat"`
	Wearable int `json:"wearable"`
	Aura     int `json:"aura"`
}

// CheckpointStats is what a user did in the year.
type CheckpointStats struct {
	VoiceMinutes  float64 `json:"total_voice_minutes"`
	MessagesSent  float64 `json:"num_messages_sent"`
	EmojisSent    float64 `json:"num_emojis_sent"`
	DaysPlayed    float64 `json:"total_days_played"`
	TopGuildDays  float64 `json:"top_guild_num_days_interacted"`
	PowerLevel    float64 `json:"power_level"`
	PowerLevelPct float64 `json:"power_level_percentile"`

	TopGuild *CheckpointGuild `json:"top_guild"`
	TopEmoji *CheckpointEmoji `json:"top_emoji"`
	TopGame  *CheckpointGame  `json:"top_game"`
}

// CheckpointGuild is the guild a user was in the most.
type CheckpointGuild struct {
	ID   GuildID `json:"guild_id"`
	Name string  `json:"guild_name"`
	Icon Hash    `json:"guild_icon"`
}

// CheckpointEmoji is the emoji a user sent the most. One of Unicode, whose Name
// is the emoji itself, has a small number for an ID, such as 77, which is not
// that of a custom emoji.
type CheckpointEmoji struct {
	ID   EmojiID `json:"emoji_id"`
	Name string  `json:"emoji_name"`
}

// CheckpointGame is the game a user played the most.
type CheckpointGame struct {
	ID   AppID  `json:"application_id"`
	Name string `json:"application_name"`
	Icon Hash   `json:"application_image_id"`
}

// Type implements the Component interface.
func (c *CheckpointCardComponent) Type() ComponentType { return CheckpointCardComponentType }

func (c *CheckpointCardComponent) _cmp() {}
func (c *CheckpointCardComponent) _tlc() {}

// UnmarshalJSON unmarshals the card. Since its format is undocumented and may
// change, a card that cannot be read is left empty, which spares the message it
// is in and the others that came with it.
func (c *CheckpointCardComponent) UnmarshalJSON(b []byte) error {
	type card CheckpointCardComponent

	var v card
	if err := json.Unmarshal(b, &v); err != nil {
		*c = CheckpointCardComponent{}
		return nil
	}

	*c = CheckpointCardComponent(v)
	return nil
}

// MarshalJSON marshals the card in the format Discord has it.
func (c *CheckpointCardComponent) MarshalJSON() ([]byte, error) {
	type card CheckpointCardComponent

	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		*card
	}{CheckpointCardComponentType, (*card)(c)})
}
