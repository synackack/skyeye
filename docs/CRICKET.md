# Cricket: voice requests to a battlefield controller

`cricket` is a second, separate program in this fork. It listens on the radio for calls to an airborne battlefield controller and hands them to a script in the running mission. It never talks: the mission answers with its own voice. SkyEye itself is not changed by it, and both can run on one computer.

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

## How it works

1. It connects to SRS as an external AWACS client that is muted. Clients in `ignored-client-names` are not heard, so the mission's own voice on the same frequencies does not block or trigger it.
2. Whisper turns each transmission into text.
3. `pkg/battlefield` finds the request in the text.
4. The request goes to `link-folder` as a small text file with `key=value` lines: `at`, `player` (the SRS client name), `unit` (the aircraft's ID in SRS), `callsign`, `request`, `kind` and `args`.
5. The mission script reads and deletes the file. It decides who the player is and what they may have.

The mission script writes `mission.txt` in the same folder every few seconds. If that file is missing or old, no requests are written.

## Settings

Run `cricket --config-file cricket.yaml`. `whisper-model` and `link-folder` are required. `cricket --help` lists the rest. Build it with `make cricket`, or `make cricket GGML_VULKAN=1` for the graphics card.
