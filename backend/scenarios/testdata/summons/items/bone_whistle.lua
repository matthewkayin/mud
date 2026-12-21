local item = {}

item.name = "Bone Whistle"
item.description = "A whistle carved from bone. Blowing it summons a Skeleton for 5 updates."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.mob_summon(self, "skeleton", 5, world.NpcMovement.STATIONARY)
end

return item
