local recipe = {}

recipe.name = "Greater Salve"
recipe.required_skill = world.Skill.ALCHEMY
recipe.required_level = 2
recipe.materials = {
    { item = "Herb", amount = 4 },
}
recipe.outputs = {
    { item = "Healing Salve", amount = 1 },
}

return recipe
