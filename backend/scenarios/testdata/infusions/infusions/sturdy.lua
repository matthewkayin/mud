local infusion = {}

infusion.name = "Sturdy"
infusion.compatible_with = { world.ItemKind.LIGHT_ARMOR }
infusion.effects = {
    {
        type = world.InfusionEffectType.STAT_CHANGE,
        stats = {
            [world.Stat.RESISTANCE] = 3,
        },
    },
}

return infusion
