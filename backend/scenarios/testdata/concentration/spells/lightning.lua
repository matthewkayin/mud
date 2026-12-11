local spell = {}

spell.name = "Lightning"
spell.description = "Charges up, then strikes the target with lightning."
spell.required_skill = world.Skill.EVOCATION

spell.mana_cost = 4
spell.cast_time = 3
spell.target_type = world.TargetType.ENEMY

function spell.on_cast(caster, target)
	local damage = world.mob_magic_damage(caster, target, 20)

	local room = world.mob_get_room(caster)
	local target_name = world.mob_get_name(target)

	world.message_room(room, string.format("Lightning struck <y>%s</y> for <r>%d damage</r>.", target_name, damage))
end

return spell
