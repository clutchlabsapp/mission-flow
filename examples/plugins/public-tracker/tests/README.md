# Testing Public Tracker

These tests use the plugin in a real MissionFlow, through its screens, as an
administrator would. They put the pages it makes on another website, and open
them there as someone with no account. Each scenario gets a new MissionFlow of
its own, so scenarios can't affect each other.

## Running the tests

You need [Docker](https://docs.docker.com/get-docker/), running, and Node.js 22
or newer. In this folder:

```sh
npm install
npx playwright install chromium   # the first time
npm test
```

The first run takes a few minutes, because it downloads MissionFlow and builds
a tool.

To run some of the tests, give part of a scenario's name:

```sh
npm test -- -g "roadmap"
```

When a scenario fails, `npx playwright show-report` shows a screenshot, each
step, and MissionFlow's own log.

The tests use `clutchlabsapp/mission-flow:latest`, the newest release. Docker
keeps the copy it downloaded first, so get the newest before you test:

```sh
docker pull clutchlabsapp/mission-flow:latest
```

To test with another MissionFlow, name its image in `MF_IMAGE`.

## What's in this folder

| File | What it does |
| --- | --- |
| `features/` | The tests, in plain English. One file for each part of the plugin |
| `steps/tracker.ts` | What this plugin's own sentences do, with the other website and its visitors |
| `steps/mission-flow.ts` | What the sentences that suit any plugin do |
| `harness/` | Starts a MissionFlow with the plugin installed for each scenario |

`harness/` and `steps/mission-flow.ts` come from
[Grant Tracking](https://github.com/clutchlabsapp/mf-plugins-grants/tree/main/tests),
whose README explains them. Two things differ here:

- `harness/Dockerfile` adds MissionFlow's starter objects before it installs the
  plugin, because a tracker looks up an initiative and a group.
- `harness/build-image.ts` tests with the newest release, not the newest
  pre-release.
