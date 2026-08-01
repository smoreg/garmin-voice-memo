# garmin-voice-memo

Background macOS tool that pulls voice notes off a Garmin watch over USB, transcribes them locally with Whisper, and stores audio + text on disk. Plug the watch in — new notes are downloaded and transcribed automatically. No cloud, no accounts.

## Why

Garmin watches with the built-in **Voice Notes** app record `.wav` files into the watch's `audio` folder, but Garmin provides **no way to sync them**: not via Garmin Connect, not via Garmin Express, not via the phone. The only way out is a USB (MTP) connection — and macOS doesn't even support MTP natively. This tool automates that last resort into a background "plug in and forget" flow.

## Supported devices

| Device | Status |
|---|---|
| Garmin fenix 8 – 51mm, Solar | ✅ tested |
| fenix 8 series (43/47 mm, AMOLED/Solar), Enduro 3 | untested, should work |
| Forerunner 570 / 970 | untested, should work |
| Venu 3 / 3S / 4 | untested, should work |

Any Garmin watch with the built-in Voice Notes app should work, since they all expose recordings as `.wav` files in an `audio` folder over MTP. If you confirm another model works (or doesn't), please open an issue.

## Requirements

- macOS (Apple Silicon or Intel)
- [libmtp](https://github.com/libmtp/libmtp): `brew install libmtp`
- [openai-whisper](https://github.com/openai/whisper): `pip install openai-whisper` (for transcription)
- Go 1.22+ (to build)

## Install

```sh
git clone https://github.com/smoreg/garmin-voice-memo.git
cd garmin-voice-memo
make install            # builds and copies gvmemo to ~/bin
gvmemo install-agent    # background auto-sync on watch plug-in
```

## Usage

```sh
gvmemo probe    # watch reachable? what would sync?
gvmemo sync     # one manual sync: download new notes + transcribe
gvmemo status   # ledger summary
```

With the agent installed you normally run nothing: a launchd job checks every 30 seconds whether a Garmin device is on USB and runs one sync per plug-in session.

## How it works

1. **Detect** — a LaunchAgent polls `ioreg` for Garmin's USB vendor ID (`0x091e`). A session marker ensures the watch is synced once per plug-in, not hammered while charging (up to 3 retries if a sync fails).
2. **Download** — voice notes are listed via `mtp-files`/`mtp-folders` (libmtp) from the watch's `audio` folder and fetched with `mtp-getfile`. Files are never deleted from the watch.
3. **Deduplicate** — `state.json` keeps a ledger keyed by `filename|size`; already-synced notes are skipped forever, and a SHA-256 of each download is recorded.
4. **Transcribe** — each new `.wav` goes through local Whisper (`small` model by default). The text is saved as Markdown with frontmatter (source file, size, hash, download time) so downstream pipelines can match text back to audio.

### Data layout

```
~/Library/Application Support/garmin-voice-memo/
├── audio/           # original .wav files from the watch
├── transcripts/     # one .md per note (frontmatter + text)
├── state.json       # dedup ledger
├── config.json      # optional settings
└── logs/agent.log   # background agent log
```

### Configuration

`config.json` (all fields optional):

```json
{
  "whisper_bin": "/path/to/whisper",
  "whisper_model": "small",
  "language": "ru"
}
```

`language` is passed to Whisper; leave it out for auto-detection. Environment overrides: `GVMEMO_DIR` (data directory), `GVMEMO_WHISPER` (whisper binary).

Each record in `state.json` also carries a `brain_synced` flag that gvmemo itself never sets — it is reserved for external note-taking pipelines that consume the transcripts and want their own dedup cursor.

## Limitations

- Only one MTP client can talk to the watch at a time — quit Garmin Express, OpenMTP, or Android File Transfer if `probe` can't connect.
- MTP enumeration is slow on a watch full of music; the first listing can take a minute.
- Recording timestamps are not available over MTP; the original filename (which encodes the date on fenix 8) is the source of truth.

## License

MIT
