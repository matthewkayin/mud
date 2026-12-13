local spell = {}

spell.name = "Purify"
spell.description = "Cures all conditions"
spell.required_skill = world.Skill.RITUALS

spell.mana_cost = 4
spell.cast_time = world.SPELL_CAST_TIME_INSTANT
spell.target_type = world.TargetType.ALLY

function spell.on_cast(caster, target)
    world.mob_remove_conditions_of_kind(target, world.ConditionKind.AILMENT)
end

return spell
