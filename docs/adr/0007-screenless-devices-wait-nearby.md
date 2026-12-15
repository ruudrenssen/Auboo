---
status: accepted
---
# Devices without a screen pair from a list of Players waiting nearby

This refines ADR 0003 for Devices that can't show a Pairing Code. Holding the Device's button starts Pairing on it: the Device finds the service on the home network by mDNS (`_auboo._tcp`) and sends a Pairing request with its name, such as "Auboo e-paper 3F2A". The Web Player's Pair page lists these waiting requests from the last 5 minutes, and the Listener taps Pair on the right one, after which the Device gets its token as in ADR 0003. The order of the two steps doesn't matter, and the Device blinks while it waits. Setting up the Device's Wi-Fi is part of its firmware, not of Pairing.

## Considered Options

- **A Pairing Code printed on a sticker on the Device**, typed into the Web Player: no timing, but every Device needs a sticker and the Listener has to type.
