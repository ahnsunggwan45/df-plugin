// Package joinannounce broadcasts a chat message whenever a player joins or
// leaves the server. It demonstrates the minimal shape of a df-plugin plugin:
// register a Plugin value from init(), set only the event fields you care
// about, and let the rest stay nil.
package joinannounce

import (
	"fmt"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/chat"

	"github.com/ahnsunggwan45/df-plugin"
)

func init() {
	dfplugin.Register(dfplugin.Plugin{
		Name: "joinannounce",
		OnJoin: func(p *player.Player) {
			_, _ = chat.Global.WriteString(fmt.Sprintf("%s joined the server.", p.Name()))
		},
		OnQuit: func(p *player.Player) {
			_, _ = chat.Global.WriteString(fmt.Sprintf("%s left the server.", p.Name()))
		},
	})
}
