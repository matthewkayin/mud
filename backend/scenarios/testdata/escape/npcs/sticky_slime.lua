local npc = {}

npc.name = "Sticky Slime"
npc.description = "A slime that clings to anything that comes near."

-- Enough health that the tests never kill it, and weak enough that it never kills the player
npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.DAMAGE] = 1,
}
npc.stickiness = 100
npc.starting_disposition = world.NpcDisposition.HOSTILE

return npc
