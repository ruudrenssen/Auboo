---
status: accepted
---
# The Admin decides which Listeners may import

Playlist Import uses disk space and changes Libraries that other Listeners see, so it is opt-in per Listener. The Listeners page gets a "May import playlists" tick next to Library Access, off for new Listeners. Admins can always import. A Listener without it doesn't see the Import page, and the API answers 404, like any other thing the Listener may not see. An Importer can only import into Libraries they have Library Access to (ADR 0008), and sees the imports they started; the Admin sees all of them.

## Considered Options

- **Admins only**: simplest, but every family member's request goes through the Admin.
- **Every Listener**: no setting at all, but anyone with an account could fill the disk or add to a shared Library.
