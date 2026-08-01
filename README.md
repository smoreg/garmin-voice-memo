# garmin-voice-memo

Copies voice notes from a Garmin watch to your Mac over USB and turns them into text with Whisper. Fully offline — no cloud, no accounts.

Why: Garmin gives you **no way** to sync Voice Notes — not Connect, not Express, not the phone. USB is the only way out. This tool automates it.

## Install (once)

```sh
brew install libmtp go
pip install openai-whisper
git clone https://github.com/smoreg/garmin-voice-memo.git
cd garmin-voice-memo && make install    # installs gvmemo into ~/bin
```

## Use

1. Plug the watch in (quit Garmin Express first).
2. Run:

```
$ gvmemo
scanning watch over MTP...
downloading 2026-08-01_10-52-03.wav (1234567 bytes)
transcribing 2026-08-01_10-52-03.wav ...
sync done: 1 downloaded, 1 transcribed, 12 notes tracked
```

Result in `~/Library/Application Support/garmin-voice-memo/`:

- `audio/` — original `.wav` files
- `transcripts/` — the text, one `.md` per note

Nothing is downloaded twice (ledger in `state.json`). Nothing is ever deleted from the watch.

## Commands

| Command | What it does |
|---|---|
| `gvmemo` | download new notes + transcribe (same as `gvmemo sync`) |
| `gvmemo probe` | dry run: is the watch reachable, what would sync? |
| `gvmemo status` | ledger summary |
| `gvmemo connected` | exit 0 if a Garmin watch is on USB (for scripts) |
| `gvmemo pending` | JSON: transcripts your pipeline hasn't imported yet |
| `gvmemo mark-synced --all \| <key>...` | mark them imported |

`pending` + `mark-synced` let any external tool (note pipelines, Obsidian importers, …) pick up each transcript exactly once.

## Config (optional)

`~/Library/Application Support/garmin-voice-memo/config.json`:

```json
{ "whisper_model": "small", "language": "ru" }
```

- `whisper_model`: `tiny` / `base` / `small` (default) / `medium` / `large` — bigger = better + slower
- `language`: `ru`, `en`, … — omit to autodetect
- env overrides: `GVMEMO_DIR` (data folder), `GVMEMO_WHISPER` (whisper binary)

## If it doesn't work

- **Watch not found** — only one app can use MTP at a time: quit Garmin Express / OpenMTP / Android File Transfer, replug, retry.
- **Listing takes a minute** — normal, especially with music on the watch.
- **Transcription failed** — audio is already safe on disk; the next `gvmemo` run retries it.

## Supported watches

Tested: **fenix 8 – 51mm, Solar** ✅

Should work on any watch with the built-in Voice Notes app (fenix 8 series, Enduro 3, Forerunner 570/970, Venu 3/4) — they all store notes as `.wav` in an `audio` folder over MTP. Confirmations welcome via issues.

## License

MIT
