---
layout: "doc"
title: "Scheduled jobs"
source: "docs/admin/scheduled-jobs.md"
---

[Documentation](../) › [Administrator guide](./)

# Scheduled jobs

MissionFlow does some work in the background, on a schedule: sending email,
recounting roll-ups, and cleaning up. Plugins can add their own scheduled
work too. **Setup › Scheduled jobs** lists every job, when it last ran, how
that went, and when it runs next.

![Setup › Scheduled jobs: the organization's time zone, then each job with its schedule, last run and next run](../images/scheduled-jobs.png)

Admins can't make new jobs here yet. The jobs come from MissionFlow itself
and from installed plugins.

## The organization's time zone

The time zone at the top of the page is used across MissionFlow:

- Scheduled jobs run at their time in this zone.
- Dates with a time are typed and shown in this zone, on every screen, public
  form, printed entry and CSV export. 6:00 PM is 6:00 PM to everyone, wherever
  they are. If someone's computer is set to another zone, the box they type in
  names this one.
- Date filters such as *today*, *this week* and *this year*, and the
  `TODAY()` formula, turn over at midnight in this zone.
- A date-and-time field compared with a day, such as *created today*,
  counts from midnight in this zone.

A new install uses UTC (Greenwich time). Pick your organization's zone, such
as America/Chicago, and click **Save time zone**. Jobs that run at a set time
move to the new zone straight away. If your browser is set to a different zone, the
page offers it.

Pick the zone before you start entering times. MissionFlow stores them in UTC,
so changing the zone later doesn't change a stored time, only how it reads:
6:00 PM entered while the zone was UTC shows as 1:00 PM in Chicago in summer.
`NOW()` stays in UTC.

## MissionFlow's own jobs

| Job | Runs | What it does |
| --- | --- | --- |
| Send email | Every 30 seconds, and as soon as an email is queued | Sends what is waiting in the [outbox](email.html) |
| Recount roll-ups | Every 15 seconds | Works through [roll-ups](fields.html) waiting to be recounted, such as a new roll-up field or one an admin asked to recalculate |
| Nightly roll-up recount | Daily at 00:05 | Queues roll-ups whose filters compare with today, so *this year* is right on 1 January |
| Clean up | Every hour | Deletes changes older than the event retention, and sign-ins that have expired |
| Check payments | Every minute | Asks the payment service about [payments](payments.html) still waiting, and expires those not finished within a day |
| Check for plugin updates | Daily | Downloads the list of [plugins](plugins.html#updating-a-plugin) to browse, and looks for new releases of the installed ones. It never installs one |
| Send changes to plugins | Every 5 seconds | Hands [plugins](plugins.html) the record changes they listen for |
| Move files | Every minute, and as soon as the file store is changed | Takes files, a few at a time, to the [file store](overview.html#where-files-are-kept) chosen under Setup › Overview |

A plugin's schedules are listed after these, with the plugin's name beside
each one. One can run every minute, every hour, or daily. A daily one runs at 02:00.

## Managing a job

| Button | What it does |
| --- | --- |
| **Run now** | Runs the job once, straight away, even if it's paused |
| **Pause** | Stops the job running on its schedule until you click **Resume** |
| **Schedule** | Changes when the job runs. See [Changing when a job runs](#changing-when-a-job-runs) |
| **Use its own schedule** | Under **Schedule** once you've changed it: goes back to the job's own schedule |

### Changing when a job runs

Click **Schedule**, and fill in the line: every *2* *days* starting at *a date
and time*. The number can be anything from 1 to 10,000, in minutes, hours, or
days. The start is filled in with the time now, or the time the job already
runs at.

| To run it | Set |
| --- | --- |
| Every 15 minutes | 15 minutes, starting now |
| Every night at 02:00 | 1 day, starting at 02:00 on any date |
| Every Monday at 09:00 | 7 days, starting on a Monday at 09:00 |
| Every other Friday | 14 days, starting on the first Friday |

- The start is in the [organization's time zone](#the-organizations-time-zone).
- With a start still to come, the first run is at the start.
- With a start that has passed, the runs count on from it. So "every 2 hours
  starting now" first runs in two hours. To run it right away too, click
  **Run now**.
- A job set in days keeps its time of day when the clocks change.
- A run that takes long, or a missed one, doesn't shift the runs after it.

Pausing has side effects, so take care:

- While **Send email** is paused, email waits in the outbox and goes out
  once you resume.
- While **Recount roll-ups** is paused, new roll-up fields and recalculations
  wait. Roll-ups still update when a related record is saved.
- While **Send changes to plugins** is paused, plugins miss nothing. They get
  the changes when it resumes, as long as the changes are still kept (see
  the event retention).

A job that was due while the server was off runs once when it starts again,
however many runs it missed. The desktop app is the same: jobs run only while
it's open.

If a job fails, the page shows **failed** and the error, and the job tries
again at its next time. Pausing, rescheduling, running a job and changing the
time zone are each recorded in the [audit log](audit-log.html).

If more than one copy of MissionFlow runs against the same database, each
copy runs every job. Run one copy.

---

Next: [Support details](support-details.html)
