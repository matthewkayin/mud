local class = {}

class.name = "Ranger"
class.description = "Likes to shoot stuff from the shadows"

class.attributes = {
    [world.Attribute.STR] = 6,
    [world.Attribute.VIT] = 10,
    [world.Attribute.AGI] = 10,
    [world.Attribute.INT] = 4,
    [world.Attribute.FTH] = 4,
    [world.Attribute.LCK] = 6,
}

class.skills = {
    world.Skill.LIGHT_ARMOR,
    world.Skill.BOWS,
    world.Skill.SNEAK,
}

return class
