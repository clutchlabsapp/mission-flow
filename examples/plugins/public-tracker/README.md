# Public Tracker: a plugin for MissionFlow

Shows your community the work under way. You choose some of your tasks, and the
plugin makes a web page of them that you put on your own website. Neighbors,
volunteers and partners can open it without an account.

The page is one HTML file. Each time someone opens it, it asks MissionFlow for
the tasks as they are now, so you don't upload it again when the work moves on.
You can have as many as you like, such as a board for the Spring Gala and a
roadmap for the year, each at its own address.

| Part | Where | What it does |
| --- | --- | --- |
| Object | `objects/tracker.json` | **Tracker**: which tasks a page shows, which details, and how |
| Screen | **Plugins › Public trackers** | Shows what anyone could see, and makes the page. Administrators only |
| Endpoint | `/api/plugins/publictracker/tasks` | Sends a published tracker's tasks to its page |
| Tests | `tests/` | Use the plugin in a real MissionFlow, and open its pages as a visitor. See [its README](tests/README.md) |

## Setting it up

1. Install the plugin under **Setup › Plugins**.
2. On its row, click **Endpoints** and turn on **Tasks for the tracker pages**.
   Pages can't load their tasks until you do.

MissionFlow has to be on a server that people outside your organization can
reach. The desktop app isn't, so pages can't get tasks from it.

## Making a page

1. Add a **Tracker**. Give it a title, and choose **Board** (a column for each
   status) or **Roadmap** (tasks by the month they're due).
2. Choose the tasks: one initiative, one group, some priorities. **With all
   three blank, it shows every task you have.**
3. Under **Statuses to show**, put one status on each line, in order, then a
   colon and what the page calls it, such as `In Progress: Under way`. Two
   statuses with the same words share a column. Tasks with any other status are
   left out.
4. Select the details to show. A task's subject and status always show.
5. Fill in **MissionFlow address**, the address where you sign in. Later
   trackers copy it.
6. Open **Plugins › Public trackers**, pick the tracker, and check the list of
   what anyone can see.
7. Click **Make the page**. Open the tracker, and download the page from its
   files.
8. Select **Published** on the tracker, and put the page on your website.

Changing a tracker changes its page within about a minute. Make a new page only
if your MissionFlow address changes, or an update to this plugin says to.

## What people can see

- **Only what the tracker shows.** The page never gets a task's person, or any
  detail you didn't select.
- **Anyone can read it.** The page holds the address it asks, so treat
  everything a published tracker shows as public. Task subjects are often
  written for staff, such as *Call Mrs. Chen about her gift*, so read the list
  in step 6 first.
- **Deselect Published to stop.** The page then says it isn't available. A copy
  someone saved earlier may still show what they saw.
- **Whoever can change trackers decides what is public.** A tracker can show any
  task, even one its editor can't see. Give a profile access to Trackers only if
  you trust the people in it with that.
- You can't delete an initiative or group while a tracker is limited to it. If
  you could, the tracker would start showing every task.

A page shows up to 600 tasks, and fewer if their notes are long. Past that, it
leaves out the ones changed longest ago and says so. Each task's notes stop at
1,000 characters.
