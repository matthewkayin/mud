local item = {}

item.name = "Potion"
item.description = "A small vial of something harmless."
item.kind = world.ItemKind.CONSUMABLE
item.price = 5
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
end

return item
