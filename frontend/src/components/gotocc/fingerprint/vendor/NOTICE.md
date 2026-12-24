# Dubias (formerly LM Fingerprint Detector)

Source: https://github.com/Ikaleio/dubias (renamed from https://github.com/Ikaleio/lm-detector)

Revision: cf93e0b8bc2d6268c2f9e950e2432a8e99c3409b

MIT license, copyright (c) 2026 xqy2006. The full license is in the product root
`LICENSE.lm-detector`, included in release assets by the existing LICENSE pattern.

`challenge-browser.js`, `fingerprint-core.js`, `positional.ts`, `detector-codec.ts`,
`rerank.ts`, `rerank-wasm.ts` and the numerical ranking, calibration and sequence-shape
check in `shared-detector.ts` are from this revision. Adaptations include standalone
type declarations and a compact `bank.json` that retains only the metadata used by
the browser ranker.
`detector.bin.gz` is the original `data/shared_detector.bin` float32 artifact,
gzip-compressed without altering its numbers and decoded with the upstream
`decodeDetector`. Source modules carry the full MIT notice as preserved comments.

The trained numerical constants are part of the frozen reference protocol, not site
settings. Site execution parameters come from `model-fingerprint.json`.

The 2026-12-22 bank contains 89 identities. This refresh retains the shortlist
rerank and three-round sampling protocol.
The ranking covers only enrolled references and does not authenticate a supplier or an
account.
