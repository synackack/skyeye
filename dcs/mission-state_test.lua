-- Tests mission-state.lua with a fake DCS: lua5.1 dcs/mission-state_test.lua dcs/mission-state.lua /tmp/state.json
local script, out = arg[1], arg[2]
local handler, tick, T = nil, nil, 0
env = {info=function() end, warning=function(s) error(s) end, error=function(s) error(s) end}
timer = {getTime=function() return T end, scheduleFunction=function(f,a,t) tick={f,a,t} end}
world = {event={S_EVENT_TAKEOFF=3,S_EVENT_BIRTH=15,S_EVENT_RUNWAY_TAKEOFF=54,S_EVENT_LAND=4}, addEventHandler=function(h) handler=h end}
Airbase = {Category={AIRDROME=0,HELIPAD=1,SHIP=2}}
coord = {LOtoLL=function(p) return 50+p.x/111000, 7+p.z/70000, 0 end}
local function base(name,cat,side,x,z,disp) local b={side=side,ok=true,p={x=x,y=0,z=z}}
 function b:getName() return name end function b:getCoalition() return self.side end function b:isExist() return self.ok end
 function b:getPoint() return self.p end function b:getDesc() return {category=cat,displayName=disp or name} end return b end
local ram, hahn = base('Ramstein',0,2,0,0), base('Hahn',0,2,60000,0)
local cv, farp = base('Naval-1',2,2,500000,0,'CVN-71 Theodore Roosevelt'), base('FARP "X"\\',1,2,30000,0)
function ram:getRunways() return {{length=1800.5},{length=2284.9}} end
local pad = base('H FRG 04',0,2,90000,0); function pad:getRunways() return {} end
local ike = base('CVN-69 Dwight D. Eisenhower',2,2,600000,0,'CVN-71 Theodore Roosevelt')
local bad = {getName=function() error('gone') end}
world.getAirbases=function() return {ram,hahn,cv,farp,pad,ike,bad} end
local function pilot(name,side,x,z) return {getPlayerName=function() return name end,getCoalition=function() return side end,getPoint=function() return {x=x,y=0,z=z} end} end
local function run() T=T+10; local n=tick[1](tick[2],T); assert(n and n>T) local f=assert(io.open(out)); local s=f:read('*a'); f:close(); return s end
local function has(s,w) assert(s:find(w,1,true), w..' not in '..s) end
local function hasnt(s,w) assert(not s:find(w,1,true), w..' in '..s) end
assert(loadfile(script))(out); local first=handler
assert(loadfile(script))(out); assert(handler==first, 'second load must do nothing')
local s=run(); has(s,'"version":1'); has(s,'"players":[]'); has(s,'"name":"CVN-71 Theodore Roosevelt","kind":"ship"')
has(s,'"lon":7.000000,"runway":2284}'); has(s,'"name":"H FRG 04","kind":"airfield","side":2,"lat":50.810811,"lon":7.000000,"runway":0}')
has(s,'"name":"Hahn","kind":"airfield","side":2,"lat":50.540541,"lon":7.000000}') -- no answer from DCS
has(s,'"name":"CVN-69 Dwight D. Eisenhower","kind":"ship"')
local function ev(id,u,place) handler:onEvent({id=id,initiator=u,place=place}) end
ev(15,pilot('Eagle 1-1 | Doggo',2,0,0)); s=run(); has(s,'"players":[]')
ev(3,pilot('Eagle 1-1 | Doggo',2,0,0),ram); s=run(); has(s,'{"name":"Eagle 1-1 | Doggo","home":{"name":"Ramstein","kind":"airfield"')
ev(3,pilot('Uzi 1-1',2,500100,50)); s=run(); has(s,'"name":"Uzi 1-1","home":{"name":"CVN-71')     -- no place: nearest base
cv.p.x=520000; local s2=run(); assert(s2~=s,'ships move')
ev(3,pilot('Eagle 1-1 | Doggo',2,200000,0)); s=run(); has(s,'"name":"Eagle 1-1 | Doggo","home":{"name":"Ramstein"') -- out of a field: home stays
hasnt(s,'"lost":true'); ram.side=1; has(run(),'"lost":true'); ram.side=2; cv.ok=false; has(run(),'"lost":true')
ev(15,pilot('Eagle 1-1 | Doggo',2,0,0)); hasnt(run(),'Doggo')
handler:onEvent({id=3}); handler:onEvent({id=3,initiator={}}); handler:onEvent({id=3,initiator={getPlayerName=function() end}}); run()
print('lua ok')
