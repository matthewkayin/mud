local spell = {}

spell.name = "Mend"
spell.description = "Mends the target."
spell.required_skill = world.Skill.LIFE_MAGIC
spell.required_level = 2

spell.mana_cost = 0
spell.cast_time = world.SPELL_CAST_TIME_INSTANT
spell.target_type = world.TargetType.ALLY

function spell.on_cast(caster, target)
    local room = world.mob_get_room(caster)
    world.message_room(room, string.format("<y>%s</y> is mended.", world.mob_get_name(target)))
end

return spell
