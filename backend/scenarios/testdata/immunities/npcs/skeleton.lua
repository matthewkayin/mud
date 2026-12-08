local npc = {}

npc.name = "Skeleton"
npc.description = "A skeleton for testing condition immunities."

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.ACCURACY] = 100,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

-- Poison is last, so a parser that drops the last entry fails the tests
npc.immunities = { "Debuff", "Poison" }

return npc
