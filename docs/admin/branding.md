[Documentation](../README.md) › [Administrator Guide](README.md) › Branding

# Branding

**Setup → Branding** changes what the app looks like: its name, its logo, and
the colours everyone sees. It is deliberately a short list. Anything beyond it —
different fonts, corner radius, the page and card colours — is a developer's
job: see [Theming](#theming-for-developers) below.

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

## Theming, for developers

The web app is built on [Bootstrap 5.3](https://getbootstrap.com/docs/5.3/),
so its buttons, form fields, tables, cards, alerts and badges are Bootstrap's
own. The look is set in one file, `web/src/theme.css`, as Bootstrap's CSS
variables — once for the light theme and once for the dark:

```css
:root, [data-bs-theme="light"] {
  --bs-body-font-family: "Inter", sans-serif;
  --bs-body-bg: #ffffff;        /* cards, tables, fields */
  --bs-tertiary-bg: #f4f6f9;    /* the page behind them */
  --bs-border-radius: 6px;
}
```

Change those values and rebuild (`make build-web`). To use a ready-made
Bootstrap theme such as one from [Bootswatch](https://bootswatch.com/), import
its CSS in place of Bootstrap's in `web/src/main.ts`; `theme.css` still loads
after it, so remove any values there you want the theme to decide.

The accent and navigation colours are the exception: they stay under
**Setup → Branding**, so they can change without a rebuild. Bootstrap's
"primary" colour follows the accent.

---

Next: [Users and profiles](users-and-profiles.md)
