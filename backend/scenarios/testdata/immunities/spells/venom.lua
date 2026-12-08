local spell = {}

spell.name = "Venom"
spell.description = "Poisons and debuffs the target."
spell.required_skill = world.Skill.EVOCATION

spell.mana_cost = 4
spell.cast_time = world.SPELL_CAST_TIME_INSTANT
spell.target_type = world.TargetType.ENEMY

function spell.on_cast(caster, target)
    world.mob_add_condition(target, "Poison", 10)
    world.mob_add_condition(target, "Debuff", 10)
end

return spell
