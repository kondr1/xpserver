# xpserver

Share a folder from a Windows or Linux computer with the
[X-plore](https://www.lonelycatgames.com/apps/xplore) file manager on Android.
The computer shows up in X-plore's WiFi file access, next to other devices
running X-plore, with no app-side setup.

This is an unofficial project, not affiliated with or endorsed by Lonely Cat
Games. See [Legal](#legal).

## Features

- Browse folders, stream and seek in media files, download with resume
- Upload, create folders, rename, move and delete (off by default)
- Password and a list of allowed client addresses
- Nothing outside of the shared folder is reachable, not even through links
- Desktop window, or a console program with no dependencies outside the Go
  standard library

## Install

Download an archive for your system from the
[releases page](https://github.com/kondr1/xpserver/releases). Each contains
`xpserver-gui` (window) and `xpserver` (console).

The binaries are not signed, so Windows may show a SmartScreen warning.

## Use

1. Start `xpserver-gui`, choose a folder and press the start button. The window
   speaks English, Russian and Uzbek, has a light and a dark theme, and follows
   the system settings at first. It can hide to the tray and keep sharing;
   closing it stops the server.
2. Allow the program through the firewall if the system asks.
3. In X-plore, open WiFi file access and scan the network.

Or from a console:

```
xpserver -dir /path/to/folder -allow 192.168.1.20 -pass secret
```

| Flag | Meaning |
|---|---|
| `-dir` | folder to share, the current one by default |
| `-port` | TCP port, 1111 by default |
| `-name` | device name shown in X-plore, the host name by default |
| `-pass` | password |
| `-allow` | comma separated client IP addresses, everyone by default |
| `-write` | allow uploading, renaming and deleting |

X-plore scans for servers on the port set in its own WiFi settings, so if you
change the port, change it on both sides.

## Security

Use it only on a local network, never expose it to the internet. The X-plore
protocol has limits a server cannot fix:

- Traffic is not encrypted.
- The password hash is the same in every request, so anyone who captures it can
  reuse it. Prefer restricting addresses with `-allow`.

Deleted files do not go to the recycle bin.

## Known limits

- X-plore opens nested folders only if either side has a donation. This server
  does not claim to have one, so the Android device needs it.
- File icons and thumbnails are not provided.
- The browser client built into X-plore is not included.
- On Linux the window can hide only if the desktop shows tray icons; GNOME needs
  an extension for that.

## Build

Go 1.27 or newer:

```
go build ./cmd/xpserver
go build ./cmd/xpserver-gui
```

The window uses [Gio](https://gioui.org). On Windows it needs no cgo; add
`-ldflags "-H windowsgui"` to hide the console. On Linux it needs cgo and the
[development packages listed by Gio](https://gioui.org/doc/install/linux).

Pushing a tag such as `v1.2.3` builds and publishes a release.

## Protocol

Plain HTTP. Requests look like `/<path>?cmd=<command>`, replies are JSON.

| Command | Method | Purpose |
|---|---|---|
| `ping` | GET | discovery, needs no password |
| `list_root`, `list` | GET | volumes, folder contents |
| `file` or none | GET | download; `offs` is the first byte |
| `file` or none | POST | upload; optional `size` and `file_date` |
| `exists`, `dir_size`, `zip` | GET | check, folder size, archive |
| `new_dir` | PUT | create a folder |
| `rename` | PUT | rename or move; `n` is the new path |
| `delete` | DELETE | delete |

In listings `t` is the entry type: 0 volume, 1 folder, 2 file.

The password is sent as the first six bytes of its MD5 XORed with the next six,
in hex. Browsers pass it in the `pass` parameter, the Android app as the password
of HTTP Basic credentials.

## Legal

X-plore, its name and everything in the application belong to Lonely Cat Games.
This project claims no rights to any of it, contains none of its code or
artwork, and uses the name only to say what it is compatible with. It is a hobby
project with no commercial purpose, and it complements the application rather
than replacing it: you still need X-plore, and if you like it, please support its
authors.

To Lonely Cat Games: if anything here bothers you, please
[open an issue](https://github.com/kondr1/xpserver/issues). I will gladly change
it or take the project down. You are also welcome to use any of this code.

The code of this project is available under the [0BSD license](LICENSE): do
whatever you like with it, no conditions attached. Release archives include the
licenses of the libraries they are built with.
