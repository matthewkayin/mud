local condition = {}

condition.name = "Poison"
condition.kind = world.ConditionKind.AILMENT
condition.start_message = "<mob> has been poisoned!"
condition.extend_message = "Even more poison seeps into <mob>'s veins!"
condition.end_message = "<mob> is no longer poisoned."

condition.effects = {
    {
        type = world.ConditionEffectType.DAMAGE_OVER_TIME,
        amount = 1,
        rate = 3,
    }
}

return condition
