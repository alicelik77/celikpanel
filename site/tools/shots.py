"""Makes the home page's WebP screens from the panel captures.

    python site/tools/shots.py <desktop captures> <phone captures>

The captures are the PNG files of web/tools/browser-inspect's `sitehome` run
(batch 42), taken at twice the drawn size. Each becomes
download-portal/assets/shots/<name>-<lang>-light.webp (drawn size), -2x.webp
(as captured) and, for the screens the page also shows on a phone, -phone.webp
(the interface's phone layout, as captured; the first one is cut shorter).
Nothing is drawn over or changed. The sizes printed go into site.go's `parts`.
Needs Pillow.
"""
import pathlib
import sys

from PIL import Image

# the capture's name: the name of the file on the site
NAMES = {"overview": "overview", "apps": "apps", "mail": "mail", "copy": "copy",
         "backups": "backups", "security": "security", "databases": "data"}
# the phone cuts, and the height each is cut to (None: as captured)
PHONE = {"overview": 1040, "apps": None}
OUT = pathlib.Path(__file__).resolve().parents[2] / "download-portal" / "assets" / "shots"

desktop, phone = (pathlib.Path(argument) for argument in sys.argv[1:3])
for name, shown in NAMES.items():
    for lang in ("en", "tr"):
        whole = Image.open(desktop / f"home-{name}-{lang}-light.png").convert("RGB")
        small = Image.open(phone / f"home-{name}-{lang}-light.png").convert("RGB")
        small = small.crop((0, 0, small.width, PHONE.get(shown) or small.height))
        whole = whole.crop((0, 0, whole.width // 2 * 2, whole.height // 2 * 2))
        drawn = whole.resize((whole.width // 2, whole.height // 2), Image.LANCZOS)
        cuts = [(drawn, ""), (whole, "-2x")] + ([(small, "-phone")] if shown in PHONE else [])
        for image, suffix in cuts:
            image.save(OUT / f"{shown}-{lang}-light{suffix}.webp", quality=68 if image.width > 2400 else 84, method=6)
        print(f'"{shown}-{lang}": {{{drawn.width}, {drawn.height}, {small.width if shown in PHONE else 0}, {small.height if shown in PHONE else 0}}},')
