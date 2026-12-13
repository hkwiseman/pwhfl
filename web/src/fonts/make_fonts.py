# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

"""Build the trimmed, renamed web fonts in this folder from the Lato sources.

Usage (fontTools 4.55, brotli 1.1):
    python3 make_fonts.py /path/to/folder/with/Lato-*.ttf

Trimming the fonts makes them a "Modified Version" under the SIL Open Font
License, and the license reserves the name "Lato" for unmodified copies.
So this script renames every name-table entry from "Lato" to "Rink Sans".
The copyright notice (name ID 0) and license entries (13, 14) stay as they are.
"""

import sys
from pathlib import Path

from fontTools import subset
from fontTools.ttLib import TTFont

NEW_FAMILY = "Rink Sans"
NEW_POSTSCRIPT = "RinkSans"
UNICODES = (
    "U+0000-00FF,U+0131,U+0152-0153,U+2013-2014,U+2018-201E,"
    "U+2022,U+2026,U+2032-2033,U+2212"
)
FEATURES = ["kern", "liga", "tnum", "lnum", "case"]
FACES = {"Regular": "400", "Medium": "500", "Bold": "700", "Italic": "400-italic"}
KEEP_IDS = {0, 13, 14}  # copyright, license description, license URL


def rename(font: TTFont) -> None:
    for record in font["name"].names:
        if record.nameID in KEEP_IDS:
            continue
        text = record.toUnicode()
        if record.nameID == 6:  # PostScript name: no spaces allowed
            text = text.replace("Lato", NEW_POSTSCRIPT)
        else:
            text = text.replace("Lato", NEW_FAMILY)
        record.string = text


def main(src_dir: str) -> None:
    out_dir = Path(__file__).resolve().parent
    for style, suffix in FACES.items():
        options = subset.Options()
        options.flavor = "woff2"
        options.layout_features = FEATURES
        # fontTools keeps only name IDs 0-6 by default; keep the license too.
        options.name_IDs = sorted(set(range(7)) | KEEP_IDS)
        font = TTFont(Path(src_dir) / f"Lato-{style}.ttf")
        subsetter = subset.Subsetter(options)
        subsetter.populate(unicodes=subset.parse_unicodes(UNICODES))
        subsetter.subset(font)
        rename(font)
        leftover = [
            r.nameID for r in font["name"].names
            if r.nameID not in KEEP_IDS and "Lato" in r.toUnicode()
        ]
        missing = KEEP_IDS - {r.nameID for r in font["name"].names}
        if missing:
            sys.exit(f"{style} lost name IDs {sorted(missing)}")
        if leftover:
            sys.exit(f"Lato still named in {style}: name IDs {leftover}")
        font.flavor = "woff2"
        font.save(out_dir / f"rink-sans-{suffix}.woff2")


if __name__ == "__main__":
    main(sys.argv[1])
