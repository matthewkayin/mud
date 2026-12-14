local class = {}

class.name = "Guard"
class.description = "Likes to block stuff"

class.attributes = {
    [world.Attribute.STR] = 8,
    [world.Attribute.VIT] = 10,
    [world.Attribute.AGI] = 4,
    [world.Attribute.INT] = 4,
    [world.Attribute.FTH] = 6,
    [world.Attribute.LCK] = 6,
}

class.skills = {
    world.Skill.SHIELDS,
}

return class
