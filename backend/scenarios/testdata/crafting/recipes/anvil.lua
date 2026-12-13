local recipe = {}

recipe.name = "Anvil"
recipe.required_skill = world.Skill.ALCHEMY
recipe.materials = {
    { item = "Iron Ingot", amount = 1 },
}
recipe.outputs = {
    { item = "Anvil", amount = 1 },
}

return recipe
