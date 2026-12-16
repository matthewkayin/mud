local npc = {}

npc.name = "Dummy"
npc.description = "A sturdy straw dummy for testing infused weapons. It doesn't fight back."

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

return npc
