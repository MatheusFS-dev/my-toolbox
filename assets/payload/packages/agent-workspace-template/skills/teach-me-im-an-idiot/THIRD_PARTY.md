# Third-party tools

This skill merges two MIT-licensed skills: Explain (Explain contributors) and Explainer (Yaxin Luo). See `LICENSE`.
The MIT license covers this skill's original material. It does not relicense dependencies, speech services, or linked material. No model weights, installed packages, or fonts are bundled.

- The optional diagram renderer pins [Pele](https://github.com/obsidianmd/pele) 1.6.0 under MIT. Its lockfile records the package integrity. The dependency installs separately.
- The video pipeline uses [Manim Community](https://www.manim.community/) (MIT) and [edge-tts](https://github.com/rany2/edge-tts), both installed separately into the venv by `scripts/setup.sh`. edge-tts sends the narration text to Microsoft's online speech service.
- espeak-ng (GPL) is an optional external offline TTS tool. ElevenLabs is an optional paid online service under its own terms; it receives the narration text.
- FFmpeg is used as an external tool. Its license depends on build configuration; see [FFmpeg legal information](https://ffmpeg.org/legal.html).
