// Example Dragonfly server that wires in df-plugin and ships with a single
// example plugin (joinannounce). Run with: `go run .`
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/pelletier/go-toml"

	"github.com/ahnsunggwan45/df-plugin"

	// Blank-import bundled example plugins so their init() runs.
	_ "github.com/ahnsunggwan45/df-plugin/example/plugins/joinannounce"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
	chat.Global.Subscribe(chat.StdoutSubscriber{})

	dfplugin.LogLoaded(slog.Default())

	conf, err := readConfig(slog.Default())
	if err != nil {
		panic(err)
	}

	srv := conf.New()
	srv.CloseOnProgramEnd()

	dfplugin.InstallWorld(srv.World())
	dfplugin.InstallWorld(srv.Nether())
	dfplugin.InstallWorld(srv.End())

	srv.Listen()
	for p := range srv.Accept() {
		dfplugin.Install(p)
	}
}

func readConfig(log *slog.Logger) (server.Config, error) {
	c := server.DefaultConfig()
	var zero server.Config
	if _, err := os.Stat("config.toml"); os.IsNotExist(err) {
		data, err := toml.Marshal(c)
		if err != nil {
			return zero, fmt.Errorf("encode default config: %v", err)
		}
		if err := os.WriteFile("config.toml", data, 0644); err != nil {
			return zero, fmt.Errorf("create default config: %v", err)
		}
		return c.Config(log)
	}
	data, err := os.ReadFile("config.toml")
	if err != nil {
		return zero, fmt.Errorf("read config: %v", err)
	}
	if err := toml.Unmarshal(data, &c); err != nil {
		return zero, fmt.Errorf("decode config: %v", err)
	}
	return c.Config(log)
}
