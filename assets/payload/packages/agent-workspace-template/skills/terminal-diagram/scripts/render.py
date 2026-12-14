#!/usr/bin/env python3
"""Render Mermaid flowcharts as Unicode box art for terminal chat replies.

A terminal prints characters, not drawings, so a fenced Mermaid block shows up
as raw source. This script turns the flowchart into plain box-drawing text in
one fixed theme. It uses only the Python standard library.

Usage:
    python3 render.py [--width N] [file]

The Mermaid source is read from `file`, or from standard input when no file is
given. Exit code 2 means the input is not a flowchart the script can draw.
"""

from __future__ import annotations

import argparse
import re
import sys
import unicodedata

DEFAULT_WIDTH = 76
WRAP_STEPS = (24, 18, 14, 10)

UP, DOWN, LEFT, RIGHT = 1, 2, 4, 8
LINE_GLYPHS = {
    UP: "│",
    DOWN: "│",
    UP | DOWN: "│",
    LEFT: "─",
    RIGHT: "─",
    LEFT | RIGHT: "─",
    DOWN | RIGHT: "╭",
    DOWN | LEFT: "╮",
    UP | RIGHT: "╰",
    UP | LEFT: "╯",
    UP | DOWN | RIGHT: "├",
    UP | DOWN | LEFT: "┤",
    LEFT | RIGHT | DOWN: "┬",
    LEFT | RIGHT | UP: "┴",
    UP | DOWN | LEFT | RIGHT: "┼",
}
DASHED_GLYPHS = {LEFT | RIGHT: "┄", UP | DOWN: "┆"}
ROUND_BOX = ("╭", "╮", "╰", "╯", "─", "│")
DOUBLE_BOX = ("╔", "╗", "╚", "╝", "═", "║")
ARROW_RIGHT = "►"
ARROW_DOWN = "▼"


class DiagramError(ValueError):
    """Raised when the input is not a flowchart this script can draw."""


def display_width(text):
    """Return how many terminal cells a string occupies.

    Args:
        text: String that may contain wide East Asian or combining characters.

    Returns:
        Cell count, counting wide characters as two and combining marks as zero.

    Examples:
        >>> display_width("abc"), display_width("信号")
        (3, 4)
    """
    total = 0
    for char in text:
        if unicodedata.combining(char):
            continue
        total += 2 if unicodedata.east_asian_width(char) in ("W", "F") else 1
    return total


# ----------------------------------------------------------------- parsing


class _Edge(object):
    """One directed connection between two nodes."""

    def __init__(self, src, dst, label, dashed, arrow):
        self.src = src
        self.dst = dst
        self.label = label
        self.dashed = dashed
        self.arrow = arrow


class _Graph(object):
    """Parsed flowchart: nodes in first-seen order plus edges."""

    def __init__(self, direction):
        self.direction = direction
        self.labels = {}
        self.shapes = {}
        self.order = []
        self.edges = []

    def add_node(self, node_id, label, shape):
        """Register a node, letting a later explicit label replace the id."""
        if node_id not in self.labels:
            self.order.append(node_id)
            self.labels[node_id] = node_id
            self.shapes[node_id] = "box"
        if label is not None:
            self.labels[node_id] = label
            self.shapes[node_id] = shape


OPENERS = (
    ("([", "])"),
    ("[(", ")]"),
    ("((", "))"),
    ("{{", "}}"),
    ("[[", "]]"),
    ("[", "]"),
    ("(", ")"),
    ("{", "}"),
)
HEADER_RE = re.compile(
    r"^(flowchart|graph)(?:\s+(TB|TD|BT|LR|RL))?\s*(?:;\s*(.*))?$", re.IGNORECASE
)
SKIP_RE = re.compile(
    r"^(subgraph\b|direction\b|classDef\b|class\b|style\b|linkStyle\b|click\b)",
    re.IGNORECASE,
)
ID_RE = re.compile(r"\w+")
CLASS_SUFFIX_RE = re.compile(r":::\w+")
EDGE_PLAIN_RE = re.compile(
    r"\s*(?P<op><?(?:-{2,}>|-{3,}|={2,}>|={3,}|-\.+->|-\.+-|--[ox]))"
    r"(?:\|(?P<label>[^|]*)\|)?\s*"
)
EDGE_LABELED_RE = re.compile(
    r"\s*(?:--|==|-\.)\s+(?P<label>.+?)\s+(?P<op>-->|---|==>|===|\.->|\.-)\s*"
)
ENTITIES = (("&quot;", '"'), ("#quot;", '"'), ("&lt;", "<"), ("&gt;", ">"), ("&amp;", "&"))


def _clean_label(raw):
    """Normalize a node or edge label to plain text with `\\n` line breaks."""
    text = re.sub(r"<br\s*/?>", "\n", raw, flags=re.IGNORECASE)
    for entity, char in ENTITIES:
        text = text.replace(entity, char)
    text = text.strip().strip("`")
    if len(text) >= 2 and text[0] == '"' and text[-1] == '"':
        text = text[1:-1]
    lines = [" ".join(line.split()) for line in text.split("\n")]
    return "\n".join(line for line in lines if line)


def _split_statements(line):
    """Split one source line on `;` that sits outside quotes."""
    parts, current, quoted = [], [], False
    for char in line:
        if char == '"':
            quoted = not quoted
        if char == ";" and not quoted:
            parts.append("".join(current))
            current = []
        else:
            current.append(char)
    parts.append("".join(current))
    return [part.strip() for part in parts if part.strip()]


def _read_node(text, pos, graph):
    """Read `id`, `id[label]`, or `id{label}` at `pos`.

    Returns:
        Tuple of node id and the position after the node.
    """
    match = ID_RE.match(text, pos)
    if not match:
        raise DiagramError("cannot parse flowchart text near: " + text[pos:pos + 24])
    node_id = match.group()
    pos = match.end()
    label, shape = None, "box"
    for opener, closer in OPENERS:
        if not text.startswith(opener, pos):
            continue
        start = pos + len(opener)
        probe = start
        while probe < len(text) and text[probe] == " ":
            probe += 1
        if probe < len(text) and text[probe] == '"':
            quote_end = text.find('"', probe + 1)
            if quote_end < 0:
                raise DiagramError("unclosed quote in label of " + node_id)
            raw = text[probe + 1:quote_end]
            end = text.find(closer, quote_end + 1)
        else:
            end = text.find(closer, start)
            raw = text[start:end] if end >= 0 else ""
        if end < 0:
            raise DiagramError("unclosed bracket in label of " + node_id)
        label = _clean_label(raw) or node_id
        shape = "decision" if opener == "{" else "box"
        pos = end + len(closer)
        break
    suffix = CLASS_SUFFIX_RE.match(text, pos)
    if suffix:
        pos = suffix.end()
    graph.add_node(node_id, label, shape)
    return node_id, pos


def _parse_statement(text, graph):
    """Parse one statement such as `A --> B & C -->|x| D` into the graph."""
    pos, length = 0, len(text)
    previous = None
    pending = None
    while pos < length:
        group = []
        while True:
            node_id, pos = _read_node(text, pos, graph)
            group.append(node_id)
            while pos < length and text[pos] == " ":
                pos += 1
            if pos < length and text[pos] == "&":
                pos += 1
                while pos < length and text[pos] == " ":
                    pos += 1
                continue
            break
        if pending is not None:
            op, label = pending
            for src in previous:
                for dst in group:
                    graph.edges.append(
                        _Edge(src, dst, label, "." in op, op.endswith((">", "o", "x")))
                    )
        previous = group
        if pos >= length:
            return
        match = EDGE_PLAIN_RE.match(text, pos) or EDGE_LABELED_RE.match(text, pos)
        if not match:
            raise DiagramError("cannot parse flowchart text near: " + text[pos:pos + 24])
        label = _clean_label(match.group("label") or "")
        pending = (match.group("op"), label)
        pos = match.end()
    if pending is not None:
        raise DiagramError("edge without a target node")


def parse(source):
    """Parse Mermaid flowchart source into a graph.

    Args:
        source: Mermaid text starting with `flowchart` or `graph`.

    Returns:
        Parsed graph.

    Raises:
        DiagramError: If the text is another diagram type or cannot be parsed.
    """
    lines = [line.strip() for line in source.replace("\r\n", "\n").split("\n")]
    if lines and lines[0] == "---":
        try:
            lines = lines[lines.index("---", 1) + 1:]
        except ValueError:
            raise DiagramError("unterminated front matter")
    lines = [line for line in lines if line and not line.startswith("%%")]
    if not lines:
        raise DiagramError("empty diagram")
    header = HEADER_RE.match(lines[0])
    if not header:
        kind = lines[0].split()[0]
        raise DiagramError(
            "unsupported diagram type '{0}'. Rewrite it as a flowchart.".format(kind)
        )
    direction = (header.group(2) or "TB").upper()
    graph = _Graph("LR" if direction in ("LR", "RL") else "TD")
    pending_lines = ([header.group(3)] if header.group(3) else []) + lines[1:]
    for line in pending_lines:
        for statement in _split_statements(line):
            if statement.lower() == "end" or SKIP_RE.match(statement):
                continue
            _parse_statement(statement, graph)
    if not graph.order:
        raise DiagramError("flowchart has no nodes")
    return graph


# ------------------------------------------------------------------ layout


def _wrap(label, width):
    """Wrap a label to `width` cells without splitting words."""
    out = []
    for raw in label.split("\n"):
        current = ""
        for word in raw.split(" "):
            if current and display_width(current) + 1 + display_width(word) > width:
                out.append(current)
                current = word
            else:
                current = word if not current else current + " " + word
        out.append(current)
    return out


class _Node(object):
    """A box (or an invisible pass-through) placed in one layer."""

    def __init__(self, key, lines, shape, dummy):
        self.key = key
        self.lines = lines
        self.shape = shape
        self.dummy = dummy
        self.layer = 0
        self.up = []
        self.down = []
        self.a = 0
        self.c = 0
        self.width = 1
        self.height = 1
        if not dummy:
            self.width = max(display_width(line) for line in lines) + 4
            self.height = len(lines) + 2
        self.asize = 0
        self.csize = 0

    def center(self):
        """Return the cross-axis coordinate of the line attachment point."""
        return self.c + (self.csize - 1) // 2


class _Segment(object):
    """One hop of an edge between two adjacent layers."""

    def __init__(self, src, dst, edge, first, last):
        self.src = src
        self.dst = dst
        self.edge = edge
        self.first = first
        self.last = last
        self.channel = 0


def _find_back_edges(graph):
    """Return indexes of edges that close a cycle, found by depth-first search."""
    outgoing = {node: [] for node in graph.order}
    for index, edge in enumerate(graph.edges):
        outgoing[edge.src].append((index, edge.dst))
    state, back = {}, set()

    def visit(node):
        state[node] = 1
        for index, target in outgoing[node]:
            if state.get(target) == 1:
                back.add(index)
            elif target not in state:
                visit(target)
        state[node] = 2

    for node in graph.order:
        if node not in state:
            visit(node)
    return back


class _Canvas(object):
    """Character grid with line-junction bits, boxes, arrows, and labels."""

    def __init__(self, width, height):
        self.width = width
        self.height = height
        self.fixed = {}
        self.bits = {}
        self.dashed = set()
        self.solid = set()
        self.arrows = {}

    def put(self, x, y, char):
        """Write fixed text, giving wide characters a blank second cell."""
        if display_width(char) == 2:
            self.fixed[(x, y)] = char
            self.fixed[(x + 1, y)] = ""
        else:
            self.fixed[(x, y)] = char

    def put_text(self, x, y, text):
        """Write a string starting at column `x`."""
        for char in text:
            width = display_width(char)
            if width == 0:
                previous = self.fixed.get((x - 1, y), "")
                self.fixed[(x - 1, y)] = previous + char
                continue
            self.put(x, y, char)
            x += width

    def is_free(self, x, y, length):
        """Return whether `length` cells from `(x, y)` hold nothing."""
        if x < 0 or y < 0 or y >= self.height:
            return False
        for cell in range(x, x + length):
            key = (cell, y)
            if key in self.fixed or self.bits.get(key) or key in self.arrows:
                return False
        return True

    def line(self, points, dashed):
        """Draw an axis-aligned polyline through `points`."""
        for (x0, y0), (x1, y1) in zip(points, points[1:]):
            dx = (x1 > x0) - (x1 < x0)
            dy = (y1 > y0) - (y1 < y0)
            toward = RIGHT if dx > 0 else LEFT if dx < 0 else DOWN if dy > 0 else UP
            away = {RIGHT: LEFT, LEFT: RIGHT, DOWN: UP, UP: DOWN}[toward]
            x, y = x0, y0
            while (x, y) != (x1, y1):
                nx, ny = x + dx, y + dy
                self._add(x, y, toward, dashed)
                self._add(nx, ny, away, dashed)
                x, y = nx, ny

    def _add(self, x, y, bit, dashed):
        self.bits[(x, y)] = self.bits.get((x, y), 0) | bit
        (self.dashed if dashed else self.solid).add((x, y))

    def box(self, x, y, width, height, lines, shape):
        """Draw a box with centered text lines."""
        tl, tr, bl, br, horizontal, vertical = DOUBLE_BOX if shape == "decision" else ROUND_BOX
        inner = width - 2
        self.put(x, y, tl)
        self.put(x + width - 1, y, tr)
        self.put(x, y + height - 1, bl)
        self.put(x + width - 1, y + height - 1, br)
        for dx in range(1, width - 1):
            self.put(x + dx, y, horizontal)
            self.put(x + dx, y + height - 1, horizontal)
        for row in range(1, height - 1):
            self.put(x, y + row, vertical)
            self.put(x + width - 1, y + row, vertical)
            for dx in range(1, width - 1):
                self.put(x + dx, y + row, " ")
            text = lines[row - 1]
            pad = (inner - display_width(text)) // 2
            self.put_text(x + 1 + pad, y + row, text)

    def text(self):
        """Return the canvas as trimmed lines of text."""
        rows = []
        for y in range(self.height):
            cells = []
            for x in range(self.width):
                key = (x, y)
                if key in self.fixed:
                    cells.append(self.fixed[key])
                elif key in self.arrows:
                    cells.append(self.arrows[key])
                elif self.bits.get(key):
                    bits = self.bits[key]
                    if key in self.dashed and key not in self.solid and bits in DASHED_GLYPHS:
                        cells.append(DASHED_GLYPHS[bits])
                    else:
                        cells.append(LINE_GLYPHS[bits])
                else:
                    cells.append(" ")
            rows.append("".join(cells).rstrip())
        while rows and not rows[-1]:
            rows.pop()
        while rows and not rows[0]:
            rows.pop(0)
        return rows


def _order_layers(layers):
    """Reduce edge crossings with a few barycenter sweeps."""
    initial = {node.key: index for layer in layers for index, node in enumerate(layer)}
    for _ in range(3):
        for layer_index in range(1, len(layers)):
            _sort_by_neighbors(layers[layer_index], layers[layer_index - 1], "up", initial)
        for layer_index in range(len(layers) - 2, -1, -1):
            _sort_by_neighbors(layers[layer_index], layers[layer_index + 1], "down", initial)


def _sort_by_neighbors(layer, other, attribute, initial):
    position = {node.key: index for index, node in enumerate(other)}

    def barycenter(node):
        neighbors = [position[n.key] for n in getattr(node, attribute) if n.key in position]
        mean = sum(neighbors) / float(len(neighbors)) if neighbors else initial[node.key]
        return (mean, initial[node.key])

    layer.sort(key=barycenter)


def _place_cross_axis(layers, spacing):
    """Assign cross-axis positions so single chains run straight."""
    for layer in layers:
        pos = 0
        for node in layer:
            node.c = pos
            pos += node.csize + spacing

    def relax(layer, neighbors):
        desired = []
        for node in layer:
            near = neighbors(node)
            if near:
                mean = sum(n.center() for n in near) / float(len(near))
                desired.append(int(round(mean)) - (node.csize - 1) // 2)
            else:
                desired.append(node.c)
        floor = 0
        for node, want in zip(layer, desired):
            node.c = max(want, floor)
            floor = node.c + node.csize + spacing

    for _ in range(4):
        for layer in layers[1:]:
            relax(layer, lambda n: n.up)
        for layer in reversed(layers[:-1]):
            relax(layer, lambda n: n.down)
    lowest = min(node.c for layer in layers for node in layer)
    for layer in layers:
        for node in layer:
            node.c -= lowest


def _draw(graph, vertical, wrap):
    """Lay out and draw the graph in one orientation.

    Returns:
        Tuple of output lines and a list of note lines for loop-back edges.
    """
    back = _find_back_edges(graph)
    forward = [(i, e) for i, e in enumerate(graph.edges) if i not in back]

    real = {}
    for node_id in graph.order:
        lines = _wrap(graph.labels[node_id], wrap)
        real[node_id] = _Node(node_id, lines, graph.shapes[node_id], False)

    layer_of = {node_id: 0 for node_id in graph.order}
    indegree = {node_id: 0 for node_id in graph.order}
    successors = {node_id: [] for node_id in graph.order}
    for _, edge in forward:
        successors[edge.src].append(edge.dst)
        indegree[edge.dst] += 1
    queue = [n for n in graph.order if indegree[n] == 0]
    while queue:
        current = queue.pop(0)
        for target in successors[current]:
            layer_of[target] = max(layer_of[target], layer_of[current] + 1)
            indegree[target] -= 1
            if indegree[target] == 0:
                queue.append(target)

    count = max(layer_of.values()) + 1
    layers = [[] for _ in range(count)]
    for node_id in graph.order:
        real[node_id].layer = layer_of[node_id]
        layers[layer_of[node_id]].append(real[node_id])

    segments = []
    for index, edge in forward:
        chain = [real[edge.src]]
        for level in range(layer_of[edge.src] + 1, layer_of[edge.dst]):
            dummy = _Node(("dummy", index, level), [""], "box", True)
            dummy.layer = level
            layers[level].append(dummy)
            chain.append(dummy)
        chain.append(real[edge.dst])
        for hop in range(len(chain) - 1):
            chain[hop].down.append(chain[hop + 1])
            chain[hop + 1].up.append(chain[hop])
            segments.append(
                _Segment(chain[hop], chain[hop + 1], edge, hop == 0, hop == len(chain) - 2)
            )

    _order_layers(layers)
    for layer in layers:
        for node in layer:
            node.asize = node.height if vertical else node.width
            node.csize = node.width if vertical else node.height
    _place_cross_axis(layers, 3 if vertical else 1)

    # Gap sizes and channel positions along the layer axis.
    extent_start, extent_size, gap_size = [], [], []
    by_gap = [[] for _ in range(count)]
    for segment in segments:
        by_gap[segment.src.layer].append(segment)
    cursor = 0
    for level in range(count):
        size = max(node.asize for node in layers[level])
        extent_start.append(cursor)
        extent_size.append(size)
        gap = 0
        if level < count - 1:
            gap = _plan_gap(by_gap[level], vertical)
        gap_size.append(gap)
        cursor += size + gap
    total_a = cursor - gap_size[-1]
    for level in range(count):
        for node in layers[level]:
            node.a = extent_start[level] + (extent_size[level] - node.asize) // 2
    for level in range(count - 1):
        base = extent_start[level] + extent_size[level] + 1
        offset = 0
        for group in _channel_groups(by_gap[level]):
            for segment in group:
                segment.channel = base + offset
            offset += _channel_size(group, vertical)

    total_c = max(node.c + node.csize for layer in layers for node in layer)
    label_room = max([display_width(e.label) for e in graph.edges] + [0]) + 3
    width = total_a if not vertical else total_c + label_room
    height = total_c if not vertical else total_a
    canvas = _Canvas(width, height)

    def xy(a, c):
        return (c, a) if vertical else (a, c)

    for layer in layers:
        for node in layer:
            if node.dummy:
                continue
            x, y = xy(node.a, node.c)
            canvas.box(x, y, node.width, node.height, node.lines, node.shape)

    for segment in segments:
        _draw_segment(canvas, segment, vertical, xy, extent_start, extent_size)

    notes = []
    for level in range(count - 1):
        for segment in by_gap[level]:
            if segment.first and segment.edge.label:
                if not _place_label(canvas, segment, vertical, xy, extent_start, extent_size):
                    notes.append(
                        "Label: {0} to {1}: {2}".format(
                            " ".join(graph.labels[segment.edge.src].split()),
                            " ".join(graph.labels[segment.edge.dst].split()),
                            segment.edge.label,
                        )
                    )
    for index in sorted(back):
        edge = graph.edges[index]
        src = " ".join(graph.labels[edge.src].split())
        dst = " ".join(graph.labels[edge.dst].split())
        text = "Loop back: {0} returns to {1}".format(src, dst)
        if edge.label:
            text += " ({0})".format(edge.label)
        notes.append(text)
    return canvas.text(), notes


def _label_width(segment):
    """Return the label width a segment needs, only for its first hop."""
    if segment.first and segment.edge.label:
        return display_width(segment.edge.label)
    return 0


def _channel_groups(segments):
    """Group elbow hops by source so one trunk line serves a whole fan-out.

    Groups are ordered so that nested edges cross as little as possible.
    """
    groups = {}
    for segment in segments:
        if segment.src.center() != segment.dst.center():
            groups.setdefault(segment.src.key, []).append(segment)

    def mean_target(group):
        return sum(s.dst.center() for s in group) / float(len(group))

    ordered = list(groups.values())
    down = [g for g in ordered if mean_target(g) > g[0].src.center()]
    up = [g for g in ordered if mean_target(g) <= g[0].src.center()]
    down.sort(key=lambda g: (-g[0].src.center(), -mean_target(g)))
    up.sort(key=lambda g: (g[0].src.center(), mean_target(g)))
    return down + up


def _channel_size(group, vertical):
    """Return the cells one trunk line and its edge labels need."""
    if vertical:
        return 1
    widest = max(_label_width(s) for s in group)
    return 1 + (widest + 1 if widest else 0)


def _plan_gap(segments, vertical):
    """Return how many cells the gap after a layer needs."""
    groups = _channel_groups(segments)
    straight = [s for s in segments if s.src.center() == s.dst.center()]
    labeled = [s for s in segments if _label_width(s)]
    if vertical:
        if groups:
            return 1 + len(groups) + 2 + (1 if labeled else 0)
        return 2 + (1 if labeled else 0)
    channels = sum(_channel_size(group, vertical) for group in groups)
    need = 1 + channels + 2 if groups else 0
    flat = max([_label_width(s) + 3 for s in straight] + [0])
    return max(4, need, flat)


def _segment_points(segment, extent_start, extent_size):
    """Return the polyline of one hop in (layer-axis, cross-axis) coordinates."""
    src, dst = segment.src, segment.dst
    cu, cv = src.center(), dst.center()
    if src.dummy:
        begin = extent_start[src.layer]
        end_of_src = begin
    else:
        begin = src.a + src.asize
        end_of_src = begin
    finish = dst.a - 1 if not dst.dummy else extent_start[dst.layer]
    points = [(end_of_src, cu)]
    if src.dummy:
        points.append((extent_start[src.layer] + extent_size[src.layer] - 1, cu))
    if cu != cv:
        points.append((segment.channel, cu))
        points.append((segment.channel, cv))
    points.append((finish, cv))
    cleaned = [points[0]]
    for point in points[1:]:
        if point != cleaned[-1]:
            cleaned.append(point)
    if len(cleaned) == 1:
        cleaned.append(cleaned[0])
    return cleaned


def _draw_segment(canvas, segment, vertical, xy, extent_start, extent_size):
    points = _segment_points(segment, extent_start, extent_size)
    mapped = [xy(a, c) for a, c in points]
    if len(mapped) > 1 and mapped[0] != mapped[-1]:
        canvas.line(mapped, segment.edge.dashed)
    if segment.last and segment.edge.arrow:
        last = mapped[-1]
        canvas.arrows[last] = ARROW_DOWN if vertical else ARROW_RIGHT


def _place_label(canvas, segment, vertical, xy, extent_start, extent_size):
    """Put an edge label on the first free spot beside the edge.

    Returns:
        True when the label was drawn, False when no free spot was found.
    """
    label = segment.edge.label
    length = display_width(label)
    points = _segment_points(segment, extent_start, extent_size)
    cu, cv = segment.src.center(), segment.dst.center()
    candidates = []
    if not vertical:
        if cu != cv:
            x = segment.channel + 1
            low, high = sorted((cu, cv))
            rows = sorted(range(low + 1, high), key=lambda r: abs(r - cv))
            candidates += [(x, r) for r in rows]
        else:
            start = points[0][0] + 1
            candidates += [(start + shift, cu - 1) for shift in range(0, 4)]
    else:
        x = cv + 2
        arrow_row = points[-1][0]
        rows = list(range(arrow_row - 1, points[0][0], -1))
        candidates += [(x, r) for r in rows]
        if cu != cv:
            candidates += [(cu + 2, r) for r in range(points[0][0] + 1, arrow_row)]
    for x, y in candidates:
        if canvas.is_free(x, y, length + 1):
            canvas.put_text(x, y, label)
            return True
    return False


def _fits(lines, width):
    return all(display_width(line) <= width for line in lines)


def render(source, width=DEFAULT_WIDTH):
    """Render Mermaid flowchart source as Unicode box art.

    The direction in the header is a preference. When the drawing is wider than
    `width`, the script tries the other direction and then narrower labels.

    Args:
        source: Mermaid text starting with `flowchart` or `graph`.
        width: Maximum output width in terminal cells.

    Returns:
        Diagram text, with a "Loop back" note per cycle edge.

    Raises:
        DiagramError: If the input is not a flowchart the script can draw.

    Examples:
        >>> print(render("flowchart LR\\n  A[Start] --> B[Stop]"))
        ╭───────╮    ╭──────╮
        │ Start │───►│ Stop │
        ╰───────╯    ╰──────╯
    """
    graph = parse(source)
    preferred = graph.direction == "TD"
    best = None
    for wrap in WRAP_STEPS:
        for vertical in (preferred, not preferred):
            lines, notes = _draw(graph, vertical, wrap)
            if best is None or _span(lines) < _span(best[0]):
                best = (lines, notes)
            if _fits(lines, width):
                return "\n".join(lines + notes)
    return "\n".join(best[0] + best[1])


def _span(lines):
    return max([display_width(line) for line in lines] + [0])


def main(argv=None):
    """Command-line entry point.

    Args:
        argv: Optional argument list, defaults to `sys.argv[1:]`.

    Returns:
        Process exit code: 0 on success, 2 for input that is not a flowchart.
    """
    parser = argparse.ArgumentParser(
        description="Render a Mermaid flowchart as terminal box art."
    )
    parser.add_argument("file", nargs="?", help="Mermaid file. Reads stdin if omitted.")
    parser.add_argument(
        "--width", type=int, default=DEFAULT_WIDTH, help="maximum output width in cells"
    )
    args = parser.parse_args(argv)
    if hasattr(sys.stdout, "reconfigure"):
        sys.stdout.reconfigure(encoding="utf-8")
        sys.stderr.reconfigure(encoding="utf-8")
    if args.file:
        with open(args.file, encoding="utf-8") as handle:
            source = handle.read()
    else:
        if hasattr(sys.stdin, "reconfigure"):
            sys.stdin.reconfigure(encoding="utf-8")
        source = sys.stdin.read()
    try:
        output = render(source, width=args.width)
    except DiagramError as error:
        sys.stderr.write("terminal-diagram: {0}\n".format(error))
        return 2
    sys.stdout.write(output + "\n")
    return 0


if __name__ == "__main__":
    sys.exit(main())
