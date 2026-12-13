local npc = {}

npc.name = "Training Dummy"
npc.description = "A straw dummy for testing critical hits."

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

return npc
