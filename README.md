# df-plugin

Lightweight plugin and event bus for the [df-mc/dragonfly](https://github.com/df-mc/dragonfly) Minecraft Bedrock server.

Register callbacks for every `player.Handler` event Dragonfly emits — no need to implement the full interface.

## Install

```bash
go get github.com/ahnsunggwan45/df-plugin
```

Requires Go 1.23+ and `github.com/df-mc/dragonfly`.

## Quick start

Wire the plugin manager into your server's `Accept` loop:

```go
package main

import (
    "log/slog"

    "github.com/df-mc/dragonfly/server"
    "github.com/df-mc/dragonfly/server/player/chat"

    "github.com/ahnsunggwan45/df-plugin"

    // Blank-import your plugins so their init() runs.
    _ "yourmodule/plugins/joinannounce"
)

func main() {
    chat.Global.Subscribe(chat.StdoutSubscriber{})
    dfplugin.LogLoaded(slog.Default())

    srv := server.DefaultConfig().MustNew()
    srv.CloseOnProgramEnd()
    srv.Listen()

    for p := range srv.Accept() {
        dfplugin.Install(p) // attaches handler + fires OnJoin
    }
}
```

## Writing a plugin

Each plugin is just a package whose `init()` calls `dfplugin.Register`. Set only the event fields you care about — the rest are skipped.

```go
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
```

Then blank-import the plugin package from your main package so its `init()` runs.

## Supported events

All 36 methods of Dragonfly's `player.Handler` are exposed as optional callbacks:

`OnJoin`, `OnQuit`, `OnMove`, `OnJump`, `OnTeleport`, `OnChangeWorld`, `OnToggleSprint`, `OnToggleSneak`, `OnChat`, `OnFoodLoss`, `OnHeal`, `OnHurt`, `OnDeath`, `OnRespawn`, `OnSkinChange`, `OnFireExtinguish`, `OnStartBreak`, `OnBlockBreak`, `OnBlockPlace`, `OnBlockPick`, `OnItemUse`, `OnItemUseOnBlock`, `OnItemUseOnEntity`, `OnItemRelease`, `OnItemConsume`, `OnAttackEntity`, `OnExperienceGain`, `OnPunchAir`, `OnSignEdit`, `OnSleep`, `OnLecternPageTurn`, `OnItemDamage`, `OnItemPickup`, `OnHeldSlotChange`, `OnItemDrop`, `OnTransfer`, `OnCommand`, `OnDiagnostics`.

## Cancelling and mutating events

Most callbacks receive `ctx *player.Context`. Call `ctx.Cancel()` to cancel the event. Pointer arguments (e.g. `msg *string`, `damage *float64`, `drops *[]item.Stack`) may be reassigned to mutate the event payload.

```go
OnChat: func(ctx *player.Context, p *player.Player, msg *string) {
    if strings.Contains(*msg, "badword") {
        ctx.Cancel()
        return
    }
    *msg = "[chat] " + *msg
},
OnBlockBreak: func(ctx *player.Context, p *player.Player, pos cube.Pos, drops *[]item.Stack, xp *int) {
    if p.GameMode() != world.GameModeCreative {
        ctx.Cancel() // survival players cannot break blocks
    }
},
```

## Example

A runnable example server lives under [`example/`](./example). It bundles the `joinannounce` plugin and produces a working Bedrock server on `:19132`:

```bash
git clone https://github.com/ahnsunggwan45/df-plugin
cd df-plugin/example
go run .
```

Connect with a Bedrock client to `localhost:19132` and you should see `<name> joined the server.` in chat.

## Roadmap

- v0.1 — `player.Handler` coverage (current).
- v0.2 — `world.Handler` (entity spawn, explosions, fire spread, liquids, etc.).
- v0.3 — `inventory.Handler` (take, place, drop).

## License

MIT
