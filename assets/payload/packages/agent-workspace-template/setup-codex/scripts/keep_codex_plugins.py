"""Keep the user's plugin tables when `config.toml` is replaced."""

import os

SECTIONS = ("plugins", "marketplaces")


def _table_key(line, parse):
    """Return the key path of a TOML table header line.

    Args:
        line (str): One line of a TOML file.
        parse (callable): TOML text parser that raises ValueError.

    Returns:
        tuple: Keys of the table, or None when the line is not a header.
    """
    if not line.lstrip().startswith("["):
        return None
    try:
        table = parse(line)
    except ValueError:
        return None
    path = []
    while isinstance(table, dict) and len(table) == 1:
        (key, table), = table.items()
        path.append(key)
        if isinstance(table, list):
            table = table[0]
    return tuple(path) or None


def _plugin_tables(text, parse):
    """Split TOML text into its plugin tables and everything else.

    Args:
        text (str): TOML file contents.
        parse (callable): TOML text parser that raises ValueError.

    Returns:
        tuple: A list of (key path, block) pairs, and the remaining text.
    """
    tables, rest, current = [], [], None
    for line in text.splitlines(True):
        key = _table_key(line, parse)
        if key:
            current = None
            if len(key) > 1 and key[0] in SECTIONS:
                current = [key, []]
                tables.append(current)
        (rest if current is None else current[1]).append(line)
    return [(key, "".join(block).rstrip() + "\n") for key, block in tables], "".join(rest)


def keep_plugin_tables(config_path, rendered, parse):
    """Carry the installed plugin tables into the new configuration.

    A table the user already has replaces the packaged one, so a disabled
    plugin stays disabled.

    Args:
        config_path (str): Configuration that is about to be replaced.
        rendered (str): New configuration text.
        parse (callable): TOML text parser that raises ValueError.

    Returns:
        str: `rendered`, with the existing plugin and marketplace tables.

    Raises:
        RuntimeError: If the existing file is not valid TOML, or its tables
            cannot be combined with the new configuration.
    """
    if not os.path.isfile(str(config_path)):
        return rendered
    try:
        with open(str(config_path), encoding="utf-8-sig") as handle:
            existing = handle.read()
        parse(existing)
    except ValueError as error:
        raise RuntimeError(
            "Invalid TOML in existing file {0}: {1}. Fix or delete it, then run the setup again.".format(
                config_path, error
            )
        )
    kept = _plugin_tables(existing, parse)[0]
    if not kept:
        return rendered
    keys = set(key for key, _ in kept)
    packaged, rest = _plugin_tables(rendered, parse)
    blocks = [block for key, block in packaged if key not in keys]
    blocks.extend(block for _, block in kept)
    merged = rest.rstrip() + "\n\n" + "\n".join(blocks)
    try:
        parse(merged)
    except ValueError as error:
        raise RuntimeError(
            "Cannot keep the plugin tables of {0}: {1}. Fix or delete it, then run the setup again.".format(
                config_path, error
            )
        )
    return merged
