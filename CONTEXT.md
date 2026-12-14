# Auboo

Auboo is a self-hosted audiobook service on the home network. It turns a folder of audio files into a Library that Listeners can stream or download on any Player, from a browser to a small ESP device.

## Library

**Library**:
The full collection of Audiobooks that the service knows about, built from the Library Folder.
_Avoid_: Collection, catalog, media

**Library Folder**:
The folder on the host that holds the audio files. It is the source of truth: an Audiobook exists because its files are there.
_Avoid_: Media folder, root, share

**Audiobook**:
One listenable work, such as a single novel, made of one or more Tracks. A sub-folder of audio files, or a single audio file such as an M4B, is one Audiobook.
_Avoid_: Book (in code and docs; fine in conversation), title, item, album

**Track**:
One audio file that is part of an Audiobook, played in a fixed order.
_Avoid_: File, part, episode, song

**Chapter**:
A named position in an Audiobook that a Listener can jump to. Chapters come from the file's own chapter marks when present; otherwise each Track is one Chapter.
_Avoid_: Section, marker, bookmark

**Cover**:
The image that represents an Audiobook.
_Avoid_: Artwork, thumbnail, poster

**Scan**:
Reading the Library Folder to add, update or remove Audiobooks so the Library matches the files.
_Avoid_: Import, sync, index

## Listening

**Stream**:
Playing an Audiobook over the network while it is being fetched, with the ability to seek.
_Avoid_: Play (for the network action), cast

**Download**:
Copying an Audiobook, or one Track, to a Player to listen without the service.
_Avoid_: Export, save, offline copy

**Player**:
Anything a Listener uses to listen: the web player, a phone app, a PWA, or an ESP device.
_Avoid_: Client, device (for the general idea), app

## People and access (after milestone 1)

**Listener**:
A person with an account on the service. Listeners are created in the web service.
_Avoid_: User (in docs), account, member

**Paired Player**:
A Player that a Listener has linked to their account without typing a password on the Player. A Listener can see and remove their Paired Players.
_Avoid_: Registered device, logged-in device

**Pairing**:
Linking a Player to a Listener by confirming a short code or QR code, shown on the Player, in the web service.
_Avoid_: Login, sign-in, registration

**Unpairing**:
Removing a Paired Player from a Listener so it loses access.
_Avoid_: Logout, revoke (in user-facing text)

## Acquisition (after milestone 1)

**Playlist Import**:
Turning a YouTube playlist, given by its URL, into an Audiobook in the Library Folder.
_Avoid_: YouTube download, rip, conversion
