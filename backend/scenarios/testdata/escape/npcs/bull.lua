local npc = {}

npc.name = "Bull"
npc.description = "A calm bull, until someone hits it."

-- Enough health that the tests never kill it, and weak enough that it never kills the player. The high initiative makes
-- it take its turn before the player in each update
npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.DAMAGE] = 1,
    [world.Stat.INITIATIVE] = 100,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

return npc
