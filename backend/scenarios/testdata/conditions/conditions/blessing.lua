local condition = {}

condition.name = "Blessing of Might"
condition.kind = world.ConditionKind.BOON
condition.start_message = "<mob> received a Blessing of Might!"
condition.extend_message = "<mob>'s Blessing of Might was extended!"
condition.end_message = "<mob>'s Blessing of Might expired."

condition.effects = {
    {
        type = world.ConditionEffectType.STAT_CHANGE,
        stats = {
            [world.Stat.MAGIC_DAMAGE] = 4
        },
    }
}

return condition
