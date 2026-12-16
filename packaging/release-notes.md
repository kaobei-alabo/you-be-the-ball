**You be the ball** is a LAN party app: one person opens a room, everyone on the same network joins it, picks a character and plays a game together. No server and no account.

### What you need

- A Mac with Apple Silicon (M1 or later) and macOS 12 Monterey or later.
- Everyone on the same local network (the same Wi-Fi or wired network).
- Everyone on the same version of the app: a room from another version shows **版本不同** and cannot be joined.

### Install

1. Download `you-be-the-ball-<version>-macos-arm64.zip` below and unzip it (double-click it in Finder).
2. Move **You be the ball** to your Applications folder.

### First launch

The app is not signed with an Apple Developer ID, so macOS blocks it the first time:

1. Double-click **You be the ball**. macOS says it was not opened because Apple could not verify it. Click **Done**.
2. Open **System Settings > Privacy & Security**, scroll down to **Security**, and click **Open Anyway** next to the message about You be the ball. The button stays for about an hour after you tried to open the app.
3. Enter your login password, then click **Open** when macOS asks once more.

On macOS 12 to 14 you can instead Control-click the app, choose **Open**, then click **Open** again. On macOS 12 the Open Anyway button is in **System Preferences > Security & Privacy > General**.

After that it opens normally. Apple's guide: [Open a Mac app from an unknown developer](https://support.apple.com/guide/mac-help/open-a-mac-app-from-an-unknown-developer-mh40616/mac).

Or, in Terminal, clear the download mark once:

```
xattr -dr com.apple.quarantine "/Applications/You be the ball.app"
```

When the app starts, allow what macOS asks:

- **Find devices on your local network** (macOS 15 and later): click **Allow**, or nobody finds your room. Changed your mind? System Settings > Privacy & Security > Local Network.
- **Accept incoming network connections** (only if the macOS firewall is on): click **Allow**, or others cannot join your room.

### The games

- **躲避球** (dodgeball): the boss throws himself as the ball; everyone he hits becomes his dog and joins him.
- **社畜亂打**: a 3D lane-pushing team game (1v1, 2v2 or 3v3) between two companies' office workers, across a night-time office district.
- **計數器** (counter): a tiny test game for checking that a room works.

躲避球 and 社畜亂打 can fill empty seats with computer players, so you can try them alone. 計數器 needs at least two people.

### Known limits

- Not yet played over a real network between several Macs; so far it has been tested on one Mac at a time.
- 社畜亂打 needs about 1 GB of free memory.
- Apple Silicon Macs only: no Windows or Intel Mac build yet.
- The app is not signed with an Apple Developer ID, so macOS may ask for the local network again after an update.

Check a download with `shasum -a 256 -c you-be-the-ball-<version>-macos-arm64.zip.sha256` in the folder holding both files.

### Licences

- The project's own code is under the [MIT License](https://github.com/kaobei-alabo/you-be-the-ball/blob/<version>/LICENSE).
- Most of the music and sound-effect code, and two files of dodgeball's court art, are ported from [pokesurvivor](https://github.com/JPTER78/pokesurvivor) and stay under the [PolyForm Noncommercial License 1.0.0](https://polyformproject.org/licenses/noncommercial/1.0.0/), with this notice:

  Required Notice: Copyright 2026 JPTER78 (https://github.com/JPTER78/pokesurvivor)

  The files are listed in [NOTICE.md](https://github.com/kaobei-alabo/you-be-the-ball/blob/<version>/NOTICE.md). Because the app is built with them, the app may be used and shared only as the PolyForm Noncommercial License 1.0.0 allows: for noncommercial purposes, as that licence defines them.
- The licences of everything compiled into the app are inside it, in `Contents/Resources/licenses` (Control-click the app > **Show Package Contents**).
