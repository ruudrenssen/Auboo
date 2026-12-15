---
status: accepted
---
# Apps and Devices pair with a code confirmed in the Web Player, never with a password

Apps and especially Devices (ESP boards, e-paper screens) should not need a keyboard, so an App or Device never asks for a username or password. Instead it shows a short code or QR code, the Listener confirms it in the Web Player while logged in, and the App or Device receives its own credential, following the OAuth "device authorization grant" (RFC 8628) pattern used by TV apps. Each Paired Player is listed on the Listener's account and can be Unpaired, which cancels only its access. A Device without a screen pairs by starting Pairing in the Web Player and pressing a button on the Device.

Devices without a screen pair from the list of Players waiting nearby, as decided in ADR 0007.
