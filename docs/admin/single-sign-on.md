[Documentation](../README.md) › [Administrator guide](README.md)

# Single sign-on

Letting people sign in with your organization's identity provider, and giving
them the right profile from their groups.

## What it does

**Setup › Single sign-on.** MissionFlow can sign people in with any identity
provider (IdP) that speaks OpenID Connect (OIDC), such as Microsoft Entra ID,
Okta, Google Workspace, Keycloak, or Authentik. The sign-in page then shows a
**Sign in with** button for each provider that's on, beside the email and
password form. Passwords keep working for everyone.

At every sign-in through a provider, MissionFlow:

1. Checks the provider's answer: its signature, issuer, audience, expiry, and
   the one-time values it sent along with the person.
2. Finds the person's account, links one by email, or makes one.
3. Gives them the profile your rules pick from their groups.
4. Brings their name and email up to date from the provider.

Opening this page needs the **Users and access**
[admin permission type](users-and-profiles.md#admin-permission-types).
**Oversight** can look without changing anything.

## Adding a provider

1. In your identity provider, make an app (a "client") for MissionFlow, of
   the web or confidential kind, using the authorization code flow.
2. In MissionFlow, click **Add a provider** and type a **Display name**. It
   goes on the button, and its short form goes in the redirect URI.
3. Copy the **Redirect URI** into the provider's app.
4. Fill in the **Issuer URL**, **Client ID** and **Client secret** the
   provider gives you.
5. Add your **profile rules** and pick a **Default profile**. See
   [Profile rules](#profile-rules).
6. Type your password and a two-step code, and click **Save**.
7. Click **Test sign-in**, then turn on **Enabled** once the test shows what
   you expect.

Saving checks that the issuer answers. Every administrator is emailed when a
provider is added, changed, or removed, and it's in the
[audit log](audit-log.md). Saving needs an email account under
[Setup › Email](email.md) for those emails, and the server's encryption key,
which keeps the client secret sealed.

### Fields

| Field | Required | What it is |
| --- | --- | --- |
| Display name | Yes | Shown on the sign-in button |
| Issuer URL | Yes | The provider's address. MissionFlow reads the rest from its discovery document |
| Client ID | Yes | From the provider's app |
| Client secret | Yes | From the provider's app. Shown as set once saved, never again |
| Profile rules | Yes, at least one | See [Profile rules](#profile-rules) |
| Default profile | Yes | For anyone whose provider sends no groups. It can't open Setup |
| Trust the identity provider for two-step sign-in | On by default | On, people skip MissionFlow's own code. Off, they're asked for it when their profile requires it |
| Group claim name | No | Where groups are read from. `groups` when empty |
| Allowed email domains | No | Comma-separated. Empty lets in any verified email |
| Enabled | Off by default | Off, the button isn't shown and nobody can sign in with it |

Under **Advanced**:

| Field | What it is |
| --- | --- |
| Extra scopes | Sent as well as `openid email profile`, separated by spaces |
| Authorization URL, Token URL, Keys (JWKS) URL | For a provider with no discovery document. Each one given replaces what discovery says |
| Extra authorization parameters | One `key=value` per line, such as `prompt=select_account`. MissionFlow's own, such as `state` and `scope`, can't be changed |

## Profile rules

Each rule lists one or more of the provider's groups and a profile. At every
sign-in, MissionFlow checks the rules from the top, and the first rule that
lists any of the person's groups sets their profile.

| Order | Groups (any of) | Profile |
| --- | --- | --- |
| 1 | program-admin, site-director | Program Admin |
| 2 | program-staff, case-managers | Program Staff |
| 3 | volunteers | Volunteer |

Someone in both `program-staff` and `program-admin` matches rule 1 and gets
Program Admin. Drag the rules, or use the arrows, to change their order.

- **No groups sent at all:** the person gets the **Default profile**.
- **Groups sent, but no rule matches:** they're turned away with "Your account
  isn't set up for MissionFlow yet. Ask your administrator."
- **Rules win at every sign-in.** A profile you change by hand under
  [Setup › Users](users-and-profiles.md) goes back to the rules' choice the
  next time that person signs in. Change the rules or their groups instead.
- A rule may give a profile that opens Setup, the Admin profile included.
  Giving one needs the **Profiles** admin permission type. The last active
  administrator is never moved off the Admin profile by a rule.

> **Check what your provider sends.** Groups are matched exactly, case
> included. Some providers send group IDs instead of names: Microsoft Entra,
> for one, sends each group's object ID by default. Some send no groups until you add a groups claim or scope to the app.
> Run **Test sign-in** first, and copy the values it shows into your rules.

## Test sign-in

**Test sign-in** opens the provider in a new tab, as if you were signing in,
but starts no session and changes no account. When you come back, the page
shows:

- The groups the provider sent, each with a **Copy** button.
- Which rule matched first, and the profile it gives.
- Whether a real sign-in would work, or why it would be turned away.
- Everything else the provider sent.

It works while the provider is still off.

## Who gets in

When the provider vouches for someone, MissionFlow looks for their account in
this order:

1. An account already linked to that provider and the provider's permanent ID
   for the person.
2. An active account with the same email and no link yet. It's linked now.
   The provider must say the email is verified, and its domain must be one you
   allow.
3. Otherwise, a new account, with the provider's name and email. It gets a
   password nobody knows. If you later move the person to passwords, they set
   their own with **Forgot your password?**

People are turned away when their account is turned off, their email is
linked to another sign-in already, or their email isn't verified or allowed.
Each refusal is in the [audit log](audit-log.md), and the password form keeps
working for them.

Changing a provider's issuer asks you to confirm, then unlinks everyone who
signed in with the old one. Removing a provider unlinks them too. Their
accounts stay, and they're linked again by email the next time they sign in.

## Worth knowing

- Signing out ends only the MissionFlow session, not the one with your
  provider.
- Turning someone off at the provider stops new sign-ins. It doesn't end a
  session they already have: turn off their account in MissionFlow too.
- The desktop app can't offer single sign-on: the provider needs a web
  address to send people back to.
