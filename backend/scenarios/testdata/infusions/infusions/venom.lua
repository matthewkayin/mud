local infusion = {}

infusion.name = "Venom"
infusion.compatible_with = { world.ItemKind.SWORD_1H }
infusion.effects = {
    {
        type = world.InfusionEffectType.APPLY_CONDITION,
        condition = "Poison",
        apply_duration = 10,
        apply_chance = 50,
    },
}

return infusion
