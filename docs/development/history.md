---
layout: "doc"
title: "Why MissionFlow is built this way"
source: "docs/development/history.md"
---

[Documentation](../) › Development

# Why MissionFlow is built this way

This page explains the main design choices, using the reasons in the commit
messages. The links go to the commits. [Architecture](architecture.html)
describes how each part works today, and
[Reading the code](reading-the-code.html) says where to find it.

## Storing object definitions as data

An object's definition is one JSON document in the database. When an
administrator adds a field, MissionFlow updates that document, and the next
page load uses it. Nobody writes a migration or restarts the server.

Because every record is stored as JSON in one table, the database doesn't know
a field's type and can't index it by itself. MissionFlow handles both. Early
on, saving a record with a unique field read every record of that object, which
took 11 seconds at 50,000 records. We replaced that with one indexed query
([aeab08c](https://github.com/clutchlabsapp/mission-flow/commit/aeab08c)). Administrators can also mark a field as indexed ([3bc8b13](https://github.com/clutchlabsapp/mission-flow/commit/3bc8b13)).

A formula can read through up to three lookups, such as from a person to their
group to its city. It checks permissions at each one, so it shows a blank
instead of a value the reader isn't allowed to see ([c7cb67a](https://github.com/clutchlabsapp/mission-flow/commit/c7cb67a)). Formula values
aren't stored, so the database can't filter or sort by them. When a view does,
the server reads up to 20,000 records and works out the formulas itself
([7ac266c](https://github.com/clutchlabsapp/mission-flow/commit/7ac266c)). Roll-ups are stored, and recounted in the same transaction as the
record that changed ([e3e1c9c](https://github.com/clutchlabsapp/mission-flow/commit/e3e1c9c)).

## Sending every record change through one service

`records.Service` makes every record change in one transaction, along with its
log entries. If the save fails, nothing is logged. There are three logs:

- The event feed tells other systems what changed. It's deleted after a few
  days ([310b8ff](https://github.com/clutchlabsapp/mission-flow/commit/310b8ff)).
- Field history keeps each record's old values permanently ([adc56b4](https://github.com/clutchlabsapp/mission-flow/commit/adc56b4)).
- The audit log keeps what administrators do, such as changing a profile
  ([03316c7](https://github.com/clutchlabsapp/mission-flow/commit/03316c7)).

Other systems ask the feed for changes, so an integration needs one connection
and MissionFlow doesn't have to send webhooks. The feed runs five seconds
behind by default. Two saves can finish in a different order from their event
numbers, and without the delay a reader could miss one.

An API token acts as a user and has that user's profile. That way the
permission checks we already had apply to integrations too ([a69ba37](https://github.com/clutchlabsapp/mission-flow/commit/a69ba37)).

## Using one saved view for lists, reports, and dashboards

Lists and reports used to be separate features that ran the same kind of query.
We combined them into one saved view ([7573937](https://github.com/clutchlabsapp/mission-flow/commit/7573937)). Dashboard tiles draw views
([c3e928b](https://github.com/clutchlabsapp/mission-flow/commit/c3e928b)), and views can also report on form entries ([8dd1d0e](https://github.com/clutchlabsapp/mission-flow/commit/8dd1d0e)).

Forms are stored apart from objects, so editing a form doesn't change an
object. The browser calculates answers while someone fills in a form. The
server calculates them again when the form is sent, and saves its own result.

## Running as one program

MissionFlow supports SQLite and Postgres, and the tests run on both
([5c26507](https://github.com/clutchlabsapp/mission-flow/commit/5c26507)). SQLite is the default because it needs no separate database server
([48dab5c](https://github.com/clutchlabsapp/mission-flow/commit/48dab5c)). The server creates and updates its own tables when it starts, so
the separate setup containers are gone ([42e9519](https://github.com/clutchlabsapp/mission-flow/commit/42e9519)).

Uploaded files are stored in the database. A file attached to 40 records is
stored once ([4bfca38](https://github.com/clutchlabsapp/mission-flow/commit/4bfca38)). A backup of the database includes the files, but not
the encryption key, which has to be saved separately.

The desktop app starts the same server and shows it in a window ([368c9f3](https://github.com/clutchlabsapp/mission-flow/commit/368c9f3),
[f4c8184](https://github.com/clutchlabsapp/mission-flow/commit/f4c8184)).

Encrypted fields are encrypted before they're written to the database, so they
can't be searched, sorted, or filtered. If the encryption key is missing or
wrong, the server refuses to start. Otherwise it could save new values under
the wrong key ([9ad6891](https://github.com/clutchlabsapp/mission-flow/commit/9ad6891)).

## Limiting what plugins can do

A plugin is code written by someone else. Each call runs in a new JavaScript
interpreter with no access to files or the network. The plugin can only call
the functions its permissions allow ([9f42632](https://github.com/clutchlabsapp/mission-flow/commit/9f42632)). It also has these limits:

- The server draws a plugin's screens, and they can only do what the person
  using them can do ([45edaf6](https://github.com/clutchlabsapp/mission-flow/commit/45edaf6), [5aaab96](https://github.com/clutchlabsapp/mission-flow/commit/5aaab96)).
- Plugins can only send web requests to public internet addresses ([82b696c](https://github.com/clutchlabsapp/mission-flow/commit/82b696c)).
- The server adds connection keys to a plugin's requests, so the plugin's code
  never has them ([e8f65bc](https://github.com/clutchlabsapp/mission-flow/commit/e8f65bc)).
- When a payment service sends a notice, MissionFlow asks the service for the
  payment's status before recording it ([385d007](https://github.com/clutchlabsapp/mission-flow/commit/385d007)).
- Nobody can change the fields a plugin defines, because that could break its
  screens. Administrators can add their own fields ([010b9c0](https://github.com/clutchlabsapp/mission-flow/commit/010b9c0)).

## Deciding who can see and change what

A profile says what its users can do with each object and field. We later added
two things:

- **User groups and access rules** share private records with some of the
  people who don't own them ([39b0617](https://github.com/clutchlabsapp/mission-flow/commit/39b0617), [f71ec21](https://github.com/clutchlabsapp/mission-flow/commit/f71ec21)).
- **Admin permission types** let a profile use parts of Setup, such as forms
  or email, without being an administrator. They give no access to records
  ([9be5861](https://github.com/clutchlabsapp/mission-flow/commit/9be5861)).

## Translating without changing code

Every word on screen has a key, and each language is a list of keys and words.
Administrators can add a language or change a word in Setup › Languages. The
browser keeps its copy until the words change, and an install that only uses
English downloads nothing ([a93a9c1](https://github.com/clutchlabsapp/mission-flow/commit/a93a9c1)).

The server writes its messages in English, and the browser looks up the
translation ([07c2280](https://github.com/clutchlabsapp/mission-flow/commit/07c2280)). A test builds the list of messages by searching the
server's code for the functions that refuse a request. If you write a new
function like that, add it to the test. We missed 213 messages by not doing so
([89f8851](https://github.com/clutchlabsapp/mission-flow/commit/89f8851)).

## Testing what happens when the database fails

The server's tests repeat each request with a different database call failing
each time. Every request must report the error and leave the data unchanged
([455e164](https://github.com/clutchlabsapp/mission-flow/commit/455e164)). These tests found that we told payment services we had received a
notice when we had failed to save it.

The browser tests sign in and use the screens as staff at three example
organizations. They also check accessibility and run in a second language.

## What we changed later

| Before | Now | Why |
| --- | --- | --- |
| Dashboards downloaded a full chart library | They download only the parts our charts use ([b380b70](https://github.com/clutchlabsapp/mission-flow/commit/b380b70)) | 302 KB became 145 KB |
| A checkbox made someone an administrator | The Admin profile does ([fb11b53](https://github.com/clutchlabsapp/mission-flow/commit/fb11b53)) | The profile alone now decides who is an administrator |
| Home pages, sidebars, and other small features each had tables | They share tables ([8d5e303](https://github.com/clutchlabsapp/mission-flow/commit/8d5e303)) | 35 tables became 30 |
| A form shared all its entries with chosen profiles | Access rules share them with user groups ([6d72979](https://github.com/clutchlabsapp/mission-flow/commit/6d72979)) | A rule can share only some entries, such as those with one status |
| "Today" used UTC | It uses the organization's time zone ([5e7f81c](https://github.com/clutchlabsapp/mission-flow/commit/5e7f81c)) | "Today" could be the wrong date |
| Removing a field left its values in the database | The values are deleted ([88c3949](https://github.com/clutchlabsapp/mission-flow/commit/88c3949)) | Nobody could see that they were still there |
| Each language's changed words were saved together | Each word is saved on its own ([a93a9c1](https://github.com/clutchlabsapp/mission-flow/commit/a93a9c1)) | Two people can save at the same time |

---

Back to the [Documentation](../)
