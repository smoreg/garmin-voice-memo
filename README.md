# garmin-voice-memo

macOS CLI that pulls voice notes off a Garmin watch over USB, transcribes them locally with Whisper, and stores audio + text on disk. Plug the watch in, run one command — new notes are downloaded and transcribed. No cloud, no accounts.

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
make install    # builds and copies gvmemo to ~/bin
```

## Usage

Plug the watch in and run:

```sh
gvmemo          # download new notes + transcribe (same as "gvmemo sync")
```

Other commands:

```sh
gvmemo probe        # watch reachable? what would sync?
gvmemo status       # ledger summary
gvmemo connected    # exit 0 if a Garmin device is on USB (for scripting)
gvmemo pending      # JSON list of transcripts not yet consumed downstream
gvmemo mark-synced --all | <key>...   # acknowledge consumed transcripts
```

## How it works

1. **Download** — voice notes are listed via `mtp-files`/`mtp-folders` (libmtp) from the watch's `audio` folder and fetched with `mtp-getfile`. Files are never deleted from the watch.
2. **Deduplicate** — `state.json` keeps a ledger keyed by `filename|size`; already-synced notes are skipped forever, and a SHA-256 of each download is recorded.
3. **Transcribe** — each new `.wav` goes through local Whisper (`small` model by default). The text is saved as Markdown with frontmatter (source file, size, hash, download time) so downstream pipelines can match text back to audio.
4. **Hand off** — external note pipelines read `gvmemo pending` (JSON) and acknowledge with `gvmemo mark-synced`, using the `brain_synced` flag in the ledger as their dedup cursor. Nothing is ever imported twice.

### Data layout

```
~/Library/Application Support/garmin-voice-memo/
├── audio/         # original .wav files from the watch
├── transcripts/   # one .md per note (frontmatter + text)
├── state.json     # dedup ledger
└── config.json    # optional settings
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

## Limitations

- Only one MTP client can talk to the watch at a time — quit Garmin Express, OpenMTP, or Android File Transfer if `probe` can't connect.
- MTP enumeration is slow on a watch full of music; the first listing can take a minute.
- Recording timestamps are not available over MTP; the original filename (which encodes the date on fenix 8) is the source of truth.

## License

MIT
