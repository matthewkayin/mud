local condition = {}

condition.name = "Warded"
condition.kind = world.ConditionKind.BOON
condition.start_message = "<mob> is warded against poison!"
condition.extend_message = "<mob>'s ward was extended!"
condition.end_message = "<mob>'s ward fades."

condition.effects = {
    {
        type = world.ConditionEffectType.GRANT_IMMUNITY,
        condition = "Poison",
    }
}

return condition
