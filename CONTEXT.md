# Auboo

Auboo is a self-hosted audiobook service on the home network. It turns folders of audio files into Libraries that Listeners can stream or download on any Player, from a browser to a small ESP Device.

## Library

**Library**:
A named collection of Audiobooks built from one Library Folder. There can be several, and each Listener sees only the Libraries the Admin gave them access to.
_Avoid_: Collection, catalog, media

**Library Folder**:
One top-level folder of the audiobook folder given to the service, such as `Fiction/` or `Kids/`; each becomes one Library. It is the source of truth: an Audiobook exists because its files are there. An Admin can add a Library (Auboo creates its empty folder) or remove one, which only unlists it: the folder and its books stay on disk (ADR 0011).
_Avoid_: Media folder, root, share

**Audiobook**:
One listenable work, such as a single novel, made of one or more Tracks. A folder of audio files is one Audiobook, including any Disc Folders inside it; a single audio file such as an M4B is one too.
_Avoid_: Book (in code and docs; fine in conversation), title, item, album

**Disc Folder**:
A sub-folder inside an Audiobook named like a disc or part, such as "Disc 1", "CD 2" or "Part 3". It holds some of that Audiobook's Tracks and is never an Audiobook of its own.
_Avoid_: Volume, sub-book

**Series**:
An ordered group of Audiobooks that belong together, where each Audiobook has a position, such as Discworld #3. A folder whose sub-folders are Audiobooks (not Disc Folders) is a Series; otherwise a Series comes from the Audiobook's tags.
_Avoid_: Collection, saga, cycle

**Author**:
A person credited with writing an Audiobook. An Audiobook can have several Authors, and Authors are descriptive details, not a level of the Library.
_Avoid_: Writer, artist, creator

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
Anything a Listener uses to listen: the Web Player, an App or a Device.
_Avoid_: Client

**Web Player**:
The Player that runs in a browser, including when installed as a PWA.
_Avoid_: Website, front end (in user-facing text)

**App**:
A Player that runs on a phone or tablet, for iOS or Android.
_Avoid_: Mobile client, phone player

**Device**:
A dedicated piece of hardware that acts as a Player, such as an ESP-based e-paper reader.
_Avoid_: Gadget, hardware player, board, Player (when an ESP Device is meant)

## People and access (after milestone 1)

**Listener**:
A person with an account on the service. Listeners are created in the Web Player.
_Avoid_: User (in docs), account, member

**Admin**:
A Listener who manages Libraries, Listeners and Library Access.
_Avoid_: Owner, superuser, root

**Setup**:
Creating the first Admin on the Web Player's first-run page, while no Listener exists yet (ADR 0005).
_Avoid_: Onboarding, install, registration

**Session**:
A Web Player that a Listener signed in to with name and password. It lasts 90 days while in use and can be signed out from any Player (ADR 0006).
_Avoid_: Login (as a noun), cookie (in user-facing text)

**Library Access**:
The Admin's grant that lets a Listener see a Library.
_Avoid_: Permission, share, subscription

**Paired Player**:
An App or Device that a Listener has linked to their account without typing a password on it. A Listener sees their Paired Players and Sessions in one list and can remove any of them.
_Avoid_: Registered device, logged-in device

**Pairing**:
Linking an App or Device to a Listener by confirming it in the Web Player: by its Pairing Code or QR code, or, for a Device without a screen, by picking it from the Players waiting nearby (ADR 0003, ADR 0007).
_Avoid_: Login, sign-in, registration

**Pairing Code**:
The short code an App or Device shows while Pairing, which the Listener enters in the Web Player.
_Avoid_: PIN, user code, token

**Unpairing**:
Removing a Paired Player from a Listener so it loses access.
_Avoid_: Logout, revoke (in user-facing text)

## Acquisition (after milestone 1)

**YouTube Import**:
Turning a YouTube video or playlist, given by its link, into a new Audiobook in a Library Folder the Listener picks. A video becomes an Audiobook with one Track; a playlist becomes one Track per video, in playlist order (ADR 0008). A link to a video inside a playlist asks which of the two to take. YouTube chapters become Chapters (ADR 0012). metube does the downloading (ADR 0009).
_Avoid_: Playlist Import (the older name, from before single videos), YouTube download, rip, conversion

**Importer**:
A Listener the Admin allowed to do YouTube Imports; Admins always are (ADR 0010). An Importer can only import into Libraries they have Library Access to.
_Avoid_: Uploader, contributor, downloader
