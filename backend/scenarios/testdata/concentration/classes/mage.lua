local class = {}

class.name = "Mage"
class.description = "Likes to blast stuff"

class.attributes = {
    [world.Attribute.STR] = 4,
    [world.Attribute.VIT] = 8,
    [world.Attribute.AGI] = 4,
    [world.Attribute.INT] = 10,
    [world.Attribute.FTH] = 6,
    [world.Attribute.LCK] = 6,
}

class.skills = {
    world.Skill.EVOCATION,
}

return class
