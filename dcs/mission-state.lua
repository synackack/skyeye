-- Writes facts that Tacview does not export to a file for SkyEye's PIGEONS and DIVERT requests (--mission-state-file):
-- where each player took off, and the airfields, helicopter bases and ships of each side.
--
-- Run it in the mission scripting environment. It needs io, os and lfs, so MissionScripting.lua must not remove them.
--   loadfile([[C:\path\mission-state.lua]])([[C:\path\mission-state.json]])
-- Without an argument, it writes Saved Games\DCS...\mission-state.json. Running it twice in one mission is harmless.

if SKYEYE_MISSION_STATE then return end
if not (io and os and (lfs or ...)) then
    env.warning('SkyEye mission state: io, os or lfs is not available, so nothing is written.')
    return
end

local PATH = ... or (lfs.writedir() .. 'mission-state.json')
local PERIOD = 10          -- seconds between writes
local NEAR = 5000          -- meters from a base within which a takeoff counts as a takeoff from it

local M = { homes = {} }   -- player name -> { base, side, last known place }
SKYEYE_MISSION_STATE = M

local KINDS = {
    [Airbase.Category.AIRDROME] = 'airfield',
    [Airbase.Category.HELIPAD] = 'farp',
    [Airbase.Category.SHIP] = 'ship',
}

local function quote(s)
    return '"' .. tostring(s):gsub('[%c"\\]', function(c) return string.format('\\u%04x', c:byte()) end) .. '"'
end

-- The length of the longest runway in meters. Runways don't change, so each airfield is asked once. Some maps have helipads
-- that DCS calls airfields: they have no runway and get 0. If DCS gives no answer, nothing is written.
local lengths = {}
local function runway(base)
    local name = base:getName()
    if lengths[name] == nil then
        local ok, runways = pcall(base.getRunways, base)
        if not ok or type(runways) ~= 'table' then return nil end
        local longest = 0
        for _, r in pairs(runways) do longest = math.max(longest, r.length or 0) end
        lengths[name] = longest
    end
    return lengths[name]
end

-- A mission can give a ship the name of a sister ship, such as an Eisenhower of the Roosevelt's type. Names that the mission
-- editor makes up, such as "Naval-1-1", are not fit for the radio, so those ships go by their type.
local function shipName(base, desc)
    local name = base:getName()
    if not name or name == '' or name:find('^Naval') or name:find('^Ship') or name:find('%-%d+%-%d+$') or not name:find('%a%a%a') then
        return desc.displayName
    end
    return name
end

-- Everything below reads objects that can be destroyed at any time, so callers use pcall.
local function describe(base)
    local desc = base:getDesc()
    local kind = KINDS[desc.category]
    if not kind then return nil end
    local lat, lon = coord.LOtoLL(base:getPoint())
    local name = kind == 'ship' and shipName(base, desc) or base:getName()
    return { name = name, kind = kind, side = base:getCoalition(), lat = lat, lon = lon,
        runway = kind == 'airfield' and runway(base) or nil }
end

local function encode(place, lost)
    return string.format('{"name":%s,"kind":"%s","side":%d,"lat":%.6f,"lon":%.6f%s%s}',
        quote(place.name), place.kind, place.side, place.lat, place.lon,
        place.runway and string.format(',"runway":%d', math.floor(place.runway)) or '', lost and ',"lost":true' or '')
end

local function nearestBase(point, side)
    local best, bestDistance = nil, NEAR
    for _, base in pairs(world.getAirbases()) do
        pcall(function()
            local p = base:getPoint()
            local distance = math.sqrt((p.x - point.x) ^ 2 + (p.z - point.z) ^ 2)
            if base:getCoalition() == side and distance < bestDistance then
                best, bestDistance = base, distance
            end
        end)
    end
    return best
end

local function onTakeoff(unit, name, place)
    local side = unit:getCoalition()
    local base = place or nearestBase(unit:getPoint(), side)
    -- A takeoff from open country, such as a landing zone, does not change the home plate.
    if not base or base:getCoalition() ~= side then return end
    local description = describe(base)
    if description then
        M.homes[name] = { base = base, side = side, place = description }
    end
end

local handler = {}
function handler:onEvent(event)
    local e = world.event
    local isTakeoff = event.id == e.S_EVENT_TAKEOFF or (e.S_EVENT_RUNWAY_TAKEOFF and event.id == e.S_EVENT_RUNWAY_TAKEOFF)
    if not isTakeoff and event.id ~= e.S_EVENT_BIRTH then return end
    pcall(function()
        local name = event.initiator:getPlayerName()
        if not name then return end
        if isTakeoff then
            onTakeoff(event.initiator, name, event.place)
        else
            M.homes[name] = nil    -- a new aircraft has no home plate until it takes off
        end
    end)
end

local function write()
    local players, places = {}, {}
    for name, home in pairs(M.homes) do
        local isHeld = false
        pcall(function()
            if home.base:isExist() then
                home.place = describe(home.base) or home.place
                isHeld = home.base:getCoalition() == home.side
            end
        end)
        players[#players + 1] = string.format('{"name":%s,"home":%s}', quote(name), encode(home.place, not isHeld))
    end
    for _, base in pairs(world.getAirbases()) do
        pcall(function()
            local place = base:isExist() and describe(base)
            if place then places[#places + 1] = encode(place) end
        end)
    end

    local temporary = PATH .. '.tmp'
    local file = assert(io.open(temporary, 'w'))
    file:write('{"version":1,"players":[', table.concat(players, ','), '],\n"places":[', table.concat(places, ',\n'), ']}\n')
    file:close()
    os.remove(PATH)            -- on Windows, os.rename does not replace a file
    assert(os.rename(temporary, PATH))
end

local hasWarned = false
timer.scheduleFunction(function(_, time)
    local ok, err = pcall(write)
    if not ok and not hasWarned then
        hasWarned = true
        env.warning('SkyEye mission state: ' .. tostring(err))
    end
    return time + PERIOD
end, nil, timer.getTime() + 1)
world.addEventHandler(handler)
env.info('SkyEye mission state: writing ' .. PATH)
