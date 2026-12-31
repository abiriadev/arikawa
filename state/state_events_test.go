package state

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
)

func TestReactionCounts(t *testing.T) {
	var kept []discord.Reaction
	const sent = `[{
		"emoji": {"id": null, "name": "x"}, "count": 3,
		"count_details": {"burst": 1, "normal": 2},
		"burst_colors": ["#4c704f", "#5f903e"], "me_burst": true, "me": false
	}]`
	if err := json.Unmarshal([]byte(sent), &kept); err != nil {
		t.Fatal(err)
	}
	if r := kept[0]; !r.MeBurst || r.Me || len(r.BurstColors) != 2 {
		t.Fatalf("decoded %+v", r)
	}
	emoji := kept[0].Emoji
	was := kept[0]

	rs := addReaction(kept, &gateway.MessageReactionAddEvent{Emoji: emoji}, true)
	rs = addReaction(rs, &gateway.MessageReactionAddEvent{Emoji: emoji, Burst: true, Type: discord.BurstReaction, BurstColors: []string{"#ffffff"}}, false)
	want := discord.Reaction{
		Count: 5, CountDetails: discord.ReactionCountDetails{Burst: 2, Normal: 3},
		Me: true, MeBurst: true, Emoji: emoji, BurstColors: []string{"#ffffff"},
	}
	if !reflect.DeepEqual(rs[0], want) {
		t.Fatalf("after two more %+v, want %+v", rs[0], want)
	}

	rs, _ = removeReaction(rs, &gateway.MessageReactionRemoveEvent{Emoji: emoji, Burst: true}, true)
	if r := rs[0]; r.MeBurst || !r.Me || r.CountDetails.Burst != 1 || r.Count != 4 {
		t.Fatalf("after the super reaction went %+v", r)
	}
	if !reflect.DeepEqual(kept[0], was) {
		t.Fatalf("the slice in the store changed to %+v", kept[0])
	}

	one := addReaction(nil, &gateway.MessageReactionAddEvent{Emoji: emoji, Burst: true}, false)
	if one, ok := removeReaction(one, &gateway.MessageReactionRemoveEvent{Emoji: emoji, Burst: true}, false); !ok || len(one) != 0 {
		t.Fatalf("left %+v", one)
	}
	if _, ok := removeReaction(nil, &gateway.MessageReactionRemoveEvent{Emoji: emoji}, false); ok {
		t.Fatal("removed a reaction that is not there")
	}
}
