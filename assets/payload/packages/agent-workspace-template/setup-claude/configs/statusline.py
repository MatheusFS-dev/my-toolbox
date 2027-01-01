#!/usr/bin/env python3
"""Render a Codex-style statusline for Claude Code and Antigravity CLI.

Output shape: ``<model> <effort> · Context N% used · 5h N% left · weekly N% left``.
"""

import json
import os
import sys
import time

RATE_WINDOWS = ("five_hour", "seven_day")

MODEL_COLOR = "1;38;5;187"
CONTEXT_COLOR = "38;5;216"
LIMIT_COLOR = "38;5;175"
SEPARATOR_COLOR = "38;5;244"
SEPARATOR = " · "


def _value(payload, *keys):
    """Return a nested mapping value, or None when any key is unavailable."""
    value = payload
    for key in keys:
        if not isinstance(value, dict):
            return None
        value = value.get(key)
    return value


def _percent(value):
    """Return a rounded percentage clamped to 0-100, or None when invalid."""
    try:
        return max(0, min(100, int(float(value) + 0.5)))
    except (TypeError, ValueError):
        return None


def _remaining_percent(bucket):
    """Return remaining quota from a used-percentage or remaining-fraction bucket."""
    used = _percent(_value(bucket, "used_percentage"))
    if used is not None:
        return 100 - used
    try:
        return _percent(float(_value(bucket, "remaining_fraction")) * 100)
    except (TypeError, ValueError):
        return None


def _agy_bucket(quota, family, period):
    """Return the AGY quota bucket for a model family and period, or None.

    AGY reports one bucket pair per model family (``gemini-5h``,
    ``gemini-weekly``, ``3p-5h``, ``3p-weekly``). Picking the wrong family
    shows another family's unused quota, so the family must match the model.
    """
    if not isinstance(quota, dict):
        return None
    markers = ("5h", "five", "hour") if period == "five_hour" else ("weekly", "week", "7d")
    for name, bucket in quota.items():
        lowered = str(name).lower()
        is_gemini = lowered.startswith("gemini")
        if is_gemini == (family == "gemini") and any(m in lowered for m in markers):
            return bucket
    return None


def _cache_path():
    """Return the rate-limit cache path, next to this script by default."""
    override = os.environ.get("STATUSLINE_CACHE_FILE")
    if override:
        return override
    return os.path.join(os.path.dirname(os.path.abspath(__file__)), "statusline-cache.json")


def _load_cache(path):
    """Return cached rate-limit windows that have not reset yet.

    A missing or unreadable cache yields an empty mapping, because the
    statusline must keep rendering without it.
    """
    try:
        with open(path) as handle:
            cached = json.load(handle)
    except (OSError, ValueError):
        return {}
    if not isinstance(cached, dict):
        return {}
    now = time.time()
    fresh = {}
    for name in RATE_WINDOWS:
        bucket = cached.get(name)
        try:
            if _percent(_value(bucket, "used_percentage")) is not None and float(bucket["resets_at"]) > now:
                fresh[name] = bucket
        except (KeyError, TypeError, ValueError):
            continue
    return fresh


def _store_cache(path, rate_limits):
    """Persist reported rate-limit windows, ignoring write failures."""
    windows = {}
    for name in RATE_WINDOWS:
        bucket = _value(rate_limits, name)
        if _percent(_value(bucket, "used_percentage")) is not None and _value(bucket, "resets_at") is not None:
            windows[name] = {
                "used_percentage": bucket["used_percentage"],
                "resets_at": bucket["resets_at"],
            }
    if not windows:
        return
    merged = _load_cache(path)
    merged.update(windows)
    try:
        temporary = "{0}.{1}.tmp".format(path, os.getpid())
        with open(temporary, "w") as handle:
            json.dump(merged, handle)
        os.replace(temporary, path)
    except OSError:
        pass


def _model_label(payload):
    """Return ``<model> <effort>`` with the effort written once, lowercase."""
    model = _value(payload, "model", "display_name") or _value(payload, "model", "id")
    if not model:
        return None
    effort = _value(payload, "effort", "level") or _value(payload, "model", "effort")
    if not effort:
        return str(model)
    effort = str(effort).lower()
    suffix = " ({0})".format(effort)
    if str(model).lower().endswith(suffix):
        model = str(model)[: -len(suffix)]
    return "{0} {1}".format(model, effort)


def _paint(text, color, enabled):
    """Wrap text in an ANSI color sequence when colors are enabled."""
    if not enabled:
        return text
    return "\x1b[{0}m{1}\x1b[0m".format(color, text)


def format_statusline(payload, color=False, cache_path=None):
    """Format model, effort, context, and remaining rate limits.

    Segments without data are omitted.

    Args:
        payload: Statusline JSON emitted by Claude Code or Antigravity CLI.
        color: Wrap each segment in the Codex-like ANSI palette when True.
        cache_path: File that remembers Claude's last reported rate limits,
            because Claude Code omits them until the first API response.
            Caching is skipped when None.

    Returns:
        str: One compact, human-readable statusline.
    """
    segments = []

    model = _model_label(payload)
    if model:
        segments.append(_paint(model, MODEL_COLOR, color))

    context = _percent(_value(payload, "context_window", "used_percentage"))
    if context is None and isinstance(_value(payload, "context_window"), dict):
        context = 0  # Claude Code sends null until the first message is sent
    if context is not None:
        segments.append(_paint("Context {0}% used".format(context), CONTEXT_COLOR, color))

    rate_limits = _value(payload, "rate_limits")
    if cache_path and _value(payload, "quota") is None:
        _store_cache(cache_path, rate_limits)
        rate_limits = dict(_load_cache(cache_path), **(rate_limits if isinstance(rate_limits, dict) else {}))
    five_hour = _remaining_percent(_value(rate_limits, "five_hour"))
    weekly = _remaining_percent(_value(rate_limits, "seven_day"))
    quota = _value(payload, "quota")
    if quota is not None:
        model_id = str(_value(payload, "model", "id") or _value(payload, "model", "display_name") or "")
        family = "gemini" if model_id.lower().startswith("gemini") else "3p"
        if five_hour is None:
            five_hour = _remaining_percent(_agy_bucket(quota, family, "five_hour"))
        if weekly is None:
            weekly = _remaining_percent(_agy_bucket(quota, family, "seven_day"))
    if five_hour is not None:
        segments.append(_paint("5h {0}% left".format(five_hour), LIMIT_COLOR, color))
    if weekly is not None:
        segments.append(_paint("weekly {0}% left".format(weekly), LIMIT_COLOR, color))

    return _paint(SEPARATOR, SEPARATOR_COLOR, color).join(segments)


def main():
    """Read one JSON payload from standard input and print its statusline."""
    try:
        payload = json.load(sys.stdin)
    except ValueError:
        payload = {}
    color = "NO_COLOR" not in os.environ
    sys.stdout.write(format_statusline(payload, color, _cache_path()) + "\n")


if __name__ == "__main__":
    main()
