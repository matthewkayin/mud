local npc = {}

npc.name = "Merchant"
npc.description = "A merchant behind a stall of goods."

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 15,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

npc.wares = { "Health Potion", "Iron Sword", "Anvil" }

return npc
