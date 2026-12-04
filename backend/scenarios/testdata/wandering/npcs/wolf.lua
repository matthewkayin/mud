local npc = {}

npc.name = "Wolf"
npc.description = "A gray wolf that roams its territory."

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 30,
    [world.Stat.ACCURACY] = 100,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

return npc
