# 🐾 Baloo Changelog

All notable changes to Baloo are documented in this file.

---

## [v1.0.8] - 2025‑12‑17
### 🎯 Persistent Cache
- Saved decrypted query definitions into an encrypted cache (`state/queries_cache.json.enc`) after `-reload`
- Normal runs (`-list`, named query flags) now work without rerunning `-reload`
- Added cache read/write helpers
- Improved CLI reliability and UX
- Bug fixes and quality improvements

## [v1.0.7] - 2025‑12‑16
- Fixed JSON `tags` parsing to support mixed types (`map[string]any`)
- Improved passphrase retry logic on `-reload`
- Cleaned up reload behavior and error reporting
- Misc internal code fixes

## [v1.0.6] - 2025‑12‑15
- Updated CLI banner to 🐾 paw prints
- Optional build‑time passphrase handling
- Reduced reliance on runtime key inputs
- UX improvements in help and flags

## [v1.0.5] - 2025‑12‑15
- Added:
  - `-list` (one‑line query list)
  - `-severity` (list by severity)
  - `-severity‑multiline` (formatted severity → category → component view)
- Better grouping logic for query metadata

## [v1.0.4] - 2025‑12‑15
- Dynamic CLI flags generated from encrypted query definitions
- Query descriptions shown in help output
- Improved internal flag registration logic

## [v1.0.3] - 2025‑12‑15
- Introduced `-reload` to decrypt and load queries at runtime
- First version of encrypted query support integrated in CLI

## [v1.0.2] - 2025‑12‑14
- Added encryption/decryption tools (`tools/encrypt`, `tools/decrypt`)
- Initial Makefile targets for encrypting queries and config
- Vendor dependencies for offline builds

## [v1.0.1] - 2025‑12‑14
- Added support for encrypted query file handling
- Initial internal infrastructure for encrypted JSON

## [v1.0.0] - 2025‑12‑13
- First public release
- Plaintext JSON query definitions loaded at CLI start
- PostgreSQL execution via CLI flags