---
status: accepted
---
# The Web Player stays signed in with a long-lived session cookie

The Web Player has a keyboard, so a Listener signs in there with name and password. The service then sets an HttpOnly, SameSite cookie holding a random Session token, and stores only its hash in SQLite. A Session lasts 90 days and renews itself while in use. We chose a cookie because `<audio src>` and download links can't send an Authorization header, so streams and downloads work without putting a token in the URL. Each Session is listed next to the Listener's Paired Players and can be signed out from any other Player. Apps and Devices keep using their own bearer token (ADR 0003).

## Considered Options

- **Bearer token in `localStorage`**: one kind of credential for every Player, but stream and download URLs would have to carry the token, where it ends up in logs and history.
