local spell = {}

spell.name = "Bless"
spell.description = "Gives the target a Blessing of Might"
spell.required_skill = world.Skill.RITUALS

spell.mana_cost = 4
spell.cast_time = world.SPELL_CAST_TIME_INSTANT
spell.target_type = world.TargetType.ALLY

function spell.on_cast(caster, target)
    world.mob_add_condition(target, "Blessing of Might", 100)
end

return spell
