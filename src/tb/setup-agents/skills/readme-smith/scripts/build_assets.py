"""Build the animated README images of one project.

Run it from the project root, without arguments. It reads
`docs/assets/content.json` and writes the SVG files next to it. Only the
sections present in the content file are built:

    hero          {"title": ["MY PROJECT"], "welcome": "Welcome!", "tagline": "..."}
    flow          [{"icon": "files", "title": "Input", "lines": ["...", "..."]}]
    steps         {"install": [{"verb": "Clone", "rest": "the repository",
                                "command": "git clone ...", "output": "ready"}]}
    contributing  {"branch": "main", "steps": ["Fork", "...", "Merged"]}
    license       {"name": "...", "allows": ["Use", "..."], "condition": "..."}
    people        [{"login": "...", "name": "...", "avatar": "https://..."}]

Each key of `steps` becomes one image. `output` is optional, and the value
"bar" draws a progress bar. `avatar` is optional, and initials replace it.

Every SVG is self-contained: a transparent canvas, no scripts, no web fonts and
no external requests, so GitHub can serve it from the repository as an image.
"""

import base64
import json
import math
import random
import re
import urllib.request
from html import escape
from pathlib import Path

# Colors drawn straight on the page: they must work on dark AND light GitHub.
PAGE_BLUE = "#4493F8"
PAGE_AMBER = "#C8860D"
PAGE_TEXT = "#848D97"
PAGE_VIOLET = "#A371F7"
PAGE_PINK = "#DB61A2"

# Colors drawn inside the dark cards: the page theme cannot affect them.
CARD = "#161D27"
EDGE = "#313D4D"
CARD_TITLE = "#E8EEF5"
CARD_TEXT = "#9CA9BA"
CARD_AMBER = "#F2B33D"
CARD_BLUE = "#5AA9F8"
CARD_SOLID = "#1F6FC4"
CARD_GREEN = "#56D364"
CARD_VIOLET = "#A371F7"
INK = "#13294B"

CONTENT_FILE = Path("docs/assets/content.json")
AVATAR_HOST = "https://avatars.githubusercontent.com/"
FONT = json.loads(Path(__file__).with_name("block_font.json").read_text(encoding="utf-8"))
SHADOW_SEGMENTS = {
    "═": [[(0, 0.4), (1, 0.4)], [(0, 0.6), (1, 0.6)]],
    "║": [[(0.35, 0), (0.35, 1)], [(0.65, 0), (0.65, 1)]],
    "╔": [[(0.35, 1), (0.35, 0.4), (1, 0.4)], [(0.65, 1), (0.65, 0.6), (1, 0.6)]],
    "╗": [[(0, 0.4), (0.65, 0.4), (0.65, 1)], [(0, 0.6), (0.35, 0.6), (0.35, 1)]],
    "╚": [[(0.35, 0), (0.35, 0.6), (1, 0.6)], [(0.65, 0), (0.65, 0.4), (1, 0.4)]],
    "╝": [[(0, 0.6), (0.65, 0.6), (0.65, 0)], [(0, 0.4), (0.35, 0.4), (0.35, 0)]],
}
LETTER_GAP = 0.7
DECODE_SLOTS = 40
ROW_GAP = 1.6
BLOCKS = {"█": (0, 1), "▀": (0, 0.5), "▄": (0.5, 0.5)}
BASE_CSS = (
    "text{font-family:-apple-system,'Segoe UI',Helvetica,Arial,sans-serif}"
    ".s{font-family:Charter,'Bitstream Charter','Iowan Old Style',Georgia,serif}"
    ".m{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,'Liberation Mono',monospace}"
    "@keyframes up{from{opacity:0;transform:translateY(12px)}}"
    ".u{animation:up .8s cubic-bezier(.2,.7,.3,1) backwards}"
)


def num(value: float) -> str:
    """Format a coordinate with at most two decimals.

    Args:
        value: Coordinate to format.

    Returns:
        The shortest text for the rounded coordinate.
    """
    return f"{value:.2f}".rstrip("0").rstrip(".")


class ContentError(ValueError):
    """Report content that cannot be drawn, with a message that says how to fix it."""


def field(item: dict, name: str, where: str):
    """Return one required value of a content entry.

    Args:
        item: Content entry.
        name: Key to read.
        where: Entry description used in the error message.

    Returns:
        The stored value.

    Raises:
        ContentError: If the value is missing or empty.
    """
    if not isinstance(item, dict) or not item.get(name):
        raise ContentError(f"{where} needs a value for '{name}'.")
    return item[name]


def fit(value: str, size: int, width: float, ratio: float, where: str) -> float:
    """Return the font size that keeps one line inside a width.

    Args:
        value: Text to place.
        size: Preferred font size.
        width: Available width.
        ratio: Average character width divided by the font size.
        where: Text description used in the error message.

    Returns:
        The preferred size, or a smaller one down to 65 percent of it.

    Raises:
        ContentError: If the text does not fit at a readable size.
    """
    needed = len(value) * size * ratio
    if needed <= width:
        return size
    smallest = size * 0.65
    if len(value) * smallest * ratio > width:
        limit = int(width / (smallest * ratio))
        raise ContentError(f"{where} is too long to read ({len(value)} characters). Use at most {limit}: {value}")
    return width / (len(value) * ratio)


def save_svg(folder: Path, name: str, width: int, height: int, label: str, css: str, body: str) -> None:
    """Write one transparent, accessible SVG file.

    Args:
        folder: Output folder.
        name: Output path relative to the folder, without the extension.
        width: Width of the viewBox.
        height: Height of the viewBox.
        label: Text alternative for screen readers.
        css: Animation rules of this drawing.
        body: SVG markup.
    """
    label = escape(label, quote=True)
    motion = "@media (prefers-reduced-motion:reduce){*{animation:none!important}}"
    path = folder / f"{name}.svg"
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("w", encoding="utf-8", newline="\n") as file:
        file.write(
            f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {width} {height}" '
            f'role="img" aria-label="{label}"><title>{label}</title>'
            f"<style>{BASE_CSS}{css}{motion}</style>\n{body}\n</svg>\n"
        )
    print(f"  wrote {path} ({path.stat().st_size / 1024:.1f} KB)")


def text(x: float, y: float, size: float, fill: str, value: str, extra: str = "") -> str:
    """Return one SVG text element.

    Args:
        x: Horizontal anchor.
        y: Baseline.
        size: Font size.
        fill: Text color.
        value: Unescaped text.
        extra: Additional attributes.

    Returns:
        The SVG markup.
    """
    return f'<text x="{num(x)}" y="{num(y)}" font-size="{num(size)}" fill="{fill}" {extra}>{escape(value)}</text>'


def mix(first: str, second: str, amount: float) -> str:
    """Blend two hex colors.

    Args:
        first: Color at amount 0.
        second: Color at amount 1.
        amount: Blend position from 0 to 1.

    Returns:
        The blended hex color.
    """
    pairs = [(int(first[i : i + 2], 16), int(second[i : i + 2], 16)) for i in (1, 3, 5)]
    return "#" + "".join(f"{round(a + (b - a) * amount):02X}" for a, b in pairs)


def keyframes(name: str, *stops: tuple[str, str]) -> str:
    """Return one CSS keyframes rule.

    Args:
        name: Animation name.
        *stops: Pairs with the percentages and the declarations.

    Returns:
        The CSS rule.
    """
    return f"@keyframes {name}{{" + "".join(f"{at}{{{rule}}}" for at, rule in stops) + "}"


def solid_span(line: str) -> tuple[float, float]:
    """Return where the solid blocks of one title line start and end.

    Glyphs carry blank and shadow-only columns, so the glyph widths alone would
    place the visible letters off center.

    Args:
        line: Uppercase title line.

    Returns:
        First and last solid edge, in cells from the start of the line.
    """
    solid = []
    left = 0.0
    for char in line:
        if char == " ":
            left += 4
            continue
        rows = FONT[char]
        solid += [left + column for row in rows for column, symbol in enumerate(row) if symbol in BLOCKS]
        left += len(rows[0]) + LETTER_GAP
    return min(solid), max(solid) + 1


def ascii_title(lines: list[str], center: float, y: float, max_width: float, max_height: float) -> tuple[str, float]:
    """Draw block ASCII art that decodes from noise, then ripples.

    Drawing the cells keeps the art aligned whatever fonts the reader has.
    Every column is one group, so a wave can travel through the letters.

    Args:
        lines: Title lines.
        center: Horizontal center.
        y: Top edge.
        max_width: Available width.
        max_height: Available height.

    Returns:
        A tuple with the SVG markup and the bottom edge of the art.

    Raises:
        ContentError: If a character has no glyph in the block font.
    """
    unknown = sorted({char for line in lines for char in line.upper() if char != " " and char not in FONT})
    if unknown:
        raise ContentError(f"The hero title cannot draw {' '.join(unknown)}. Use only: {''.join(FONT)}")
    widths = [sum(len(FONT[c][0]) + LETTER_GAP if c != " " else 4 for c in line.upper()) for line in lines]
    cell = min(max_width / max(widths), max_height / (len(lines) * 6 * 2))
    tall = cell * 2
    noise = random.Random(7)
    parts = []
    for line_number, line in enumerate(lines):
        left = center - sum(solid_span(line.upper())) * cell / 2
        top = y + line_number * 6 * tall
        for char in line.upper():
            if char == " ":
                left += 4 * cell
                continue
            for column in range(len(FONT[char][0])):
                x = left + column * cell
                place = (x - center) / max_width + 0.5
                blocks, shadow = [], []
                for row, cells in enumerate(FONT[char]):
                    symbol = cells[column]
                    if symbol in BLOCKS:
                        offset, size = BLOCKS[symbol]
                        # Cells lock from left to right, with some disorder.
                        lock = min(DECODE_SLOTS - 1, int((place * 0.8 + noise.random() * 0.2) * DECODE_SLOTS))
                        blocks.append(
                            f'<path class="c d{lock}" d="M{num(x)} {num(top + (row + offset) * tall)}'
                            f'h{num(cell + 0.4)}v{num(size * tall - ROW_GAP)}h-{num(cell + 0.4)}z"/>'
                        )
                        if noise.random() < 0.55:
                            blocks.append(
                                f'<text class="n d{lock}" x="{num(x)}" y="{num(top + (row + 0.8) * tall)}">{noise.choice("01#%$+=*?/")}</text>'
                            )
                    for segment in SHADOW_SEGMENTS.get(symbol, []):
                        points = [f"{num(x + px * cell)} {num(top + (row + py) * tall)}" for px, py in segment]
                        shadow.append("M" + "L".join(points))
                if not blocks and not shadow:
                    continue
                color = mix(PAGE_BLUE, PAGE_VIOLET, place)
                edge = f'<path class="e d{min(DECODE_SLOTS - 1, int(place * DECODE_SLOTS))}" d="{"".join(shadow)}"/>' if shadow else ""
                parts.append(
                    f'<g class="r" style="--f:{color};animation-delay:{5 + place * 1.7:.2f}s">{edge}{"".join(blocks)}</g>'
                )
            left += (len(FONT[char][0]) + LETTER_GAP) * cell
    return "\n".join(parts), y + len(lines) * 6 * tall


def window(x: float, y: float, width: float, height: float) -> str:
    """Draw an empty dark terminal window.

    Args:
        x: Left edge.
        y: Top edge.
        width: Window width.
        height: Window height.

    Returns:
        The SVG markup.
    """
    dots = "".join(
        f'<circle cx="{x + 18 + i * 16}" cy="{y + 16}" r="4.5" fill="{color}"/>'
        for i, color in enumerate(["#F47067", CARD_AMBER, CARD_GREEN])
    )
    return (
        f'<rect x="{x}" y="{y}" width="{width}" height="{height}" rx="10" fill="{CARD}" stroke="{EDGE}" stroke-width="1.5"/>'
        f'<path d="M{x} {y + 32}h{width}" stroke="{EDGE}" stroke-width="1.5"/>{dots}'
    )


def build_hero(hero: dict, folder: Path) -> None:
    """Build the header: springing welcome, decoding ASCII title, typed tagline.

    Once everything is in place the hand waves, the welcome hops and the same
    wave crosses the title. This repeats every eight seconds.

    Args:
        hero: Title lines, welcome and tagline.
        folder: Output folder.
    """
    lines = field(hero, "title", "The hero")
    welcome = field(hero, "welcome", "The hero")
    tagline = field(hero, "tagline", "The hero")
    art, bottom = ascii_title(lines, 600, 92, 1130, 230)
    advance = 20
    typed_size = fit(tagline, 21, 1130, 0.62, "The hero tagline")
    typed = typed_size * 0.62
    slots = "".join(f".d{i}{{--d:{0.9 + i * 0.05:.2f}s}}" for i in range(DECODE_SLOTS))
    css = (
        keyframes("in", ("0%", "opacity:0;transform:translateY(-34px) scale(.4)"), ("55%", "opacity:1;transform:translateY(7px) scale(1.08)"), ("78%", "transform:translateY(-3px)"))
        + keyframes("hop", ("0%,8%,100%", "transform:none"), ("4%", "transform:translateY(-10px)"))
        + keyframes("wave", ("0%,16%,100%", "transform:none"), ("3%,9%", "transform:rotate(20deg)"), ("6%,12%", "transform:rotate(-12deg)"))
        + keyframes("r", ("0%,11%,100%", "transform:none;fill:var(--f);stroke:var(--f)"), ("5%", f"transform:translateY(-11px);fill:{PAGE_PINK};stroke:{PAGE_PINK}"))
        + keyframes("c", ("0%", f"opacity:0;fill:{PAGE_AMBER}"), ("1%,30%", f"opacity:1;fill:{PAGE_AMBER}"))
        + keyframes("e", ("from", "opacity:0"))
        + keyframes("n", ("0%,24%,50%,74%", "opacity:.15"), ("12%,36%,62%,86%,99%", "opacity:1"), ("100%", "opacity:0"))
        + keyframes("on", ("from", "opacity:0"))
        + keyframes("bl", ("0%,49%", "opacity:1"), ("50%,100%", "opacity:0"))
        + keyframes("kx", ("from", f"transform:translateX(-{num(len(tagline) * typed)}px)"))
        + ".i{transform-box:fill-box;transform-origin:center;animation:in .6s ease-out backwards}"
        ".h{animation:hop 8s ease-in-out infinite}"
        ".v{transform-box:fill-box;transform-origin:70% 80%;animation:wave 8s ease-in-out 4.2s infinite}"
        ".r{fill:var(--f);stroke:var(--f);animation:r 8s ease-in-out infinite}"
        ".c{stroke:none;animation:c .7s linear var(--d) backwards}"
        ".e{fill:none;stroke-width:1.2;opacity:.6;animation:e .5s linear var(--d) backwards}"
        f".n{{font:15px ui-monospace,Menlo,Consolas,monospace;fill:{PAGE_TEXT};stroke:none;opacity:0;animation:n .8s linear calc(var(--d) - .8s)}}"
        ".o{animation:on .01s linear backwards}.k{animation:bl 1.1s linear infinite}"
        f".kx{{animation:kx {len(tagline) * 0.035:.2f}s steps({len(tagline)}) 3.1s backwards}}" + slots
    )
    width = 56 + len(welcome) * advance
    start = 600 - width / 2
    body = [f'<g class="i"><g class="v">{text(start, 54, 36, PAGE_AMBER, "👋")}</g></g>']
    for index, char in enumerate(welcome):
        body.append(
            f'<g class="h" style="animation-delay:{4.5 + index * 0.07:.2f}s"><g class="i" style="animation-delay:{0.15 + index * 0.07:.2f}s">'
            + text(start + 56 + index * advance, 53, 33, PAGE_AMBER, char, 'class="m" font-weight="700"')
            + "</g></g>"
        )
    body.append(art)
    line = bottom + 34
    left = 600 - len(tagline) * typed / 2
    for index, char in enumerate(tagline):
        if char != " ":
            body.append(text(left + index * typed, line, typed_size, PAGE_TEXT, char, f'class="m o" style="animation-delay:{3.1 + index * 0.035:.2f}s"'))
    body.append(
        f'<g class="kx"><rect class="k" x="{num(left + len(tagline) * typed + 3)}" y="{num(line - 18)}" width="10" height="22" rx="1.5" fill="{PAGE_AMBER}"/></g>'
    )
    title = " ".join(lines).title()
    save_svg(folder, "hero", 1200, round(line + 18), f"{title}. {tagline}", css, "\n".join(body))


def gear(x: float, y: float, radius: float, teeth: int, color: str, name: str) -> str:
    """Draw one outlined gear.

    Args:
        x: Horizontal center.
        y: Vertical center.
        radius: Outer radius.
        teeth: Number of teeth.
        color: Stroke color.
        name: CSS class that turns the gear.

    Returns:
        The SVG markup.
    """
    points = []
    for index in range(teeth):
        for part, size in ((-0.3, 0.76), (-0.2, 1), (0.2, 1), (0.3, 0.76)):
            angle = (index + part) / teeth * 2 * math.pi
            points.append(f"{num(x + math.cos(angle) * radius * size)} {num(y + math.sin(angle) * radius * size)}")
    return (
        f'<g class="{name}"><path d="M{"L".join(points)}z" fill="{CARD}" stroke="{color}" stroke-width="4" stroke-linejoin="round"/>'
        f'<circle cx="{num(x)}" cy="{num(y)}" r="{num(radius * 0.28)}" fill="none" stroke="{color}" stroke-width="4"/></g>'
    )


def flow_icon(kind: str, x: float) -> str:
    """Draw the icon of one flow card.

    Args:
        kind: One of files, gears, chart, terminal, list or box.
        x: Horizontal center of the card.

    Returns:
        The SVG markup.

    Raises:
        ContentError: If the icon does not exist.
    """
    stroke = 'fill="none" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"'
    page = "".join(
        f'<g class="p{i}"><path d="M{num(x - 34 + i * 12)} {36 + i * 9}h30l12 12v40h-42z" fill="{CARD}" stroke="{CARD_AMBER if i == 2 else CARD_TITLE}" stroke-width="4" stroke-linejoin="round"/></g>'
        for i in range(3)
    )
    bars = f'<path d="M{num(x - 40)} 38v66h84" fill="none" stroke="{CARD_TITLE}" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>' + "".join(
        f'<rect class="y y{i}" x="{num(x - 26 + i * 23)}" y="{96 - height}" width="14" height="{height}" rx="2" fill="{CARD_AMBER}"/>'
        for i, height in enumerate([22, 38, 54])
    )
    terminal = (
        f'<rect x="{num(x - 46)}" y="34" width="92" height="70" rx="9" {stroke} stroke="{CARD_TITLE}"/>'
        f'<path d="M{num(x - 28)} 56l14 13-14 13" {stroke} stroke="{CARD_AMBER}"/>'
        f'<path class="k" d="M{num(x - 4)} 84h26" {stroke} stroke="{CARD_AMBER}"/>'
    )
    checks = "".join(
        f'<rect x="{num(x - 42)}" y="{34 + i * 25}" width="18" height="18" rx="4" {stroke} stroke="{CARD_TITLE}"/>'
        f'<path d="M{num(x - 10)} {43 + i * 25}h{(52, 38, 46)[i]}" {stroke} stroke="{CARD_TITLE}"/>'
        f'<path class="ck c{i}" pathLength="20" d="M{num(x - 38)} {43 + i * 25}l4 5 10-12" {stroke} stroke="{CARD_AMBER}"/>'
        for i in range(3)
    )
    box = (
        f'<path d="M{num(x)} 56l38 14v28l-38 14-38-14V70z M{num(x - 38)} 70l38 14 38-14 M{num(x)} 84v28" {stroke} stroke="{CARD_TITLE}"/>'
        f'<path class="p0" d="M{num(x)} 32v32 M{num(x - 11)} 54l11 11 11-11" {stroke} stroke="{CARD_AMBER}"/>'
    )
    icons = {
        "files": page,
        "terminal": terminal,
        "list": checks,
        "box": box,
        "gears": gear(x - 14, 78, 27, 8, CARD_TITLE, "g1") + gear(x + 25, 52, 19, 6, CARD_AMBER, "g2"),
        "chart": bars,
    }
    if kind not in icons:
        raise ContentError(f"Unknown flow icon '{kind}'. Use one of: {', '.join(icons)}.")
    return icons[kind]


def build_flow(cards: list, folder: Path) -> None:
    """Build the cards that show how the project works, joined by moving data.

    Args:
        cards: Two to four cards with an icon, a title and two lines.
        folder: Output folder.

    Raises:
        ContentError: If the cards cannot be drawn.
    """
    count = len(cards)
    if not 2 <= count <= 4:
        raise ContentError(f"The flow needs two to four cards, not {count}.")
    gap = 74 if count < 4 else 48
    width = (992 - gap * (count - 1)) / count
    seconds = 6
    css = [
        keyframes("mv", ("0%", "transform:translateX(0);opacity:0"), ("12%,88%", "opacity:1"), ("100%", f"transform:translateX({gap - 12}px);opacity:0"))
        + ".q{opacity:0;animation:mv 1.5s linear infinite}"
        + keyframes("gl", ("0%,30%,100%", "opacity:0"), ("10%", "opacity:1"))
        + f".gl{{opacity:0;animation:gl {seconds}s ease-in-out infinite}}"
        + "@keyframes s1{to{transform:rotate(360deg)}}@keyframes s2{to{transform:rotate(-360deg)}}"
        ".g1,.g2{transform-box:fill-box;transform-origin:center}.g1{animation:s1 12s linear infinite}.g2{animation:s2 9s linear infinite}"
        + keyframes("pg", ("0%,30%,100%", "transform:none"), ("12%", "transform:translateY(-7px)"))
        + "".join(f".p{i}{{animation:pg {seconds}s ease-in-out {i * 0.15:.2f}s infinite}}" for i in range(3))
        + keyframes("gr", ("0%,4%,96%,100%", "transform:scaleY(.25)"), ("22%,84%", "transform:none"))
        + ".y{transform-box:fill-box;transform-origin:bottom}"
        + keyframes("bl", ("0%,49%", "opacity:1"), ("50%,100%", "opacity:0")) + ".k{animation:bl 1.1s linear infinite}"
        + keyframes("ck", ("0%,4%,96%,100%", "stroke-dashoffset:20"), ("14%,86%", "stroke-dashoffset:0"))
        + "".join(f".c{i}{{stroke-dasharray:20 20;animation:ck {seconds}s ease-out {i * 0.45:.2f}s infinite}}" for i in range(3))
        + "".join(f".y{i}{{animation:gr {seconds}s ease-in-out {4 + i * 0.18 - seconds:.2f}s infinite}}" for i in range(3))
    ]
    body = []
    for index, card in enumerate(cards):
        where = f"Flow card {index + 1}"
        title = field(card, "title", where)
        lines = field(card, "lines", where)
        if len(lines) != 2:
            raise ContentError(f"{where} needs exactly two lines.")
        x = 4 + index * (width + gap)
        middle = x + width / 2
        line_size = min(fit(line, 19, width - 24, 0.52, f"{where} line") for line in lines)
        box = f'x="{num(x)}" y="4" width="{num(width)}" height="222" rx="14"'
        body.append(
            f'<rect {box} fill="{CARD}" stroke="{EDGE}" stroke-width="1.5"/>'
            f'<rect class="gl" style="animation-delay:{num(index * seconds / count)}s" {box} fill="none" stroke="{PAGE_BLUE}" stroke-width="3"/>'
            + flow_icon(field(card, "icon", where), middle)
            + text(middle, 145, fit(title, 27, width - 24, 0.5, f"{where} title"), CARD_TITLE, title, 'class="s" text-anchor="middle"')
            + text(middle, 176, line_size, CARD_TEXT, lines[0], 'text-anchor="middle"')
            + text(middle, 201, line_size, CARD_TEXT, lines[1], 'text-anchor="middle"')
        )
        if index < count - 1:
            edge = x + width
            body.append(
                "".join(
                    f'<rect class="q" style="animation-delay:{num(dot * 0.5)}s" x="{num(edge + 2)}" y="110" width="10" height="10" rx="2.5" fill="{PAGE_AMBER}"/>'
                    for dot in range(3)
                )
            )
    label = "How it works: " + ", then ".join(card["title"].lower() for card in cards)
    save_svg(folder, "flow", 1000, 230, label, "".join(css), "\n".join(body))


def build_steps(name: str, steps: list, folder: Path) -> None:
    """Build a step list with a terminal that types each command in turn.

    Args:
        name: Output file name.
        steps: Two to seven steps with a verb, the rest of the sentence, a
            command and an optional output line.
        folder: Output folder.

    Raises:
        ContentError: If the steps cannot be drawn.
    """
    if not re.fullmatch(r"[a-z0-9]+(-[a-z0-9]+)*", name):
        raise ContentError(f"Name the step image in lowercase kebab-case, not '{name}'.")
    count = len(steps)
    if not 2 <= count <= 7:
        raise ContentError(f"The '{name}' steps need two to seven entries, not {count}.")
    share = 94 / count
    seconds = count * 3.5
    rows = count + sum(1 for step in steps if isinstance(step, dict) and step.get("output"))
    height = max(48 + count * 66, 72 + rows * 36)
    spread = (height - 90) / (count - 1)
    css = [
        f".h,.v,.o,.b{{animation-duration:{seconds}s;animation-iteration-count:infinite}}.h{{opacity:0}}"
        ".v{transform-box:fill-box;transform-origin:right;transform:scaleX(0)}.b{transform-box:fill-box;transform-origin:left}"
    ]
    body = [f'<path d="M28 45V{num(45 + (count - 1) * spread)}" stroke="{EDGE}" stroke-width="3"/>']
    panel = [window(470, 8, 522, height - 16)]
    line = 74
    for index, step in enumerate(steps):
        where = f"Step {index + 1} of '{name}'"
        verb, rest, command = (field(step, key, where) for key in ("verb", "rest", "command"))
        output = step.get("output")
        label_size = fit(f"{verb} {rest}", 25, 390, 0.5, f"{where} text")
        begin = index * share
        finish = begin + share if index < count - 1 else 97
        typed = begin + share * 0.5
        css.append(
            keyframes(f"h{index}", (f"0%,{num(begin)}%", "opacity:0"), (f"{num(begin + 1.5)}%,{num(finish - 1)}%", "opacity:1"), (f"{num(finish + 0.5)}%,100%", "opacity:0"))
            + keyframes(f"v{index}", (f"0%,{num(begin + 1)}%", f"transform:scaleX(1);animation-timing-function:steps({len(command) + 2})"), (f"{num(typed)}%,97%", "transform:scaleX(0)"), ("98%,100%", "transform:scaleX(1)"))
            + f".h{index}{{animation-name:h{index}}}.v{index}{{animation-name:v{index}}}"
        )
        y = 45 + index * spread
        body.append(
            f'<circle cx="28" cy="{num(y)}" r="18" fill="{CARD}" stroke="{EDGE}" stroke-width="3"/>'
            + text(28, y + 7, 19, CARD_TITLE, str(index + 1), 'text-anchor="middle"')
            + f'<g class="h h{index}"><circle cx="28" cy="{num(y)}" r="18" fill="{CARD_AMBER}" stroke="{PAGE_AMBER}" stroke-width="3"/>'
            + text(28, y + 7, 19, INK, str(index + 1), 'text-anchor="middle" font-weight="700"')
            + "</g>"
            + f'<text x="66" y="{num(y + 8)}" font-size="{num(label_size)}" fill="{PAGE_TEXT}"><tspan font-weight="700" fill="{PAGE_BLUE}">{escape(verb)}</tspan> {escape(rest)}</text>'
        )
        command_size = fit(command, 20, 460, 0.6025, f"{where} command")
        width = len(command) * command_size * 0.6025
        panel.append(
            text(494, line, 20, CARD_AMBER, "$", 'class="m"')
            + text(518, line, command_size, CARD_TITLE, command, f'class="m" textLength="{num(width)}"')
            + f'<rect class="v v{index}" x="490" y="{line - 20}" width="{num(width + 33)}" height="29" fill="{CARD}"/>'
        )
        line += 36
        if not output:
            continue
        css.append(
            keyframes(f"o{index}", (f"0%,{num(typed + 1)}%", "opacity:0"), (f"{num(typed + 2)}%,97%", "opacity:1"), ("98%,100%", "opacity:0"))
            + f".o{index}{{animation-name:o{index}}}"
        )
        if output == "bar":
            css.append(
                keyframes(f"b{index}", (f"0%,{num(typed + 2)}%", "transform:scaleX(0)"), (f"{num(finish - 1.5)}%,97%", "transform:none"), ("98%,100%", "transform:scaleX(0)"))
                + f".b{index}{{animation-name:b{index}}}"
            )
            shown = (
                f'<rect x="494" y="{line - 13}" width="300" height="12" rx="6" fill="{EDGE}"/>'
                f'<rect class="b b{index}" x="494" y="{line - 13}" width="300" height="12" rx="6" fill="{CARD_GREEN}"/>'
            )
        else:
            shown = text(494, line, fit(output, 20, 484, 0.6025, f"{where} output"), CARD_GREEN, output, 'class="m"')
        panel.append(f'<g class="o o{index}">{shown}</g>')
        line += 36
    label = "Steps: " + ", ".join((step["verb"] + " " + step["rest"]).lower() for step in steps)
    save_svg(folder, name, 1000, height, label, "".join(css), "\n".join(body + panel))


def curve_length(points: list[tuple[float, float]]) -> float:
    """Return the length of one cubic Bezier curve.

    Args:
        points: Start, two control points and end.

    Returns:
        The approximate length.
    """
    samples = []
    for index in range(201):
        t = index / 200
        weights = ((1 - t) ** 3, 3 * (1 - t) ** 2 * t, 3 * (1 - t) * t**2, t**3)
        samples.append(tuple(sum(w * p[axis] for w, p in zip(weights, points)) for axis in (0, 1)))
    return sum(math.dist(a, b) for a, b in zip(samples, samples[1:]))


def build_contributing(contributing: dict, folder: Path) -> None:
    """Build the Git graph that goes from a fork to a merged pull request.

    Args:
        contributing: Name of the target branch and six step labels.
        folder: Output folder.

    Raises:
        ContentError: If the labels cannot be drawn.
    """
    branch = field(contributing, "branch", "The contributing section")
    names = field(contributing, "steps", "The contributing section")
    if len(names) != 6:
        raise ContentError(f"The contributing section needs six steps, not {len(names)}.")
    sizes = [fit(name, 21, 150, 0.52, "A contributing step") for name in names]
    main, side = 176, 66
    up = [(90, main), (170, main), (150, side), (250, side)]
    down = [(730, side), (830, side), (810, main), (890, main)]
    lengths = [curve_length(up), 480, curve_length(down)]
    total = sum(lengths)
    draw = 72
    nodes = [
        (names[0], 90, main, 0, main + 44),
        (names[1], 250, side, lengths[0], side - 28),
        (names[2], 410, side, lengths[0] + 160, side - 28),
        (names[3], 570, side, lengths[0] + 320, side - 28),
        (names[4], 730, side, lengths[0] + 480, side - 28),
        (names[5], 890, main, total, main + 48),
    ]
    path = f"M90 {main}C170 {main} 150 {side} 250 {side}H730C830 {side} 810 {main} 890 {main}"
    css = [
        ".x{animation-duration:13s;animation-iteration-count:infinite}"
        + keyframes("dr", ("0%,3%", "stroke-dashoffset:1000;opacity:1"), (f"{draw + 3}%,95%", "stroke-dashoffset:0;opacity:1"), ("98%", "stroke-dashoffset:0;opacity:0"), ("100%", "stroke-dashoffset:1000;opacity:0"))
        + ".t{stroke-dasharray:1000 1000;animation-name:dr;animation-timing-function:linear}"
        + keyframes("pp", ("0%", "transform:scale(1);opacity:.9"), ("100%", "transform:scale(2.6);opacity:0"))
        + ".z{transform-box:fill-box;transform-origin:center}"
    ]
    body = [
        f'<path d="M8 {main}H992" stroke="{PAGE_BLUE}" stroke-width="4" stroke-linecap="round" opacity=".45"/>',
        text(8, main - 16, 18, PAGE_TEXT, branch, 'class="m"'),
        f'<path d="{path}" fill="none" stroke="{PAGE_TEXT}" stroke-width="3" stroke-dasharray="2 9" stroke-linecap="round" opacity=".55"/>',
        f'<path class="x t" pathLength="1000" d="{path}" fill="none" stroke="{PAGE_AMBER}" stroke-width="5"/>',
    ]
    for index, (name, x, y, distance, label_y) in enumerate(nodes):
        at = 3 + distance / total * draw
        last = index == len(nodes) - 1
        color = CARD_VIOLET if last else CARD_AMBER
        size = 20 if last else 13
        css.append(
            keyframes(f"n{index}", (f"0%,{num(at)}%", "opacity:0;transform:scale(.3)"), (f"{num(at + 1.6)}%", "opacity:1;transform:scale(1.35)"), (f"{num(at + 3)}%,95%", "opacity:1;transform:none"), ("98%,100%", "opacity:0;transform:none"))
            + keyframes(f"l{index}", (f"0%,{num(at)}%", "opacity:0"), (f"{num(at + 1.5)}%,95%", "opacity:1"), ("98%,100%", "opacity:0"))
            + keyframes(f"p{index}", (f"0%,{num(at)}%", "opacity:0;transform:none"), (f"{num(at + 0.5)}%", "opacity:.8;transform:none"), (f"{num(at + 7)}%,100%", "opacity:0;transform:scale(2.6)"))
            + f".n{index}{{animation-name:n{index}}}.l{index}{{animation-name:l{index}}}.p{index}{{opacity:0;animation-name:p{index}}}"
        )
        check = f'<path d="M{x - 8} {y + 1}l6 6 11-12" fill="none" stroke="#FFFFFF" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>' if last else ""
        anchor = 'text-anchor="middle"'
        body.append(
            f'<circle class="x z p{index}" cx="{x}" cy="{y}" r="{size}" fill="none" stroke="{color}" stroke-width="3"/>'
            f'<circle cx="{x}" cy="{y}" r="{size - 3}" fill="{CARD}" stroke="{PAGE_TEXT}" stroke-width="3"/>'
            f'<g class="x z n{index}"><circle cx="{x}" cy="{y}" r="{size}" fill="{color}"/>{check}</g>'
            + text(x, label_y, sizes[index], PAGE_TEXT, name, anchor)
            + f'<g class="x l{index}">{text(x, label_y, sizes[index], PAGE_VIOLET if last else PAGE_AMBER, name, anchor)}</g>'
        )
    save_svg(folder, "contributing", 1000, 236, "Contribution path: " + ", ".join(names).lower(), "".join(css), "\n".join(body))


def build_license(license_facts: dict, folder: Path) -> None:
    """Build the license certificate that gets stamped, with its permissions.

    Args:
        license_facts: License name, one to four permissions and one condition.
        folder: Output folder.

    Raises:
        ContentError: If the facts cannot be drawn.
    """
    name = field(license_facts, "name", "The license")
    allows = field(license_facts, "allows", "The license")
    condition = field(license_facts, "condition", "The license")
    if len(allows) > 4:
        raise ContentError(f"The license image fits four permissions, not {len(allows)}.")
    seconds = 9
    css = [
        f".x{{animation-duration:{seconds}s;animation-iteration-count:infinite}}.z{{transform-box:fill-box;transform-origin:center}}"
        + keyframes("st", ("0%,14%", "opacity:0;transform:translateY(-46px) scale(2) rotate(-28deg);animation-timing-function:cubic-bezier(.6,0,.9,.4)"), ("20%", "opacity:1;transform:scale(.9)"), ("23%,94%", "opacity:1;transform:none"), ("98%,100%", "opacity:0;transform:none"))
        + ".st{animation-name:st}"
        + keyframes("sh", ("0%,19%,26%,100%", "transform:none"), ("20.5%", "transform:translateY(5px) rotate(-1deg)"), ("23%", "transform:translateY(-2px)"))
        + ".sh{animation-name:sh}"
        + keyframes("ri", ("0%,19.9%", "opacity:0;transform:scale(.8)"), ("20%", "opacity:.9;transform:scale(1)"), ("32%,100%", "opacity:0;transform:scale(2)"))
        + ".ri{opacity:0;animation-name:ri}"
        + keyframes("ln", ("0%,1%", "transform:scaleX(0)"), ("12%,94%", "transform:none"), ("98%,100%", "transform:scaleX(0)"))
        + ".ln{transform-box:fill-box;transform-origin:left;animation-name:ln}"
    ]
    lines = "".join(
        f'<rect class="x ln" x="44" y="{62 + i * 20}" width="{w}" height="7" rx="3.5" fill="{CARD_TITLE}" opacity=".75"/>'
        for i, w in enumerate([132, 148, 116, 140, 70])
    )
    rim = "".join(
        f"{'M' if i == 0 else 'L'}{num(178 + math.cos(i * math.pi / 16) * (30 if i % 2 else 35))} {num(160 + math.sin(i * math.pi / 16) * (30 if i % 2 else 35))}"
        for i in range(32)
    )
    body = [
        f'<g class="x z sh"><rect x="20" y="10" width="200" height="190" rx="8" fill="{CARD}" stroke="{EDGE}" stroke-width="1.5"/>'
        f'<path d="M28 10h184a8 8 0 0 1 8 8v14H20V18a8 8 0 0 1 8-8z" fill="{CARD_SOLID}"/>{lines}</g>'
        f'<circle class="x z ri" cx="178" cy="160" r="35" fill="none" stroke="{PAGE_AMBER}" stroke-width="4"/>'
        f'<g class="x z st"><path d="M160 186l-8 34 17-9 11 14 6-36z" fill="{PAGE_AMBER}"/><path d="{rim}z" fill="{CARD_AMBER}" stroke="{PAGE_AMBER}" stroke-width="2"/>'
        f'<path d="M163 161l10 11 20-23" fill="none" stroke="{INK}" stroke-width="6" stroke-linecap="round" stroke-linejoin="round"/></g>',
        text(282, 62, fit(name, 36, 700, 0.5, "The license name"), PAGE_BLUE, name, 'class="s"'),
    ]
    width = 176 if len(allows) < 4 else 166
    allowed_size = min(fit(allowed, 23, width - 66, 0.5, "A license permission") for allowed in allows)
    for index, allowed in enumerate(allows):
        x = 282 + index * (width + 16)
        at = 26 + index * 6
        css.append(
            keyframes(f"k{index}", (f"0%,{at}%", "stroke-dashoffset:40"), (f"{at + 5}%,94%", "stroke-dashoffset:0"), ("98%,100%", "stroke-dashoffset:40"))
            + keyframes(f"u{index}", (f"0%,{at}%,{at + 9}%,100%", "transform:none"), (f"{at + 3}%", "transform:translateY(-6px)"))
            + f".k{index}{{stroke-dasharray:40 40;animation-name:k{index}}}.u{index}{{animation-name:u{index}}}"
        )
        body.append(
            f'<g class="x u{index}"><rect x="{x}" y="92" width="{width}" height="56" rx="12" fill="{CARD}" stroke="{EDGE}" stroke-width="1.5"/>'
            f'<circle cx="{x + 32}" cy="120" r="14" fill="none" stroke="{EDGE}" stroke-width="2"/>'
            f'<path class="x k{index}" pathLength="40" d="M{x + 25} 121l6 6 11-13" fill="none" stroke="{CARD_GREEN}" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>'
            + text(x + 56, 128, allowed_size, CARD_TITLE, allowed)
            + "</g>"
        )
    body.append(text(282, 188, fit(condition, 21, 700, 0.5, "The license condition"), PAGE_TEXT, condition))
    label = f"{name}. You can: {', '.join(allows).lower()}. {condition}"
    save_svg(folder, "license", 1000, 232, label, "".join(css), "\n".join(body))


def download_avatar(url: str) -> str:
    """Download one GitHub avatar as a data URI.

    Args:
        url: Avatar URL returned by the GitHub API.

    Returns:
        The image as a data URI.

    Raises:
        ContentError: If the URL is not a GitHub avatar or not an image.
    """
    if not url.startswith(AVATAR_HOST):
        raise ContentError(f"Use an avatar URL that starts with {AVATAR_HOST}, not {url}")
    url = url.split("?")[0] + "?s=208"
    print(f"  downloading {url}")
    with urllib.request.urlopen(url, timeout=30) as response:
        kind = response.headers.get_content_type()
        data = response.read()
    if kind not in ("image/png", "image/jpeg", "image/gif", "image/webp"):
        raise ContentError(f"{url} returned {kind}, not an image.")
    return f"data:{kind};base64,{base64.b64encode(data).decode('ascii')}"


def build_people(people: list, folder: Path) -> None:
    """Build one profile card per collaborator, with the photo embedded.

    Args:
        people: Entries with a GitHub login, a name and an optional avatar URL.
        folder: Output folder.

    Raises:
        ContentError: If an entry cannot be drawn.
    """
    css = (
        keyframes("tw", ("0%,45%,100%", "opacity:.14"), ("18%", "opacity:1"))
        + ".q{opacity:.14;animation:tw 5s ease-in-out infinite}"
        + keyframes("fl", ("0%,100%", "transform:none"), ("50%", "transform:translateY(-4px)"))
        + ".a{animation:fl 5s ease-in-out infinite}"
        + keyframes("sn", ("0%,55%", "transform:translateX(-260px)"), ("85%,100%", "transform:translateX(480px)"))
        + ".sn{transform:translateX(-260px);animation:sn 5s ease-in-out infinite}"
    )
    # Contribution-graph squares: decoration only, they do not encode activity.
    squares = "".join(
        f'<rect class="q" style="animation-delay:{(column + row * 1.6) * 0.13 - 5:.2f}s" x="{13 + column * 17.5}" y="{13 + row * 17.5}" width="13.5" height="13.5" rx="3" fill="{mix(CARD_BLUE, CARD_VIOLET, column / 16)}"/>'
        for row in range(5)
        for column in range(17)
    )
    defs = (
        f'<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop stop-color="{CARD_BLUE}"/><stop offset="1" stop-color="{CARD_VIOLET}"/></linearGradient>'
        '<linearGradient id="w"><stop stop-color="#FFF" stop-opacity="0"/><stop offset=".5" stop-color="#FFF" stop-opacity=".09"/><stop offset="1" stop-color="#FFF" stop-opacity="0"/></linearGradient>'
        '<clipPath id="k"><rect x="3" y="3" width="314" height="246" rx="14"/></clipPath></defs>'
    )
    for index, person in enumerate(people):
        where = f"Collaborator {index + 1}"
        login = field(person, "login", where)
        display = field(person, "name", where)
        caption = f"@{login}"
        if not re.fullmatch(r"[A-Za-z0-9]+(-[A-Za-z0-9]+)*", login):
            raise ContentError(f"{where} has an invalid GitHub login: {login}")
        if person.get("avatar"):
            photo = (
                '<clipPath id="p"><circle cx="160" cy="104" r="52"/></clipPath>'
                f'<image x="108" y="52" width="104" height="104" clip-path="url(#p)" href="{download_avatar(person["avatar"])}"/>'
            )
        else:
            initials = "".join(word[0] for word in display.split()[:2]).upper()
            photo = f'<circle cx="160" cy="104" r="52" fill="{CARD_SOLID}"/>' + text(
                160, 117, 36, CARD_TITLE, initials, 'text-anchor="middle" font-weight="700"'
            )
        body = (
            f'{defs}<rect x="3" y="3" width="314" height="246" rx="14" fill="{CARD}" stroke="{EDGE}" stroke-width="1.5"/>{squares}'
            f'<g class="a"><circle cx="160" cy="104" r="64" fill="{CARD}"/>'
            f'<circle cx="160" cy="104" r="58" fill="none" stroke="url(#g)" stroke-width="4"/>{photo}</g>'
            + text(160, 200, fit(display, 23, 290, 0.5, f"{where} name"), CARD_TITLE, display, 'class="s" text-anchor="middle"')
            + text(160, 227, fit(caption, 17, 290, 0.54, f"{where} login"), CARD_TEXT, caption, 'text-anchor="middle"')
            + '<g clip-path="url(#k)"><path class="sn" d="M60 0h90l-70 252h-90z" fill="url(#w)"/></g>'
        )
        save_svg(folder, f"people/{login}", 320, 252, f"{display} ({caption})", css, body)


def build(content: dict, folder: Path) -> None:
    """Build every section present in the content and report each stage.

    Args:
        content: Parsed content file.
        folder: Output folder.

    Raises:
        ContentError: If the content cannot be drawn.
    """
    builders = {
        "hero": build_hero,
        "flow": build_flow,
        "contributing": build_contributing,
        "license": build_license,
        "people": build_people,
    }
    unknown = sorted(set(content) - set(builders) - {"steps"})
    if unknown:
        raise ContentError(f"Unknown section: {', '.join(unknown)}. Use: {', '.join(sorted([*builders, 'steps']))}.")
    for number, (section, value) in enumerate(content.items(), start=1):
        print(f"[{number}/{len(content)}] Building {section}")
        if section == "steps":
            for name, steps in value.items():
                build_steps(name, steps, folder)
        else:
            builders[section](value, folder)


def main() -> None:
    """Build the images of the project in the current folder."""
    if not CONTENT_FILE.is_file():
        raise SystemExit(f"{CONTENT_FILE.as_posix()} not found. Run this from the project root after writing it.")
    try:
        build(json.loads(CONTENT_FILE.read_text(encoding="utf-8")), CONTENT_FILE.parent)
    except (ContentError, json.JSONDecodeError) as error:
        raise SystemExit(f"{CONTENT_FILE.as_posix()}: {error}")
    print("Done")


if __name__ == "__main__":
    main()
