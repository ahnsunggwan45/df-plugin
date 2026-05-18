# df-plugin

Lightweight plugin and event bus for the [df-mc/dragonfly](https://github.com/df-mc/dragonfly) Minecraft Bedrock server.

Register callbacks for events emitted by Dragonfly's `player.Handler`, `world.Handler`, and `inventory.Handler` interfaces — no need to implement the full interfaces yourself.

## Install

```bash
go get github.com/ahnsunggwan45/df-plugin
```

Requires Go 1.23+ and `github.com/df-mc/dragonfly`.

## Quick start

Wire the plugin manager into your server:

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

    // Attach world handler to each built-in dimension.
    dfplugin.InstallWorld(srv.World())
    dfplugin.InstallWorld(srv.Nether())
    dfplugin.InstallWorld(srv.End())

    srv.Listen()
    for p := range srv.Accept() {
        dfplugin.Install(p) // attaches player + inventory handlers, fires OnJoin
    }
}
```

## Writing a plugin

Each plugin is just a package whose `init()` calls `dfplugin.Register`. Set only the event fields you care about — the rest stay nil.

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

### Player events (36)
Attached per player via `dfplugin.Install(p)`.

`OnJoin`, `OnQuit`, `OnMove`, `OnJump`, `OnTeleport`, `OnChangeWorld`, `OnToggleSprint`, `OnToggleSneak`, `OnChat`, `OnFoodLoss`, `OnHeal`, `OnHurt`, `OnDeath`, `OnRespawn`, `OnSkinChange`, `OnFireExtinguish`, `OnStartBreak`, `OnBlockBreak`, `OnBlockPlace`, `OnBlockPick`, `OnItemUse`, `OnItemUseOnBlock`, `OnItemUseOnEntity`, `OnItemRelease`, `OnItemConsume`, `OnAttackEntity`, `OnExperienceGain`, `OnPunchAir`, `OnSignEdit`, `OnSleep`, `OnLecternPageTurn`, `OnItemDamage`, `OnItemPickup`, `OnHeldSlotChange`, `OnItemDrop`, `OnTransfer`, `OnCommand`, `OnDiagnostics`.

### World events (12)
Attached per world via `dfplugin.InstallWorld(w)`.

`OnLiquidFlow`, `OnLiquidDecay`, `OnLiquidHarden`, `OnSound`, `OnFireSpread`, `OnBlockBurn`, `OnCropTrample`, `OnLeavesDecay`, `OnEntitySpawn`, `OnEntityDespawn`, `OnExplosion`, `OnWorldClose`.

### Inventory events (3)
`dfplugin.Install(p)` attaches them to the player's main inventory. For other inventories (armour, ender chest, custom containers) call `inv.Handle(dfplugin.InventoryHandler())` yourself.

`OnInventoryTake`, `OnInventoryPlace`, `OnInventoryDrop`.

## Cancelling and mutating events

Most callbacks receive a `*Context` (player, world, or inventory). Call `ctx.Cancel()` to cancel the event. Pointer arguments (e.g. `msg *string`, `damage *float64`, `drops *[]item.Stack`, `entities *[]world.Entity`) may be reassigned to mutate the event payload.

```go
OnChat: func(ctx *player.Context, p *player.Player, msg *string) {
    if strings.Contains(*msg, "badword") {
        ctx.Cancel()
        return
    }
    *msg = "[chat] " + *msg
},
OnExplosion: func(ctx *world.Context, position mgl64.Vec3, entities *[]world.Entity, blocks *[]cube.Pos, itemDropChance *float64, spawnFire *bool) {
    *blocks = nil // explosion no longer breaks blocks
},
OnInventoryDrop: func(ctx *inventory.Context, slot int, it item.Stack) {
    ctx.Cancel() // disable item dropping from inventories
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

## License

MIT
