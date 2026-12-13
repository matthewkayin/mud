local recipe = {}

recipe.name = "Iron Sword"
recipe.required_skill = world.Skill.ALCHEMY
recipe.materials = {
    { item = "Iron Ingot", amount = 2 },
}
recipe.outputs = {
    { item = "Iron Sword", amount = 1 },
}

return recipe
