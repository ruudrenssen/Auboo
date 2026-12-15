---
status: accepted
---
# Removing a Library only unlists it; adding one makes its folder

Admins add and remove Libraries on a new Libraries page. Rudy chose that **Remove unlists** the Library: Auboo forgets it, and the Scan skips its Library Folder from then on, but the folder and every book in it stay on disk. The service remembers unlisted Libraries by folder name, and lists them under "Removed Libraries", where the Admin can add one back. Since a Library's id comes from its folder name, adding it back gives the same id, so Library Access, positions and Continue listening come back with it.

**Add** creates an empty Library Folder with the given name (one folder name, not hidden, at most 100 characters). If an unlisted Library Folder with that name exists, Add lists it again instead. To create folders the service now mounts the audiobook folder writable, and needs it writable by user 1000, as metube already does (ADR 0008). The service only ever creates empty top-level folders; it never deletes or changes a file. With a read-only mount, Add answers with a message that says so, and adding back still works.

A Library can't be removed while it is being scanned, because the running Scan would store it again when it ends.

## Considered Options

- **Only remove empty Libraries** (delete the empty folder): nothing with books can be lost, but a Library with books can only go by moving files on the server.
- **Delete the folder and its books**: one click does it all, but it can't be undone, and the service would need to delete files.
