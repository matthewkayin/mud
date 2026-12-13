local class = {}

class.name = "Alchemist"
class.description = "Likes to brew stuff"

class.attributes = {
    [world.Attribute.STR] = 10,
    [world.Attribute.VIT] = 8,
    [world.Attribute.AGI] = 4,
    [world.Attribute.INT] = 4,
    [world.Attribute.FTH] = 8,
    [world.Attribute.LCK] = 4,
}

class.skills = {
    world.Skill.ALCHEMY,
}

return class
