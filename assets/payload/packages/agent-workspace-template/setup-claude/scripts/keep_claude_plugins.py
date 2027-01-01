"""Keep the user's plugin choices when `settings.json` is replaced."""

import json
import os

KEYS = ("enabledPlugins", "extraKnownMarketplaces")


def read_plugins(path):
    """Return the plugin settings of an existing `settings.json`.

    Args:
        path (str): Settings file that is about to be replaced.

    Returns:
        dict: The plugin keys found, empty when there is nothing to keep.

    Raises:
        RuntimeError: If the file is not empty and is not a JSON object, so the
            plugin choices in it cannot be read.
    """
    if not os.path.isfile(str(path)):
        return {}
    try:
        with open(str(path), encoding="utf-8-sig") as handle:
            content = handle.read()
        settings = json.loads(content) if content.strip() else {}
        if not isinstance(settings, dict):
            raise ValueError("the file does not hold a JSON object")
    except ValueError as error:
        raise RuntimeError(
            "Invalid JSON settings file {0}: {1}. Fix or delete it, then run the setup again.".format(
                path, error
            )
        )
    return dict((key, settings[key]) for key in KEYS if key in settings)


def restore_plugins(path, kept):
    """Write the kept plugin settings into the newly installed `settings.json`.

    Args:
        path (str): Installed settings file.
        kept (dict): Result of `read_plugins`.
    """
    if not kept:
        return
    with open(str(path), encoding="utf-8") as handle:
        settings = json.load(handle)
    settings.update(kept)
    text = json.dumps(settings, indent=2, ensure_ascii=False) + "\n"
    with open(str(path), "w", encoding="utf-8") as handle:
        handle.write(text)
