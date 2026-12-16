# Dubias (formerly LM Fingerprint Detector)

Source: https://github.com/Ikaleio/dubias (renamed from https://github.com/Ikaleio/lm-detector)

Revision: 720dadf3589b2db2ca4f3646f688915349631bfb

MIT license, copyright (c) 2026 xqy2006. The full license is in the product root
`LICENSE.lm-detector`, included in release assets by the existing LICENSE pattern.

`challenge-browser.js`, `fingerprint-core.js`, `positional.ts`, `detector-codec.ts` and the numerical
ranking, calibration and sequence-shape check in `shared-detector.ts` are from this revision. Adaptations:
standalone type declarations; `bank.json` retains only the metadata used by the v2 ranker.
`detector.bin.gz` is the original `data/shared_detector.bin` float32 artifact, gzip-compressed
without altering its numbers or calibration, and decoded with the upstream `decodeDetector`.
Source modules also carry the full MIT notice as preserved browser-bundle comments.

The trained numerical constants are part of the frozen reference protocol, not
site settings. Site execution parameters come from `model-fingerprint.json`.

The 2026-12-14 bank contains 83 identities. It adds DeepSeek V4.1 Flash 1214
and removes OpenPangu 2.0 Flash and Pro. The compressed detector and the bank
come from the same revision. The scoring modules, challenge prompts and
three-round sampling protocol are unchanged. The ranking covers only the
enrolled references and does not authenticate a supplier or an account.
