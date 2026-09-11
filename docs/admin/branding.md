[Documentation](../README.md) › [Administrator Guide](README.md) › Branding

# Branding

**Setup → Branding** changes what the app looks like: its name, its logo, and
the colours everyone sees. It is deliberately a short list. Anything beyond it —
different fonts, new layouts, a redesigned sign-in page — means editing
`web/src/styles.css` and rebuilding, which is a developer's job.

![The branding screen](../images/branding-setup.png)

## Name and logo

**App name** appears in the browser tab, on the sign-in screen, and in the
navigation bar whenever there is no logo. Up to 60 characters.

**Logo** replaces the name in the navigation bar. PNG, JPEG, GIF, WebP or SVG,
up to 512 KB. It sits on the navigation colour, so a wide image with a
transparent background usually works best; it is scaled to fit 40 pixels tall.
The same image appears above the sign-in form, on the page background — worth a
glance in both places before you settle on one.

The image is stored in the database rather than on disk, so it travels with your
backups and needs no shared folder when the app runs on more than one server.

To go back to the name alone, use **Remove logo**.

## Colours

You choose two colours per theme:

| | Where it shows |
| --- | --- |
| **Accent** | Buttons, links, highlights, the active row in a list |
| **Navigation bar** | The bar down the left-hand side |

Everything else — page background, cards, borders, body text, error red — comes
from the built-in light and dark bases and cannot be changed from here. That is
on purpose: no combination you pick can produce grey text on a grey card.

Two things are worked out for you. Text on top of the accent is set to black or
white, whichever is readable, so a pale yellow accent gets dark text without you
thinking about it. The navigation bar's text does the same against whatever
colour you give it.

**Start from a preset** fills both themes in at once. Adjust from there, or type
a hex value straight into the box beside each colour picker.

## Light and dark

Every screen exists in both themes.

| Light | Dark |
| --- | --- |
| ![Light theme](../images/theme-light.png) | ![Dark theme](../images/theme-dark.png) |

**Default theme** decides what someone sees the first time they arrive:

- **Match the device** follows each person's own operating-system setting.
- **Light** or **Dark** starts everyone in that theme.

Anyone can then click the sun or moon in the top bar, and that choice is
remembered in their browser and overrides the default from then on. It is per
browser, not per account — the same person on a phone and a laptop chooses
separately.

Dark screens need a lighter accent than light ones, which is why each theme gets
its own pair. An accent picked for white cards usually disappears against a dark
one.

## Previewing

The branding screen applies your changes live as you make them, so you are
looking at the real thing rather than a swatch. Nothing is stored until you
press **Save**; **Revert** — or simply leaving the page — puts back what was
saved. Use the sun or moon in the top bar while editing to check the other theme
before saving.

Once saved, everyone picks the new look up the next time they load the app.

---

Next: [Users and profiles](users-and-profiles.md)
