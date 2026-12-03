local npc = {}

npc.name = "Brown Cow"
npc.description = "How now?"

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 10,
    [world.Stat.DAMAGE] = 2,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

npc.loot = {
    {
        item = "Leather",
        amount = 1,
        drop_chance_percent = 100,
    }
}

function npc.init(self)
    return {
        moo_timer = world.time_seconds(15)
    }
end

function npc.update(self, instance)
    if world.npc_has_threats(self) then
        return
    end

    instance.moo_timer = instance.moo_timer - 1
    if instance.moo_timer < 0 then
        local room = world.mob_get_room(self)
        local message = math.random(2)
        if message == 1 then
            world.message_room(room, "The happy cow chews some grass.")
        else
            world.message_room(room, "The cow makes a mooing sound.")
        end

        instance.moo_timer = world.time_seconds(15)
    end
end

npc.dialog = {
    hail = {
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "Welcome, traveler! Ask me about ale or rumors.")
        end,
    },
    default = {
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "I don't know anything about that.")
        end,
    },
    ale = {
        aliases = { "beer", "drink" },
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "Our ale is the finest in town.")
        end,
    },
    rumors = {
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "They say the guard knows a secret.")
        end,
    },
}

return npc
