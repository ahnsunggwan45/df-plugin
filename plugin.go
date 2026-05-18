// Package dfplugin provides a lightweight plugin/event-bus layer for the
// df-mc/dragonfly Minecraft Bedrock server. Plugins are registered via
// Register() (typically from init()) and receive callbacks for events
// emitted by Dragonfly's player.Handler, world.Handler and
// inventory.Handler interfaces.
package dfplugin

import (
	"log/slog"
	"net"
	"time"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/skin"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// Plugin describes a unit of behavior. Set only the fields whose events you
// care about — the rest stay nil and are skipped at dispatch time.
type Plugin struct {
	Name string

	// Player events (attached per player via Install).
	OnJoin            func(p *player.Player)
	OnMove            func(ctx *player.Context, p *player.Player, newPos mgl64.Vec3, newRot cube.Rotation)
	OnJump            func(p *player.Player)
	OnTeleport        func(ctx *player.Context, p *player.Player, pos mgl64.Vec3)
	OnChangeWorld     func(p *player.Player, before, after *world.World)
	OnToggleSprint    func(ctx *player.Context, p *player.Player, after bool)
	OnToggleSneak     func(ctx *player.Context, p *player.Player, after bool)
	OnChat            func(ctx *player.Context, p *player.Player, msg *string)
	OnFoodLoss        func(ctx *player.Context, p *player.Player, from int, to *int)
	OnHeal            func(ctx *player.Context, p *player.Player, health *float64, src world.HealingSource)
	OnHurt            func(ctx *player.Context, p *player.Player, damage *float64, immune bool, attackImmunity *time.Duration, src world.DamageSource)
	OnDeath           func(p *player.Player, src world.DamageSource, keepInv *bool)
	OnRespawn         func(p *player.Player, pos *mgl64.Vec3, w **world.World)
	OnSkinChange      func(ctx *player.Context, p *player.Player, skin *skin.Skin)
	OnFireExtinguish  func(ctx *player.Context, p *player.Player, pos cube.Pos)
	OnStartBreak      func(ctx *player.Context, p *player.Player, pos cube.Pos)
	OnBlockBreak      func(ctx *player.Context, p *player.Player, pos cube.Pos, drops *[]item.Stack, xp *int)
	OnBlockPlace      func(ctx *player.Context, p *player.Player, pos cube.Pos, b world.Block)
	OnBlockPick       func(ctx *player.Context, p *player.Player, pos cube.Pos, b world.Block)
	OnItemUse         func(ctx *player.Context, p *player.Player)
	OnItemUseOnBlock  func(ctx *player.Context, p *player.Player, pos cube.Pos, face cube.Face, clickPos mgl64.Vec3)
	OnItemUseOnEntity func(ctx *player.Context, p *player.Player, e world.Entity)
	OnItemRelease     func(ctx *player.Context, p *player.Player, i item.Stack, dur time.Duration)
	OnItemConsume     func(ctx *player.Context, p *player.Player, i item.Stack)
	OnAttackEntity    func(ctx *player.Context, p *player.Player, e world.Entity, force, height *float64, critical *bool)
	OnExperienceGain  func(ctx *player.Context, p *player.Player, amount *int)
	OnPunchAir        func(ctx *player.Context, p *player.Player)
	OnSignEdit        func(ctx *player.Context, p *player.Player, pos cube.Pos, frontSide bool, oldText, newText string)
	OnSleep           func(ctx *player.Context, p *player.Player, sendReminder *bool)
	OnLecternPageTurn func(ctx *player.Context, p *player.Player, pos cube.Pos, oldPage int, newPage *int)
	OnItemDamage      func(ctx *player.Context, p *player.Player, i item.Stack, damage *int)
	OnItemPickup      func(ctx *player.Context, p *player.Player, i *item.Stack)
	OnHeldSlotChange  func(ctx *player.Context, p *player.Player, from, to int)
	OnItemDrop        func(ctx *player.Context, p *player.Player, s item.Stack)
	OnTransfer        func(ctx *player.Context, p *player.Player, addr *net.UDPAddr)
	OnCommand         func(ctx *player.Context, p *player.Player, command cmd.Command, args []string)
	OnQuit            func(p *player.Player)
	OnDiagnostics     func(p *player.Player, d session.Diagnostics)

	// World events (attached per world via InstallWorld).
	OnLiquidFlow    func(ctx *world.Context, from, into cube.Pos, liquid world.Liquid, replaced world.Block)
	OnLiquidDecay   func(ctx *world.Context, pos cube.Pos, before, after world.Liquid)
	OnLiquidHarden  func(ctx *world.Context, hardenedPos cube.Pos, liquidHardened, otherLiquid, newBlock world.Block)
	OnSound         func(ctx *world.Context, s world.Sound, pos mgl64.Vec3)
	OnFireSpread    func(ctx *world.Context, from, to cube.Pos)
	OnBlockBurn     func(ctx *world.Context, pos cube.Pos)
	OnCropTrample   func(ctx *world.Context, pos cube.Pos)
	OnLeavesDecay   func(ctx *world.Context, pos cube.Pos)
	OnEntitySpawn   func(tx *world.Tx, e world.Entity)
	OnEntityDespawn func(tx *world.Tx, e world.Entity)
	OnExplosion     func(ctx *world.Context, position mgl64.Vec3, entities *[]world.Entity, blocks *[]cube.Pos, itemDropChance *float64, spawnFire *bool)
	OnWorldClose    func(tx *world.Tx)

	// Inventory events. Attached to the player's main inventory by Install.
	// Hook other inventories (armour, ender chest, containers) manually with
	// inv.Handle(dfplugin.InventoryHandler()).
	OnInventoryTake  func(ctx *inventory.Context, slot int, it item.Stack)
	OnInventoryPlace func(ctx *inventory.Context, slot int, it item.Stack)
	OnInventoryDrop  func(ctx *inventory.Context, slot int, it item.Stack)
}

var registry []Plugin

// Register adds a plugin to the global registry. Call this from an init()
// function in the plugin's package and ensure the package is imported
// (typically via a blank import in the application's main package).
func Register(p Plugin) { registry = append(registry, p) }

// Plugins returns a snapshot of currently registered plugins.
func Plugins() []Plugin {
	out := make([]Plugin, len(registry))
	copy(out, registry)
	return out
}

// LogLoaded prints the list of registered plugins to the given logger.
func LogLoaded(log *slog.Logger) {
	names := make([]string, 0, len(registry))
	for _, p := range registry {
		names = append(names, p.Name)
	}
	log.Info("Plugins loaded", "count", len(registry), "plugins", names)
}

// Install attaches the composite player and inventory handlers to a player
// and fires OnJoin hooks. Call this once per player from the srv.Accept()
// loop.
func Install(p *player.Player) {
	p.Handle(&playerHandler{p: p})
	p.Inventory().Handle(InventoryHandler())

	for _, pl := range registry {
		if pl.OnJoin == nil {
			continue
		}
		slog.Info("Plugin OnJoin fired", "plugin", pl.Name, "player", p.Name())
		pl.OnJoin(p)
	}
}

// InstallWorld attaches the composite world handler to a world. Call this
// once per world on server startup (typically for srv.World(), srv.Nether(),
// srv.End()).
func InstallWorld(w *world.World) {
	w.Handle(&worldHandler{})
}

// InventoryHandler returns an inventory.Handler that fans out to all
// registered plugins' OnInventory* callbacks. Attach it to any inventory you
// want plugins to observe.
func InventoryHandler() inventory.Handler {
	return &inventoryHandler{}
}

type playerHandler struct {
	player.NopHandler
	p *player.Player
}

func (h *playerHandler) HandleMove(ctx *player.Context, newPos mgl64.Vec3, newRot cube.Rotation) {
	for _, pl := range registry {
		if pl.OnMove != nil {
			pl.OnMove(ctx, h.p, newPos, newRot)
		}
	}
}
func (h *playerHandler) HandleJump(p *player.Player) {
	for _, pl := range registry {
		if pl.OnJump != nil {
			pl.OnJump(p)
		}
	}
}
func (h *playerHandler) HandleTeleport(ctx *player.Context, pos mgl64.Vec3) {
	for _, pl := range registry {
		if pl.OnTeleport != nil {
			pl.OnTeleport(ctx, h.p, pos)
		}
	}
}
func (h *playerHandler) HandleChangeWorld(p *player.Player, before, after *world.World) {
	for _, pl := range registry {
		if pl.OnChangeWorld != nil {
			pl.OnChangeWorld(p, before, after)
		}
	}
}
func (h *playerHandler) HandleToggleSprint(ctx *player.Context, after bool) {
	for _, pl := range registry {
		if pl.OnToggleSprint != nil {
			pl.OnToggleSprint(ctx, h.p, after)
		}
	}
}
func (h *playerHandler) HandleToggleSneak(ctx *player.Context, after bool) {
	for _, pl := range registry {
		if pl.OnToggleSneak != nil {
			pl.OnToggleSneak(ctx, h.p, after)
		}
	}
}
func (h *playerHandler) HandleChat(ctx *player.Context, message *string) {
	for _, pl := range registry {
		if pl.OnChat != nil {
			pl.OnChat(ctx, h.p, message)
		}
	}
}
func (h *playerHandler) HandleFoodLoss(ctx *player.Context, from int, to *int) {
	for _, pl := range registry {
		if pl.OnFoodLoss != nil {
			pl.OnFoodLoss(ctx, h.p, from, to)
		}
	}
}
func (h *playerHandler) HandleHeal(ctx *player.Context, health *float64, src world.HealingSource) {
	for _, pl := range registry {
		if pl.OnHeal != nil {
			pl.OnHeal(ctx, h.p, health, src)
		}
	}
}
func (h *playerHandler) HandleHurt(ctx *player.Context, damage *float64, immune bool, attackImmunity *time.Duration, src world.DamageSource) {
	for _, pl := range registry {
		if pl.OnHurt != nil {
			pl.OnHurt(ctx, h.p, damage, immune, attackImmunity, src)
		}
	}
}
func (h *playerHandler) HandleDeath(p *player.Player, src world.DamageSource, keepInv *bool) {
	for _, pl := range registry {
		if pl.OnDeath != nil {
			pl.OnDeath(p, src, keepInv)
		}
	}
}
func (h *playerHandler) HandleRespawn(p *player.Player, pos *mgl64.Vec3, w **world.World) {
	for _, pl := range registry {
		if pl.OnRespawn != nil {
			pl.OnRespawn(p, pos, w)
		}
	}
}
func (h *playerHandler) HandleSkinChange(ctx *player.Context, sk *skin.Skin) {
	for _, pl := range registry {
		if pl.OnSkinChange != nil {
			pl.OnSkinChange(ctx, h.p, sk)
		}
	}
}
func (h *playerHandler) HandleFireExtinguish(ctx *player.Context, pos cube.Pos) {
	for _, pl := range registry {
		if pl.OnFireExtinguish != nil {
			pl.OnFireExtinguish(ctx, h.p, pos)
		}
	}
}
func (h *playerHandler) HandleStartBreak(ctx *player.Context, pos cube.Pos) {
	for _, pl := range registry {
		if pl.OnStartBreak != nil {
			pl.OnStartBreak(ctx, h.p, pos)
		}
	}
}
func (h *playerHandler) HandleBlockBreak(ctx *player.Context, pos cube.Pos, drops *[]item.Stack, xp *int) {
	for _, pl := range registry {
		if pl.OnBlockBreak != nil {
			pl.OnBlockBreak(ctx, h.p, pos, drops, xp)
		}
	}
}
func (h *playerHandler) HandleBlockPlace(ctx *player.Context, pos cube.Pos, b world.Block) {
	for _, pl := range registry {
		if pl.OnBlockPlace != nil {
			pl.OnBlockPlace(ctx, h.p, pos, b)
		}
	}
}
func (h *playerHandler) HandleBlockPick(ctx *player.Context, pos cube.Pos, b world.Block) {
	for _, pl := range registry {
		if pl.OnBlockPick != nil {
			pl.OnBlockPick(ctx, h.p, pos, b)
		}
	}
}
func (h *playerHandler) HandleItemUse(ctx *player.Context) {
	for _, pl := range registry {
		if pl.OnItemUse != nil {
			pl.OnItemUse(ctx, h.p)
		}
	}
}
func (h *playerHandler) HandleItemUseOnBlock(ctx *player.Context, pos cube.Pos, face cube.Face, clickPos mgl64.Vec3) {
	for _, pl := range registry {
		if pl.OnItemUseOnBlock != nil {
			pl.OnItemUseOnBlock(ctx, h.p, pos, face, clickPos)
		}
	}
}
func (h *playerHandler) HandleItemUseOnEntity(ctx *player.Context, e world.Entity) {
	for _, pl := range registry {
		if pl.OnItemUseOnEntity != nil {
			pl.OnItemUseOnEntity(ctx, h.p, e)
		}
	}
}
func (h *playerHandler) HandleItemRelease(ctx *player.Context, i item.Stack, dur time.Duration) {
	for _, pl := range registry {
		if pl.OnItemRelease != nil {
			pl.OnItemRelease(ctx, h.p, i, dur)
		}
	}
}
func (h *playerHandler) HandleItemConsume(ctx *player.Context, i item.Stack) {
	for _, pl := range registry {
		if pl.OnItemConsume != nil {
			pl.OnItemConsume(ctx, h.p, i)
		}
	}
}
func (h *playerHandler) HandleAttackEntity(ctx *player.Context, e world.Entity, force, height *float64, critical *bool) {
	for _, pl := range registry {
		if pl.OnAttackEntity != nil {
			pl.OnAttackEntity(ctx, h.p, e, force, height, critical)
		}
	}
}
func (h *playerHandler) HandleExperienceGain(ctx *player.Context, amount *int) {
	for _, pl := range registry {
		if pl.OnExperienceGain != nil {
			pl.OnExperienceGain(ctx, h.p, amount)
		}
	}
}
func (h *playerHandler) HandlePunchAir(ctx *player.Context) {
	for _, pl := range registry {
		if pl.OnPunchAir != nil {
			pl.OnPunchAir(ctx, h.p)
		}
	}
}
func (h *playerHandler) HandleSignEdit(ctx *player.Context, pos cube.Pos, frontSide bool, oldText, newText string) {
	for _, pl := range registry {
		if pl.OnSignEdit != nil {
			pl.OnSignEdit(ctx, h.p, pos, frontSide, oldText, newText)
		}
	}
}
func (h *playerHandler) HandleSleep(ctx *player.Context, sendReminder *bool) {
	for _, pl := range registry {
		if pl.OnSleep != nil {
			pl.OnSleep(ctx, h.p, sendReminder)
		}
	}
}
func (h *playerHandler) HandleLecternPageTurn(ctx *player.Context, pos cube.Pos, oldPage int, newPage *int) {
	for _, pl := range registry {
		if pl.OnLecternPageTurn != nil {
			pl.OnLecternPageTurn(ctx, h.p, pos, oldPage, newPage)
		}
	}
}
func (h *playerHandler) HandleItemDamage(ctx *player.Context, i item.Stack, damage *int) {
	for _, pl := range registry {
		if pl.OnItemDamage != nil {
			pl.OnItemDamage(ctx, h.p, i, damage)
		}
	}
}
func (h *playerHandler) HandleItemPickup(ctx *player.Context, i *item.Stack) {
	for _, pl := range registry {
		if pl.OnItemPickup != nil {
			pl.OnItemPickup(ctx, h.p, i)
		}
	}
}
func (h *playerHandler) HandleHeldSlotChange(ctx *player.Context, from, to int) {
	for _, pl := range registry {
		if pl.OnHeldSlotChange != nil {
			pl.OnHeldSlotChange(ctx, h.p, from, to)
		}
	}
}
func (h *playerHandler) HandleItemDrop(ctx *player.Context, s item.Stack) {
	for _, pl := range registry {
		if pl.OnItemDrop != nil {
			pl.OnItemDrop(ctx, h.p, s)
		}
	}
}
func (h *playerHandler) HandleTransfer(ctx *player.Context, addr *net.UDPAddr) {
	for _, pl := range registry {
		if pl.OnTransfer != nil {
			pl.OnTransfer(ctx, h.p, addr)
		}
	}
}
func (h *playerHandler) HandleCommandExecution(ctx *player.Context, command cmd.Command, args []string) {
	for _, pl := range registry {
		if pl.OnCommand != nil {
			pl.OnCommand(ctx, h.p, command, args)
		}
	}
}
func (h *playerHandler) HandleQuit(p *player.Player) {
	for _, pl := range registry {
		if pl.OnQuit != nil {
			pl.OnQuit(p)
		}
	}
}
func (h *playerHandler) HandleDiagnostics(p *player.Player, d session.Diagnostics) {
	for _, pl := range registry {
		if pl.OnDiagnostics != nil {
			pl.OnDiagnostics(p, d)
		}
	}
}

type worldHandler struct {
	world.NopHandler
}

func (worldHandler) HandleLiquidFlow(ctx *world.Context, from, into cube.Pos, liquid world.Liquid, replaced world.Block) {
	for _, pl := range registry {
		if pl.OnLiquidFlow != nil {
			pl.OnLiquidFlow(ctx, from, into, liquid, replaced)
		}
	}
}
func (worldHandler) HandleLiquidDecay(ctx *world.Context, pos cube.Pos, before, after world.Liquid) {
	for _, pl := range registry {
		if pl.OnLiquidDecay != nil {
			pl.OnLiquidDecay(ctx, pos, before, after)
		}
	}
}
func (worldHandler) HandleLiquidHarden(ctx *world.Context, hardenedPos cube.Pos, liquidHardened, otherLiquid, newBlock world.Block) {
	for _, pl := range registry {
		if pl.OnLiquidHarden != nil {
			pl.OnLiquidHarden(ctx, hardenedPos, liquidHardened, otherLiquid, newBlock)
		}
	}
}
func (worldHandler) HandleSound(ctx *world.Context, s world.Sound, pos mgl64.Vec3) {
	for _, pl := range registry {
		if pl.OnSound != nil {
			pl.OnSound(ctx, s, pos)
		}
	}
}
func (worldHandler) HandleFireSpread(ctx *world.Context, from, to cube.Pos) {
	for _, pl := range registry {
		if pl.OnFireSpread != nil {
			pl.OnFireSpread(ctx, from, to)
		}
	}
}
func (worldHandler) HandleBlockBurn(ctx *world.Context, pos cube.Pos) {
	for _, pl := range registry {
		if pl.OnBlockBurn != nil {
			pl.OnBlockBurn(ctx, pos)
		}
	}
}
func (worldHandler) HandleCropTrample(ctx *world.Context, pos cube.Pos) {
	for _, pl := range registry {
		if pl.OnCropTrample != nil {
			pl.OnCropTrample(ctx, pos)
		}
	}
}
func (worldHandler) HandleLeavesDecay(ctx *world.Context, pos cube.Pos) {
	for _, pl := range registry {
		if pl.OnLeavesDecay != nil {
			pl.OnLeavesDecay(ctx, pos)
		}
	}
}
func (worldHandler) HandleEntitySpawn(tx *world.Tx, e world.Entity) {
	for _, pl := range registry {
		if pl.OnEntitySpawn != nil {
			pl.OnEntitySpawn(tx, e)
		}
	}
}
func (worldHandler) HandleEntityDespawn(tx *world.Tx, e world.Entity) {
	for _, pl := range registry {
		if pl.OnEntityDespawn != nil {
			pl.OnEntityDespawn(tx, e)
		}
	}
}
func (worldHandler) HandleExplosion(ctx *world.Context, position mgl64.Vec3, entities *[]world.Entity, blocks *[]cube.Pos, itemDropChance *float64, spawnFire *bool) {
	for _, pl := range registry {
		if pl.OnExplosion != nil {
			pl.OnExplosion(ctx, position, entities, blocks, itemDropChance, spawnFire)
		}
	}
}
func (worldHandler) HandleClose(tx *world.Tx) {
	for _, pl := range registry {
		if pl.OnWorldClose != nil {
			pl.OnWorldClose(tx)
		}
	}
}

type inventoryHandler struct {
	inventory.NopHandler
}

func (inventoryHandler) HandleTake(ctx *inventory.Context, slot int, it item.Stack) {
	for _, pl := range registry {
		if pl.OnInventoryTake != nil {
			pl.OnInventoryTake(ctx, slot, it)
		}
	}
}
func (inventoryHandler) HandlePlace(ctx *inventory.Context, slot int, it item.Stack) {
	for _, pl := range registry {
		if pl.OnInventoryPlace != nil {
			pl.OnInventoryPlace(ctx, slot, it)
		}
	}
}
func (inventoryHandler) HandleDrop(ctx *inventory.Context, slot int, it item.Stack) {
	for _, pl := range registry {
		if pl.OnInventoryDrop != nil {
			pl.OnInventoryDrop(ctx, slot, it)
		}
	}
}
