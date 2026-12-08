local npc = {}

npc.name = "Rat"
npc.description = "A rat for testing condition immunities."

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.ACCURACY] = 100,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

return npc
