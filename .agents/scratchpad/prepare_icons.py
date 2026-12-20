"""Prepare launcher icon variants from assets/icon/alarm-clock.png.

Outputs (originals left untouched):
- alarm-clock-adaptive-foreground.png: 1024x1024 transparent, artwork at 60%
  width centered (fits Android's adaptive-icon safe zone)
- alarm-clock-full.png: 1024x1024 opaque on the app seed color, artwork at
  78% width centered (iOS AppIcon forbids alpha; legacy Android masks)
"""
from PIL import Image

SRC = "apps/pi_alarm_clock_mobile/assets/icon/alarm-clock.png"
OUT_DIR = "apps/pi_alarm_clock_mobile/assets/icon"
SEED = (0x45, 0x6B, 0x85, 0xFF)
CANVAS = 1024

img = Image.open(SRC).convert("RGBA")
bbox = img.getbbox()
art = img.crop(bbox)
print(f"source {img.size}, opaque bbox {bbox}, cropped {art.size}")


def scaled_to_width(image, width):
    ratio = width / image.width
    return image.resize(
        (width, round(image.height * ratio)), Image.LANCZOS
    )


def centered(canvas_size, image):
    return (
        (canvas_size - image.width) // 2,
        (canvas_size - image.height) // 2,
    )


# Adaptive foreground: transparent canvas, artwork inside the safe zone.
fg_art = scaled_to_width(art, round(CANVAS * 0.60))
fg = Image.new("RGBA", (CANVAS, CANVAS), (0, 0, 0, 0))
fg.paste(fg_art, centered(CANVAS, fg_art), fg_art)
fg.save(f"{OUT_DIR}/alarm-clock-adaptive-foreground.png")
print(f"foreground: art {fg_art.size} on {CANVAS}px transparent canvas")

# Full opaque icon: seed-color background (iOS rejects alpha icons).
full_art = scaled_to_width(art, round(CANVAS * 0.78))
full = Image.new("RGBA", (CANVAS, CANVAS), SEED)
full.paste(full_art, centered(CANVAS, full_art), full_art)
full.convert("RGB").save(f"{OUT_DIR}/alarm-clock-full.png")
print(f"full: art {full_art.size} on {CANVAS}px seed background")
