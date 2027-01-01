---
layout: "doc"
title: "Branding"
source: "docs/admin/branding.md"
---

[Documentation](../) › [Administrator guide](./)

# Branding

**Setup › Branding** changes what the app looks like: its name, its logo, and
the colors everyone sees. We kept the list short on purpose. Anything else, such
as fonts, rounded corners, and the page and card colors, is a developer's job.
See [Theming, for developers](#theming-for-developers) below.

![The branding screen](../images/branding-setup.png)

## Changing the name and logo

**App name** appears in the browser tab, on the sign-in screen, and in the
navigation bar beside the MissionFlow logo. It can be up to 60 characters.

**Logo** replaces the name and the MissionFlow logo in the navigation bar. It
can be a PNG, JPEG, GIF, WebP, or SVG image, up to 512 KB (kilobytes). It sits on the navigation color,
so a wide image with a see-through background usually works best. MissionFlow
shrinks it to fit 40 pixels tall. The same image appears above the sign-in
form, on the page background, so check it in both places before you settle on
one.

MissionFlow stores the image in the database rather than on disk, so it
travels with your backups and needs no shared folder when the app runs on more
than one server.

The logo is also the browser tab's icon. MissionFlow fits it into a square
without stretching or cropping it, so a wide logo looks small there. The
Branding page shows a preview at the size a tab uses. When you upload an SVG,
MissionFlow also makes a PNG copy, for older browsers that can't show an SVG in
a tab.

To go back to the MissionFlow logo and the app's name, use **Remove logo**.

## Choosing colors

You choose two colors for each theme:

| | Where it shows |
| --- | --- |
| **Accent** | Buttons, links, highlights, and the active row in a list |
| **Navigation bar** | The bar down the left-hand side |

Everything else comes from the built-in light and dark themes, and you can't
change it here: page background, cards, borders, body text, and error red.
That's on purpose, so no combination you pick can produce gray text on a gray
card.

MissionFlow works out two things for you. It sets text on top of the accent to
black or white, whichever is readable, so a pale yellow accent gets dark text
without you thinking about it. The navigation bar's text does the same against
whatever color you give it.

**Start from a preset** fills in both themes at once. Adjust from there, or type
a hex color code (such as `#1a6b8f`) straight into the box beside each color
picker.

## Setting the light and dark themes

Every screen comes in both themes.

| Light | Dark |
| --- | --- |
| ![Light theme](../images/theme-light.png) | ![Dark theme](../images/theme-dark.png) |

**Default theme** decides what someone sees the first time they arrive:

- **Match the device** follows each person's own operating-system setting.
- **Light** or **Dark** starts everyone in that theme.

Anyone can then click the sun or moon in the top bar. Their browser remembers
that choice, and it overrides the default from then on. It belongs to the
browser, not the account, so the same person on a phone and a laptop chooses
separately.

Dark screens need a lighter accent than light ones, which is why each theme gets
its own pair. An accent picked for white cards usually disappears against a dark
one.

## Previewing your changes

The branding screen applies your changes as you make them, so you're looking at
the real thing rather than a sample. Nothing is saved until you click **Save**.
**Revert**, or leaving the page, puts back what was saved. Use the sun or moon
in the top bar while editing to check the other theme before saving.

Once saved, everyone picks the new look up the next time they load the app.

## Theming, for developers

The web app is built on [Bootstrap 5.3](https://getbootstrap.com/docs/5.3/),
so its buttons, form fields, tables, cards, alerts, and badges are Bootstrap's
own. One file, `web/src/theme.css`, sets the look as Bootstrap's CSS variables,
once for the light theme and once for the dark. A few of the light theme's
values, with the font changed to Inter as an example:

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
its CSS in place of Bootstrap's in `web/src/main.ts`. `theme.css` still loads
after it, so remove any values there that you want the theme to decide.

The accent and navigation colors are the exception. They stay under
**Setup › Branding**, so they can change without a rebuild. Bootstrap's
"primary" color follows the accent.

---

Next: [Languages](languages.html)
