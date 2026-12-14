---
status: accepted
---
# Separate service and web player, joined by one REST API

The service (back end) and the web player (front end) are two containers in one Docker Compose setup, and the web player only talks to the service through the same REST API that the Apps and Devices will use. We chose this over a single app that renders pages on the server, so every Player is a first-class client of one contract and the web player cannot rely on shortcuts the other Players don't have.
