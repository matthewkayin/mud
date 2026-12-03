local condition = {}

condition.name = "Debuff"
condition.kind = world.ConditionKind.AILMENT
condition.start_message = "<mob> received a Debuff!"
condition.extend_message = "<mob>'s Debuff was extended!"
condition.end_message = "<mob>'s Debuff expired."

condition.effects = {
    {
        type = world.ConditionEffectType.STAT_CHANGE,
        stats = {
            [world.Stat.MAGIC_DAMAGE] = -4
        },
    }
}

return condition
