local item = {}

item.name = "Healing Salve"
item.description = "A soothing salve."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
end

return item
