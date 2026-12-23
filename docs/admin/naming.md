---
layout: "doc"
title: "Naming rules"
source: "docs/admin/naming.md"
---

[Documentation](../) › [Administrator guide](./)

# Naming rules

Words the product reserves, and the reasoning behind them.

MissionFlow reserves some words, so one word never means two things on the
same screen. Keep to them when you name objects, fields, and views.

- **Group** is the record type holding families and organizations. Don't reuse
  it, except in **user group**: a set of users that
  [access rules](access-rules.html) share records with. Say "user group" in full
  wherever it could be mistaken for the record type. *Users* who share the same
  access share a **profile**. The view setting
  that gathers rows under headings is **Summarize by**.
- **Initiative**, not Program. "Program" already means the services you run in
  most mission-driven organizations.
- **Interaction** is past tense, and **Task** is future tense.
- An object's API name is permanent. A field's can be
  [renamed](changing-a-live-schema.html), but integrations that use the old name
  then need changing by hand. Choose plain API names that will still fit in five
  years, and let labels follow whatever words your
  organization actually uses.

---

Back to the [Administrator guide](./)
