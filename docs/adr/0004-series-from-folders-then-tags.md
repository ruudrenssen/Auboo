---
status: accepted
---
# Folder layout decides Series first, tags are the fallback

A folder of sub-folders can mean one Audiobook split into discs (`Dune/Disc 1/`) or a Series of separate Audiobooks (`Discworld/Guards! Guards!/`). We decided that sub-folders named like a disc or part ("Disc 1", "CD 2", "Part 3") are Disc Folders that merge into one Audiobook, and any other sub-folder is its own Audiobook with the parent folder as its Series. When the folders don't show a Series, the Series comes from the Audiobook's tags. Authors are never a folder level, because an Audiobook can have several.

## Considered Options

- **Tags only**: folders never create a Series. Rejected because many home libraries are organised by folder and have incomplete tags.
