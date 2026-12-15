---
status: accepted
---
# The first Admin is created on a first-run setup page

While no Listener exists, the Web Player shows only a Setup page that asks for a name and password, and the Listener created there is the Admin. After that the page is gone for good. An existing install shows Setup right after the update that adds Listeners. A forgotten password is reset from the host with `docker compose exec service auboo reset-password <name>`, so nobody needs a recovery email. This is how Jellyfin and Home Assistant start, and it fits a service that lives on the home network.

## Considered Options

- **Setup page that asks for a one-time code from the container log**: safer when the port is reachable from outside before Setup is done, but adds a trip to `docker compose logs` for every new install.
- **Admin name and password in Compose environment variables**: simple, but leaves a password in a file.
