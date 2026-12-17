local infusion = {}

infusion.name = "Antivenom"
infusion.compatible_with = { world.ItemKind.SWORD_1H }
infusion.effects = {
    {
        type = world.InfusionEffectType.GRANT_IMMUNITY,
        condition = "Poison",
    },
}

return infusion
