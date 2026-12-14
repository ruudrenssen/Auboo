---
status: proposed
---
# Players pair with a code confirmed in the web service, never with a password

Most Players (ESP devices, e-paper screens) have no keyboard, so a Player never asks for a username or password. Instead it shows a short code or QR code, the Listener confirms it in the web service while logged in, and the Player receives its own credential, following the OAuth "device authorization grant" (RFC 8628) pattern used by TV apps. Each Paired Player is listed on the Listener's account and can be Unpaired, which cancels only that Player's access. A Player without a screen pairs by starting Pairing in the web service and pressing a button on the Player.
