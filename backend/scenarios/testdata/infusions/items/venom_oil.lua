local item = {}

item.name = "Venom Oil"
item.description = "An oil that poisons whatever a blade cuts, for a couple of hits. Use it on a sword."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.ITEM

function item.validate_target(self, item_id)
    if not world.item_accepts_infusion(self, item_id, "Venom") then
        return "Venom Oil can only be used on a sword."
    end
end

function item.on_use(self, item_id)
    world.item_grant_infusion(self, item_id, "Venom", 2)
end

return item
