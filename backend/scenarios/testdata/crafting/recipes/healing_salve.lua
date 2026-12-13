local recipe = {}

recipe.name = "Healing Salve"
recipe.required_skill = world.Skill.ALCHEMY
recipe.materials = {
    { item = "Herb", amount = 2 },
    { item = "Water Flask", amount = 1 },
}
recipe.outputs = {
    { item = "Healing Salve", amount = 2 },
}

return recipe
