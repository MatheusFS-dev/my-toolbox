# Narrated explainer video (Manim + TTS)

In a video, the visuals *are* the explanation. A correct narration over weak visuals is a weak video. Spend most of the effort on the storyboard (step 2) and the review loop (step 6).

```
S=${CLAUDE_SKILL_DIR}                    # this skill's folder (Claude Code substitutes it)
VENV=${EXPLAINER_VENV:-$HOME/.venvs/explainer}
PY=$VENV/bin/python
MANIM=$VENV/bin/manim
X=$S/scripts/explainer.py
```

First time on a machine: `bash $S/scripts/setup.sh` (installs system libraries where it can, creates the venv, checks tools). Every time: `$PY $X check`. Fix anything MISSING before writing scenes; a missing LaTeX tool otherwise shows up only after minutes of rendering. `check` also says whether the online TTS host is reachable.

Work in a fresh build folder inside the output folder, `docs/explanations/<topic-slug>/video-build`. Everything made for the video stays in it, so step 7 can remove it in one go. `$PY $X init docs/explanations/<topic-slug>/video-build --title "…"` writes `script.json`, `storyboard.md`, `scenes.py` templates and a `manim.cfg` whose `tex_dir` points at `~/.cache/explainer/Tex`, so LaTeX renders are shared across projects (a second render of the same formulas is 2–3× faster). All commands below run from that folder.

## 1. Narration (`script.json`)

- Length: 2–5 minutes unless the user asks otherwise. 5–9 scenes, each 15–60 s of narration.
- Arc: hook question → minimal setup → the core idea, built in steps → one worked example with real numbers → what goes wrong without the idea → short recap.
- Spoken language: English. Short sentences (80% STE works well for listeners). Say formulas in words ("the ratio of new to old probability"); symbols go on screen, not into the audio.
- Write what should be *heard*: "for example", "that is", "versus" — not "e.g.", "i.e.", "vs." (edge-tts reads "e.g." letter by letter). Decimals are fine ("0.2" is read "zero point two"); "1e-4" and units are not, so spell them out.
- Every sentence should name something that can be *shown*. A sentence with nothing to show is usually filler; cut it.
- Scene ids are Python class names (`Intro`, `RatioDef`) and must be unique. The id links narration, render, and assembly.
- A scene without narration (a silent animation, an intro card): `"narration": "", "duration": 12`.

```json
{"title": "PPO clipping", "voice": "en-US-AndrewNeural",
 "scenes": [{"id": "Intro", "narration": "..."}, {"id": "Ratio", "narration": "..."}]}
```

**Voiceover method: always Microsoft (`edge`).** Do not ask the user which engine to use. Run `tts` with the default `edge` engine on every video. Ask the user only in the two cases below.

**When the narration describes unreleased research, internal systems, or private data.** Before running `tts`, ask the user whether to send that text to Microsoft, with `AskUserQuestion` where the host has it. Never decide on your own: do not send it silently, do not hold it back, and do not switch to another engine without the user's answer. If they decline, offer the alternatives listed under "When `edge` fails".

**When `edge` fails.** Diagnose and fix it first: run `$PY $X check`, then follow "Troubleshooting" (network, TLS proxy and `SSL_CERT_FILE`, edge-tts version, voice name, retry). Only when it cannot be fixed, tell the user what failed and why, and ask which alternative to use, with `AskUserQuestion` where the host has it:
1. `espeak`: free, offline, robotic voice, exact cues.
2. `say`: free, offline, macOS only.
3. `elevenlabs`: paid, online, needs `ELEVENLABS_API_KEY` and a voice id.
4. Own audio: see "Bringing your own audio" below.

Then generate audio — it gives the sentence timings the storyboard needs:

```
$PY $X tts script.json                              # Microsoft edge-tts (always used): free, online, per-sentence cues
$PY $X tts script.json --engine espeak              # offline (espeak-ng), robotic but exact cues; fine for drafts
$PY $X tts script.json --engine say                 # offline, macOS only
$PY $X tts script.json --engine elevenlabs --voice <voice_id>   # paid: needs ELEVENLABS_API_KEY
$PY $X voices                                       # list ElevenLabs voice ids on that account
```

`tts` is incremental: it re-synthesizes only scenes whose narration (or voice) changed, keeps the rest, and prints what changed against the previous `cues.json` (`--force` redoes everything, `--scenes A B` restricts). `espeak` and `say` synthesize sentence by sentence, so their cues are exact too.

Voices. `script.json`'s `voice` is an edge-tts voice; `--voice` overrides it for any engine, and a scene's own `"voice"` overrides both. When an edge voice plainly does not speak English (for example a `ja-JP` voice), `tts` uses the default English voice and prints a note.
- English: `en-US-AndrewNeural`, `en-US-BrianNeural`, `en-US-AvaNeural`, `en-GB-RyanNeural`.
- espeak: `en-US` (the default), `en-GB` … (`espeak-ng --voices`).

Output: `audio/<id>.mp3`, `audio/durations.json`, `audio/cues.json`. The command prints each sentence with its index; those indices are what `self.cue(i)` refers to. edge-tts splits sentences exactly where `explainer.py` does ("e.g.," and "0.2" do not end a sentence), and its cue times sit in the pause before each sentence, 0.1–0.2 s before the first word: a beat on `cue(i)` lands just ahead of the word, which is what "show, then name" wants.

```
audio/durations.json   {"Intro": 23.4, "Ratio": 40.8}                         # seconds per scene
audio/cues.json        {"Intro": [{"t": 0.05, "d": 2.3, "text": "How do you…", "w": [[0.12, "How"], …]}, …]}
                       # t = start, d = length, w = word starts (edge only; used by `srt`, ignored by `stale`)
```

Bringing your own audio (a recorded voice, another TTS): write these two files by hand (times in seconds) and skip `tts`. `timed.py` reads `t`; `review` and `srt` read `t` and `text`; `w` is optional.

## 2. Storyboard (`storyboard.md`) — before any Manim code

For every sentence, one line: index, start time, what is on screen *after* that sentence, and what moves. This is where explanation quality is decided; code just executes it.

```
## Clip (32.2 s)
[0]  0.05  "So PPO clips the ratio."          clip formula writes in under title; ratio term glows blue
[1]  1.9   "Clip of r keeps r inside…"         axes appear; dashed y=r line; yellow clip(r) curve traces left→right
[2]  6.8   "A common choice is epsilon 0.2…"   band [0.8,1.2] fades in; tick labels 0.8 / 1.2 indicated
[3] 11.2   "Outside the interval…flat."        flat parts thicken; hatched "∇=0" regions fade in on both sides
```

Design rules for the storyboard:
- **Show, then name.** The object appears (or highlights) at the moment the sentence names it — not one scene early, not after.
- **One focal point per sentence.** Dim context that is still needed (`set_opacity(0.3)`) instead of deleting it; remove what is done.
- **Transform, don't cut.** The thing the viewer tracks morphs into its next form (`TransformMatchingTex`, `ReplacementTransform`, `.animate`). A formula evolves; a curve bends; a dot slides along the curve. Scene boundaries too: open a scene by re-creating the last object of the previous one, dimmed, instead of a hard cut to a bare heading.
- **Motion carries meaning.** Animate a `ValueTracker` to show "as r grows…", trace a path to show an iteration, slide a dot to show where a sample sits. Decorative motion (spinning, bouncing) distracts.
- **Concrete anchor.** Every abstract claim gets an instance on screen: numbers in a table, a point on a plot, a specific example.
- **Fixed layout zones.** Title top (y≈3.4), main stage center, captions bottom (y≈-3.3). Same zones in every scene, so the eye knows where to look.
- **Fixed color meaning.** Choose 3–5 colors, each meaning one thing (e.g. BLUE = unclipped term, YELLOW = clipped term, ORANGE = objective, a hatched grey region = zero gradient). Write the legend at the top of `storyboard.md` and never reuse a color for something else. Never let red vs green carry a distinction on its own (color blindness): use blue vs orange, and add a second cue (hatching, dashes, a label). Keep the color constants at the top of `scenes.py` so a user can re-theme in one place.
- **Labels, not prose.** On-screen text is keywords and labels; never paste the narration onto the screen. More than ~12 words of prose at once is too much.
- **Pause after a key reveal.** 0.5–1 s of stillness lets it land.

## 3. Animation (`scenes.py`)

One class per scene id, subclassing `Timed` from `scripts/timed.py`. Before the animation for sentence i, call `self.cue(i)`; it waits until that sentence starts. End every scene with `self.finish()`.

```python
import os, sys; sys.path.insert(0, os.path.expanduser("~/.claude/skills/teach-me-im-an-idiot/scripts"))  # or the real ${CLAUDE_SKILL_DIR}/scripts
from timed import Timed
from manim import *

BLUE_U, YELLOW_C, ORANGE_O = "#6fa0ff", "#f0c050", "#f0a050"   # color legend, one place

class Ratio(Timed):
    def construct(self):
        self.cue(0); self.play(Write(ratio_eq), run_time=2)
        self.cue(2); self.play(Indicate(ratio_eq[2]))
        ...
        self.finish()                 # hold to the end of the narration
```

Keep each beat's animations shorter than the gap to the next cue; otherwise later beats drift late (`cue` never rewinds). While rendering, `timed.py` prints one summary line per scene: late cues (`cue(2) fires 1.5s late`) and a long still hold at the end (`animation ended at 11.2s, screen holds still for the last 3.4s`). Both mean: add or shorten a beat. `cue(i)` with an index past the last sentence stops with the sentence count (the narration changed → re-run `tts` and re-check indices).

Mechanics that avoid common defects:
- Keep everything inside x ∈ [-7, 7], y ∈ [-4, 4]. Use `.scale_to_fit_width(12)` on wide equations.
- Minimum sizes at 1080p: text `font_size` ≥ 22, `MathTex` ≥ 28.
- Replacing a caption at the same position: fade the old one out first (`run_time≈0.3`), then fade the new one in. `FadeOut(old), FadeIn(new)` in one long `play` shows both overlapped for seconds.
- Axis labels go to the RIGHT of the axis end, not over the last tick number.
- A label on a short arrow between two boxes must clear the boxes' height, not just the arrow.
- Anything with math in a title or label is `Tex`/`MathTex`, not `Text`: `Text("u_t")` renders a literal underscore.
- Do not put a label `next_to` an arrow that lies along a line of the same color, and do not let several same-colored objects meet at one point: both become unreadable.
- Split `MathTex` into parts (`MathTex(r"a", r"=", r"b")`) so you can color and transform pieces.
- Raw strings for LaTeX: `MathTex(r"\frac{\pi_\theta}{\pi_{old}}")`.

## 4. Render

```
$PY $X render script.json -q l                  # draft: every scene at 480p15, one manim process per scene in parallel
$PY $X render script.json -q l --scenes Intro   # one scene while iterating
$PY $X render script.json -q l --stale          # only scenes whose source or cues changed
$PY $X render script.json -q h                  # final: 1080p30 (run in background)
```

`render` runs `manim` once per scene with `-P` workers (default: cores − 1, max 4), prints one line per scene with its `[timed]` warnings, and keeps going when one scene crashes (it lists the failures at the end). It records which class source and cues each video was rendered from, so `--stale` and `stale` re-render exactly the scenes whose code or narration timing changed since. Scenes are independent, so the draft takes roughly 1/P of the serial time. Plain `manim -ql scenes.py Intro Ratio` still works; `-a` renders every Scene subclass defined in `scenes.py` (not the imported `Timed`) and stops at the first crash.

The folder manim writes into (`1080p30`, `480p15`) must match `--quality` on `assemble` and `review`; they stop and list what exists when it does not, instead of mixing resolutions. `-qh` without `--fps 30` writes `1080p60`.

After edits, `$PY $X stale script.json --quality 480p15` lists the scenes whose class source or cues changed since their video was last assembled or reviewed, and prints the `manim` command for exactly those.

## 5. Assemble

```
$PY $X assemble script.json --quality 480p15     # draft
$PY $X assemble script.json --quality 1080p30    # final (output is 30 fps; rendering at 60 is wasted time)
```

It prints video vs. narration length per scene and flags two problems with `!!`: a video that ends more than 2 s before its narration (for a `Timed` scene that means `self.finish()` is missing; otherwise add a beat) and animation running well past the narration (a silent pause: shorten a beat). Parts whose render and audio did not change are reused, so re-assembling after fixing one scene is fast. Scene start offsets go to `final_parts/timeline.json`.

## 6. Review loop — the quality gate

You cannot watch the video. Instead:

```
$PY $X review script.json --quality 480p15 --mid   # draft; use --quality 1080p30 for the final pass
$PY $X review script.json --quality 480p15 --mid --scenes Clip WhyMin   # after fixing only those scenes
```

This builds `review/`: one frame at the end of each sentence (`--mid` adds one mid-sentence, which catches transient highlights and beats that run late), contact sheets per scene, and `review/index.md` mapping every frame to its sentence. With `--mid` a sheet is 2 columns × 3 rows: each row is one sentence, left = mid-sentence, right = end. Small `MathTex` is hard to read on a 480p sheet: open the single frame, or check those scenes at 1080p. A full `review` rebuilds everything (stale frames would mislead the reviewer); `--scenes` replaces only those scenes' frames.

1. **Self-check**: read every sheet against `index.md`. Fix blockers (overlaps, cut-offs, wrong math) right away.
2. **Independent review**: if you can spawn a subagent, give a fresh one the "Review loop checklist" at the end of this file, the `review/` folder, `script.json`, `storyboard.md`, and `scenes.py`, and ask for its report. A reviewer who did not build the video sees what the builder no longer notices. If you cannot spawn one, apply the same checklist yourself, sentence by sentence.
3. Fix, re-render only the affected scenes (`stale` lists them), re-assemble, re-run `review --scenes …`.
4. Run the independent reviewer again on the fixed scenes (a fresh one, or the same one told to verify its earlier findings). Only scenes that scored < 4 or had blockers/majors need the second look. Stop when it reports no blockers or majors and every scene scores ≥ 4; usually 2 passes.
5. Final 1080p render, assemble, `review` at 1080p, and a self-check of the scenes that changed since the draft. A third independent pass is optional.

Give the reviewer only the frames, `index.md`, `script.json`, `storyboard.md`, and `scenes.py` — not your own summary of what is fixed or why it is fine.

**Narration edits during review** (precision fixes are often wording): edit `script.json`, re-run `tts`. It re-synthesizes only the changed scenes and prints, per scene, whether the sentence count changed (re-check every `cue(i)` and the storyboard line), timings or the scene length moved by more than 0.15 s (re-render that scene: `self.finish()` holds to the old end otherwise), or only wording changed (re-render optional).

## 7. Hand over

```
$PY $X srt script.json                                   # final.srt from the cues: one caption per sentence, ≤ 2 lines of ≤ 42
                                                         # characters; a longer sentence becomes several captions
                                                         # of similar length, each starting on its first word (edge word timings)
$PY $X assemble script.json --quality 1080p30 --subtitles final.srt      # soft subtitle track, no re-encode
```

Optional, only when the user asks for a GIF or a README preview (do not make one by default):

```
$PY $X gif final.mp4 --start 92 --length 8 --width 800   # preview.gif of the most visual 8 s
```

Then finish the output folder. Do this only after the last review pass and the final assemble, because it removes the sources:

1. Note the scene list with start times from `final_parts/timeline.json` for the hand-over message.
2. Go back to the folder you started from. Move the video up and name it after the output folder: `mv docs/explanations/ppo-clipping/video-build/final.mp4 docs/explanations/ppo-clipping/ppo-clipping.mp4`, that is, `<topic-slug>/<topic-slug>.mp4`. Move a GIF the user asked for the same way, as `<topic-slug>.gif`.
3. Check that the moved mp4 exists and plays: `ffprobe -v error -show_entries format=duration docs/explanations/ppo-clipping/ppo-clipping.mp4` prints its duration. If it does not, stop and keep the build folder.
4. Choose by what the user asked:
   - **Default:** delete the build folder by its literal path, `rm -r docs/explanations/ppo-clipping/video-build`. The mp4 is the only video file left. The subtitles stay in it as a track.
   - **The user asks to keep the files** (all, or some such as the script or subtitles): keep what they ask for in `video-build/` and delete only the rest of that folder.

Files in the output folder that are not part of the video (notes, diagrams, pages) stay as they are.

Send `<topic-slug>.mp4` with a file-sending or Artifact tool if the session has one; in a remote session (cloud, SSH) that is the only way the user gets it, otherwise give the absolute path. Add the scene list with start times, one line on what the review found and fixed, and one line saying whether the build files were deleted or kept. If `--burn-subtitles` is wanted (hard captions), it re-encodes once.

## 8. Later edits

These edits need the build folder. While you are still working on the video, or when the user kept the files, use it as it is. When it was deleted, tell the user that the sources are gone and that the change means rebuilding the video from step 1, then build it in a new `video-build` folder and finish with step 7 again.

- **Change a sentence**: edit `script.json` → `tts` (only that scene is re-synthesized; read its diff line) → fix `cue(i)` indices if the sentence count changed → `stale` → re-render those scenes → `assemble` → `review --scenes`.
- **Remove or reorder scenes**: edit `script.json`; `tts` drops audio for removed ids; `assemble` concatenates in script order.
- **Shorten the video**: cut the slowest scene (tables that fill row by row, recaps) or merge two, then shorten narration; a 5-minute video rarely survives being "compressed" sentence by sentence.
- **Re-theme**: change the color constants at the top of `scenes.py`, keep the legend in `storyboard.md` in sync, check the no-red-vs-green rule, re-render all.

## Troubleshooting

- `setup.sh` fails building `manimpango` on Linux → it has no Linux wheel on PyPI and needs the headers: `sudo apt-get install pkg-config libcairo2-dev libpango1.0-dev`, then re-run `setup.sh`.
- `FileNotFoundError: 'dvisvgm'` on any `MathTex` → Homebrew's `texlive` does not ship it: `brew install dvisvgm` (Linux: `apt-get install dvisvgm`). Afterwards check that `ffmpeg -version` still runs: brew upgrades shared libraries and can break an older ffmpeg (fix: `brew upgrade ffmpeg`).
- `pycairo` build fails on install → `brew install pkgconf cairo pango` (macOS) or `apt install libcairo2-dev libpango1.0-dev pkg-config` (Linux), then reinstall.
- `tts (edge) failed: … Cannot connect to host speech.platform.bing.com` → no network, or a proxy intercepting TLS (`check` tells which). Behind a TLS-intercepting proxy, `tts` trusts the CA file named by `SSL_CERT_FILE` / `REQUESTS_CA_BUNDLE` / `CURL_CA_BUNDLE` in addition to edge-tts's own bundle, so set one of those. Otherwise retry later, or `--engine espeak` (Linux/macOS) / `--engine say` (macOS). There is no offline edge-tts.
- `cue(3) but the narration has 3 sentence(s)` → the narration was edited or the TTS split sentences differently than you counted; use the indices `tts` printed.
- LaTeX error in a `MathTex` → the log names the .tex file; usually a missing `\` or an unbalanced brace. Manim 0.21's default template loads only `babel`, `amsmath`, `amssymb`; `\usepackage` anything else through a `TexTemplate`.
- `assemble` says a scene has no `1080p30` render → you rendered `-qh` without `--fps 30` (that writes `1080p60`) or did not render that scene at that quality; it lists what exists.

## Review loop checklist


The reviewer gets `review/index.md`, the contact sheets it lists, `script.json`, and `scenes.py`. The reviewer did not build the video. Its job is to judge whether the video *explains*, not just whether it renders.

How to review: go scene by scene. Without `--mid`, sheets are 3×2 grids read left-to-right, top-to-bottom; with `--mid` (the default in the pipeline) each sheet is 2 columns × 3 rows, one sentence per row, left = mid-sentence, right = end of sentence. Black cells are empty, not dead stretches. Mid-sentence frames (`<Scene>_<i>m.png`) show whether a highlight or object appears while its sentence is spoken, not after; a mid frame identical to its end frame means nothing moved in the second half of that sentence. Judge only what the frames show, not what the builder says was fixed. Read the sentences in `index.md`, look at the matching frames on the sheet, and zoom into single frames (`<Scene>_<i>.png`) when something looks off.

## Per sentence

1. **Is what the sentence talks about on screen?** If the narration says "the ratio", the ratio must be visible and, when it first appears, highlighted. A sentence whose subject is not visible is a *major* issue.
2. **Does the screen change when the idea changes?** Three or more sentences in a row over an unchanged frame is a dead stretch (*major*), unless it is a deliberate pause after a key reveal.
3. **Defects** (*blocker*): overlapping text or shapes, anything cut off at the frame edge, unreadably small text, LaTeX rendered wrong, a label attached to the wrong object, two captions on top of each other.
4. **Correctness** (*blocker*): every formula, number, sign, axis, and curve shape must be right. Recompute the numbers of the worked example; check plotted shapes against the math (e.g. where a function is flat, which side is clipped); check that the narration's claim matches what the picture shows (a sentence that is technically wrong is a blocker even if the picture is fine).

## Per scene

5. **Focus**: at most ~3 things compete for attention. Context that is still needed stays, dimmed; clutter that is no longer used is gone. (*minor* / *major*)
6. **Continuity**: objects the viewer is tracking transform into their next form instead of vanishing and reappearing elsewhere. (*minor*)
7. **Color meaning** stays the same as in the other scenes. (*major* if a color changes meaning)
8. **Concrete anchor**: abstract claims get a concrete instance (numbers, a point moving on a plot) somewhere in the scene or the next one. (*minor*)
9. **On-screen text**: keywords and labels, not narration copied out. More than ~12 words of prose on screen at once is *minor*.

## Whole video

10. Could a viewer who missed one sentence still follow from the screen alone? Is there a clear arc: question → setup → core idea → worked example → failure case → recap?
11. Score each scene 1–5 for "explains clearly". Anything below 4 needs a concrete fix.

## Output format

```
## Verdict
<one line: ship / fix first>

## Issues (most severe first)
- [blocker] Ratio_03 — <what is wrong> → <concrete fix in scenes.py terms>
- [major]   Clip_05..Clip_07 — dead stretch: frame unchanged while ... → animate ...
- [minor]   ...

## Scene scores
Intro 4 · Ratio 5 · ...
```

Only list issues you can point to in a specific frame. Do not pad with generic advice.
