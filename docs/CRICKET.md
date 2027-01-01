# Cricket: voice requests to a battlefield controller

`cricket` is a second, separate program in this fork. It listens on the radio for calls to an airborne battlefield controller and hands them to a script in the running mission. It never talks: the mission answers with its own voice. At most it plays gunfire behind that voice, when the mission asks for it. SkyEye itself is not changed by it, and both can run on one computer.

## What pilots can say

Start with the controller's callsign, then your own: "Cricket, Hitman one one, ..."

| Call | Meaning |
| --- | --- |
| request tasking | a new task, the best one for the aircraft |
| request strike / SEAD / close air support / convoy / air patrol / supplies tasking | a new task of that kind |
| say tasking | the current task again |
| cancel tasking | give the current task back |
| say nearest target | the nearest enemy target, with bearing and range |
| request jamming support (for the ...) | a jammer aircraft, for the nearest sector or the one named |
| request smoke | smoke on the nearest enemy vehicles |
| radio check | |
| say again | the last answer again |

## Forward air controllers

With `fac-frequencies` set, `cricket` also understands calls to the forward air controllers (FACs) of the mission. On the controller's frequency, a pilot asks for one: "Cricket, Hitman one one, request nine-line" or "checking in for TIC". On a FAC's own frequency the FAC's name can be left out. Elsewhere the call must start with it, for example "Boxer, Hitman one one, in from the south".

| Call | `kind` |
| --- | --- |
| request nine-line (to the controller) | `request` |
| checking in | `checkin` |
| ready for nine-line, ready for five-line, next target | `ready` |
| say again nine-line, say again line 6 | `again` |
| good copy, engaging, or a readback | `copy` |
| IP inbound | `ip` |
| in from the north, in from the battle position | `in` |
| off | `off` |
| tally, contact | `tally` |
| no joy | `nojoy` |
| request smoke | `smoke` |
| say again SALTA | `salta` |
| say again | `last` |
| abort, off dry | `abort` |
| checking out, bingo, Winchester | `checkout` |
| radio check | `radio_check` |
| anything else that starts with a controller's name | `unknown` |

These requests have `request=fac`. On a FAC's frequency, a text that is not understood and has no controller's name in it is left alone, because pilots may talk to each other.

### Gunfire

The mission can ask for the sound of a firefight behind a FAC's voice. It writes `gunfire-<anything>.txt` in `link-folder`, with the lines `at` (Unix time), `seconds` and `frequencies` (such as `267.000AM,31.000FM`), and ends the last line with a line break. `cricket` removes the file, joins SRS as `gunfire-client-name`, plays the noise quietly on those of the frequencies it listens to, and leaves SRS again. Orders older than 15 seconds are dropped.

## How it works

1. It connects to SRS as an external AWACS client that is muted. Clients in `ignored-client-names` are not heard, so the mission's own voice on the same frequencies does not block or trigger it.
2. Whisper turns each transmission into text. It is told the callsign in the name of the player who is talking, so that it is understood with an accent.
3. `pkg/battlefield` finds the request in the text. A misheard callsign is replaced with the one in the player's name.
4. The request goes to `link-folder` as a small text file with `key=value` lines: `at`, `player` (the SRS client name), `unit` (the aircraft's ID in SRS), `callsign`, `request`, `kind`, `args` and `freq` (the frequency in MHz).
5. The mission script reads and deletes the file. It decides who the player is and what they may have.

The mission script writes `mission.txt` in the same folder every few seconds. If that file is missing or old, no requests are written.

## Settings

Run `cricket --config-file cricket.yaml`. `whisper-model` and `link-folder` are required. `cricket --help` lists the rest. The names in `fac-callsigns` and the gunfire client are ignored like those in `ignored-client-names`. Build it with `make cricket`, or `make cricket GGML_VULKAN=1` for the graphics card.
