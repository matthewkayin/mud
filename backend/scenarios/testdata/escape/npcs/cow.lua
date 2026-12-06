local npc = {}

npc.name = "Cow"
npc.description = "A calm cow that doesn't care about you."

npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

return npc
