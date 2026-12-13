local npc = {}

npc.name = "Pinata"
npc.description = "One hit breaks it."

-- Enough experience for level 2 (over 756) but not level 3 (over 952)
npc.experience_worth = 800

npc.stats = {
    [world.Stat.MAX_HEALTH] = 1,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

return npc
