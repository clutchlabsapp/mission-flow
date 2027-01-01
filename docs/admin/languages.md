---
layout: "doc"
title: "Languages"
source: "docs/admin/languages.md"
---

[Documentation](../) › [Administrator guide](./)

# Languages

People can read MissionFlow in different languages. It comes with English,
Spanish, French, and Chinese, and you can add any other language that is
written left to right. Nothing changes until you switch one on.

Besides administrators, people whose profile has the **Look and navigation**
[admin permission type](users-and-profiles.html#admin-permission-types) can use
both screens.

## Offering a language

1. Go to **Setup › Languages**.
2. To add one that isn't listed, choose it under **Add a language**. If it
   isn't among the choices either, pick **Another, by its code** and type its
   code, such as `sw` or `pt-br`.
3. Select **People may choose it** when its words are good enough, and save.

**Start people in** is what someone sees before they choose. Left alone, each
person's browser decides. People choose for themselves under **My account**, and
someone with the **Users and access** admin permission type can choose for them.

Any word a language is missing shows in English.

![Setup › Languages: each language with how many of its words are written, and whether people may choose it](../images/languages-setup.png)

The names your organization gave things, such as fields, stay as they are until
you write them in the other language too:

![A person's page with the menus and buttons in Spanish and the field names in English](../images/language-spanish.png)

## Writing a language's words

**Setup › Translations** lists the app's words and the names in your own setup,
such as objects, fields and choices. It starts with the words that need work:
not yet written, not checked, or written before the English changed. Several
people can write at once, because only the words you changed are saved.

Keep anything in curly braces, such as `{count}`, as it is. The app fills it in.

To work in a spreadsheet, or send the words to a translator:

1. Click **Export to a file**.
2. Fill in the **Translation** column. Put `yes` under **Checked** for words
   someone fluent has read.
3. Click **Import a file**, look the words over, and save.

The Spanish, French, and Chinese that come with MissionFlow were translated by
machine. Have someone fluent read them before you rely on them.

## Sending email in each language

Password emails are in the language the person chose, or else the one the page
they asked from was in. Their words are under **Setup › Translations** with the
rest. A form's confirmation email is sent as you wrote it.

## What it costs to offer more languages

With English alone, the app never downloads another language. Otherwise a
browser downloads only the language its reader uses, keeps the words you wrote
until they sign out, and asks again only when you change them.

---

Next: [Naming rules](naming.html)
