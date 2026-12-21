local npc = {}

npc.name = "Ghoul"
npc.description = "A hostile summon that attacks anyone it sees."

-- Enough health that the tests never kill it, and weak enough that it never kills the player. It acts before anyone
-- else in the room
npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.DAMAGE] = 1,
    [world.Stat.INITIATIVE] = 100,
}
npc.starting_disposition = world.NpcDisposition.HOSTILE

return npc
