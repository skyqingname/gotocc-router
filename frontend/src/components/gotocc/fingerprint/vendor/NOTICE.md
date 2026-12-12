# Dubias (formerly LM Fingerprint Detector)

Source: https://github.com/Ikaleio/dubias (renamed from https://github.com/Ikaleio/lm-detector)

Revision: dbd87fdc57e20a7f4409e54f24009154968ee680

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

The 2026-12-11 bank contains 84 identities. On top of the 2026-11-18 bank of 72 it adds
Gemini 4 Neon, Hy4, Hy4 Flash, GLM-5.4, SWE-2.1, Qwen4-Max, Step 5, Ergo 1.0, MiniMax M4,
Qwen4 35B A3B, Muse Ember 1.1 and GPT-6.3 Astra; Claude Opus 5 and Sonnet 5 gained 33 and 36
references collected through the Anthropic route, and every Gemini 4 model has 108 more reference
answers. The detector was retrained upstream on this bank with its own ranking-temperature calibration.
The upstream fingerprint palette is a website display and is not used here.
This revision takes the upstream scoring fix (3a6fb592): references and detected answers are both
cut to their first `expected_count` valid numbers before ranking, while diagnostics still count what
was written. Challenge prompts additionally use Russian, German, Spanish, Portuguese, Italian and
Vietnamese templates; counts (292-332), the 1-355 range and three rounds are unchanged. The ranking,
calibration method, positional decision and sequence-shape limits are otherwise unchanged.
No SDK, automatic sampling or tokenizer probe is enabled by this reference refresh.

Known upstream-data limitation: some saved OpenPangu 2.0 Flash output groups
trigger the unchanged sequence-shape rejection. Enrollment is not a guarantee
of reliable identification; this refresh preserves the upstream thresholds and
reference artifact rather than adjusting them to make saved samples pass.
