## Contents

- [models/arts-center](#modelsarts-center)
  - [the arts center's {SIZE} run](#the-arts-centers-size-run)
  - [an admin sets up the arts center](#an-admin-sets-up-the-arts-center)
- [models/arts-center/processes](#modelsarts-centerprocesses)
  - [building and filling a term](#building-and-filling-a-term)
  - [a course fills, one drops out and the waitlist moves up](#a-course-fills-one-drops-out-and-the-waitlist-moves-up)
  - [the front desk reads the dashboards](#the-front-desk-reads-the-dashboards)
  - [a course keeps its first and last enrollment](#a-course-keeps-its-first-and-last-enrollment)
  - [a gift shop order is paid for online](#a-gift-shop-order-is-paid-for-online)
  - [a grant from application to final report](#a-grant-from-application-to-final-report)
  - [a new member’s paperwork, from confirmation to their files](#a-new-members-paperwork-from-confirmation-to-their-files)
  - [a member signs up for a class at a discount](#a-member-signs-up-for-a-class-at-a-discount)
  - [the exhibition team reads the season records](#the-exhibition-team-reads-the-season-records)
  - [the front desk starts the day](#the-front-desk-starts-the-day)
  - [an admin rebrands the center](#an-admin-rebrands-the-center)
  - [the education director reworks a view and a dashboard](#the-education-director-reworks-a-view-and-a-dashboard)
  - [the admin shares out Setup, one part at a time](#the-admin-shares-out-setup-one-part-at-a-time)
  - [a form on a partner’s website](#a-form-on-a-partners-website)
  - [a ticket is refunded](#a-ticket-is-refunded)
  - [every screen opens in English and in a second language](#every-screen-opens-in-english-and-in-a-second-language)
- [models/food-bank](#modelsfood-bank)
  - [the food bank's {SIZE} run](#the-food-banks-size-run)
  - [an admin sets up the food bank](#an-admin-sets-up-the-food-bank)
- [models/food-bank/processes](#modelsfood-bankprocesses)
  - [a new household gets food on their first visit](#a-new-household-gets-food-on-their-first-visit)
  - [user groups share the heavy loads](#user-groups-share-the-heavy-loads)
  - [a holiday food drive](#a-holiday-food-drive)
  - [a household keeps its first site and last pounds](#a-household-keeps-its-first-site-and-last-pounds)
  - [a household’s year at the pantry](#a-households-year-at-the-pantry)
  - [a deleted food load comes back from the recycle bin](#a-deleted-food-load-comes-back-from-the-recycle-bin)
  - [a volunteer shift from signup to hours](#a-volunteer-shift-from-signup-to-hours)
  - [last year’s households are imported](#last-years-households-are-imported)
  - [an admin checks the nightly jobs](#an-admin-checks-the-nightly-jobs)
  - [an admin tidies the warehouse’s sidebar](#an-admin-tidies-the-warehouses-sidebar)
  - [today follows the organization’s time zone](#today-follows-the-organizations-time-zone)
- [models/youth-mentoring](#modelsyouth-mentoring)
  - [the mentoring program's {SIZE} run](#the-mentoring-programs-size-run)
  - [an admin sets up the mentoring program](#an-admin-sets-up-the-mentoring-program)
- [models/youth-mentoring/processes](#modelsyouth-mentoringprocesses)
  - [a mentor’s application file](#a-mentors-application-file)
  - [the recruitment checkers read the match file](#the-recruitment-checkers-read-the-match-file)
  - [a match keeps its own history](#a-match-keeps-its-own-history)
  - [the youth who has waited longest is matched](#the-youth-who-has-waited-longest-is-matched)
  - [a match’s numbers keep themselves](#a-matchs-numbers-keep-themselves)
  - [a mentor applies and is approved](#a-mentor-applies-and-is-approved)
  - [a month of check-ins with a safety flag](#a-month-of-check-ins-with-a-safety-flag)
  - [an integration gets an API token](#an-integration-gets-an-api-token)
  - [an admin changes the referral form](#an-admin-changes-the-referral-form)
  - [first sign-in on a fresh install](#first-sign-in-on-a-fresh-install)
  - [an admin turns on a plugin and staff use its screen](#an-admin-turns-on-a-plugin-and-staff-use-its-screen)
  - [a password that is too long is refused, with the reason](#a-password-that-is-too-long-is-refused-with-the-reason)
  - [staff comment on a person and attach files](#staff-comment-on-a-person-and-attach-files)
  - [an admin installs a plugin from the catalog](#an-admin-installs-a-plugin-from-the-catalog)
  - [an administrator adds a language of their own](#an-administrator-adds-a-language-of-their-own)
  - [an admin updates a plugin whose new release clashes with their field](#an-admin-updates-a-plugin-whose-new-release-clashes-with-their-field)

# models/arts-center

## the arts center's {SIZE} run

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["week 0: the front desk types in members from the paper files"]:::act
subgraph T_2["↻ Repeat RUN.weeks times"]
direction LR
T_2_0["week {week} of {RUN.weeks}"]:::act
T_2_0 -->|"again"| T_2_0
end
T_3["the reports match what was entered {ledger}"]:::act
T_4["Snapshot org"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2_0
T_2_0 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin sets up the arts center

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["Sign in (ADMIN.email, ADMIN.password)"]:::act
T_2["objects, fields and layouts"]:::act
T_3["profiles and users"]:::act
T_4["user groups"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["access rules on private objects"]:::act
T_6["email accounts"]:::act
T_7["views and dashboards"]:::act
T_8["public forms"]:::act
T_9["home pages and sidebars"]:::act
T_10["first day: plans, this term and its courses"]:::act
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11["each person signs in to their own home page and sidebar"]:::act
T_12["Snapshot org"]:::act
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

# models/arts-center/processes

## building and filling a term

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["the education director sets up the term and its courses"]:::act
T_2["{number of regs} people register at /f/classes"]:::act
T_3["the front desk turns each registration into an enrollment"]:::act
T_4["the front desk withdraws {number of cancelling} who cancelled"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the education director moves the first waitlisted student in and emails them"]:::act
T_e((Pass)):::ends
T_5 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a course fills, one drops out and the waitlist moves up

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["async function courseShows(id: string, want: { enrolled: number; waitlisted: nu…"]:::act
T_2["the education director adds the course"]:::act
T_3["front desk fills it and starts a waitlist"]:::act
T_4["student {leaving + 1} drops out"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the first on the waitlist takes the place"]:::act
T_6["the education director sees it full in Course fill"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## the front desk reads the dashboards

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["Sign in (FRONT_DESK, PASSWORD)"]:::act
T_2["front desk sells a membership that ends within the month"]:::act
T_3["front desk puts a student in or on the waitlist for a course"]:::act
T_4["front desk is offered only the two dashboards their profile shares"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the Membership dashboard counts the membership that ends soon"]:::act
T_6["the Classes dashboard counts the waitlist"]:::act
T_7["the money tile on the Membership dashboard refuses the front desk"]:::act
T_8["the development director gets that tile, and the same figure elsewhere"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a course keeps its first and last enrollment

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["async function courseShows(id: string, want: { first: string; paid: number | st…"]:::act
T_2["async function enroll(seat: Seat, on: string | undefined, status = 'Enrolled'):…"]:::act
T_3["Sign in (EDUCATION, PASSWORD)"]:::act
T_4["education director opens a course nobody has taken"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["three people enroll, out of date order"]:::act
T_6["an enrollment with no date is passed over"]:::act
T_7["two enrollments share the oldest date: the one made first stays first"]:::act
T_8["two share the newest date: the one made later becomes last"]:::act
T_9["the front desk reads the same two figures"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_9
T_9 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a gift shop order is paid for online

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["an administrator adds the item and the order page"]:::act
subgraph T_2["↻ For each who in FRONT_DESK"]
direction LR
T_2_0["{who.name} logs a delivery of {deliveries[i]}"]:::act
T_2_0 -->|"next who"| T_2_0
end
T_3["the item adds up both deliveries"]:::act
T_4["Skip test"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2_0
T_2_0 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the administrator connects Square"]:::act
T_6["a customer orders {half} on the order page and pays on Square"]:::act
T_7["the front desk sees the payment and logs the order"]:::act
T_8["the item shows what was sold and what is left"]:::act
T_9["the administrator gives the money back, and Square takes the refund"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_9
T_9 --> T_e
end
T_r0 ~~~ T_r1
end
style T_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a grant from application to final report

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Sign in (DEVELOPMENT, PASSWORD)"]:::act
T_1["the director adds the funder and the grant as a prospect"]:::act
T_2["applies, then hears back"]:::act
subgraph T_3["If declined"]
direction LR
T_3_0["the declined grant stays in the pipeline, not in reports due"]:::act
T_3_1["Sign out"]:::act
T_3_0 --> T_3_1
end
T_4["records the payment (in two parts, if split)"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["adds a reminder 30 days before the report is due"]:::act
T_6["sees the grant in reports due and finishes the report"]:::act
T_7["Sign out"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_e
end
T_r0 ~~~ T_r1
end
style T_3 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a new member’s paperwork, from confirmation to their files

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["visitors join online at /f/join"]:::act
T_2["each gets a confirmation email"]:::act
T_3["front desk signs the member up and files their Join PDF"]:::act
T_4["front desk prints the day’s other joins as one PDF"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a member signs up for a class at a discount

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
subgraph T_0["If joinedOnline"]
direction LR
T_0_0["the family joins online at /f/join"]:::act
end
T_1["Sign in (FRONT_DESK, PASSWORD)"]:::act
T_2["front desk adds the people and household"]:::act
T_3["front desk sells the membership and takes the dues"]:::act
subgraph T_4["↻ For each student in students"]
direction LR
T_4_0["front desk enrolls {student.first} in {course.title}"]:::act
T_4_0 -->|"next student"| T_4_0
end
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4_0
T_4_0 --> T_turn0
end
subgraph T_r1[" "]
direction LR
subgraph T_5["If any enrolled"]
direction LR
T_5_0["front desk records the class payment"]:::act
end
T_6["Sign out"]:::act
T_7["the education director sees the courses fill"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_e
end
T_r0 ~~~ T_r1
end
style T_0 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333
style T_4 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_5 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## the exhibition team reads the season records

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["async function showsRecord(title: string, id: string, attendance: number) { awa…"]:::act
T_2["async function hidesRecord(title: string, id: string) { const rows = await sear…"]:::act
T_3["async function reads(email: string, visible: boolean[]) { await signIn(page, em…"]:::act
T_4["the education director logs two exhibitions, one under the line"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the development director reads the big one through the group inside"]:::act
T_6["the front desk, in no group the rules name, reads neither"]:::act
T_7["a rule for the team alone brings the smaller one"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## the front desk starts the day

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the front desk signs in to their own home page"]:::act
T_1["they add a person, then sell them a membership from the home page"]:::act
T_2["they find the new member in the Members list"]:::act
T_3["an old bookmark to the reports still lands on Views"]:::act
T_4["they look up #quot;{question}#quot; in the help"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin rebrands the center

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the admin starts from the Setup overview"]:::act
T_1["they give the app a new name, colours and logo"]:::act
T_2["they reword a block on the front desk’s home page"]:::act
T_3["the sign-in screen and the front desk see the new look"]:::act
T_4["the board changes its mind and the admin puts it all back"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## the education director reworks a view and a dashboard

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["they make a view of every course, and a dashboard that counts them"]:::act
T_1["they edit the view to show only classes of {places} or more"]:::act
T_2["they edit the dashboard to match"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## the admin shares out Setup, one part at a time

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["the admin adds a helper whose profile gives nothing"]:::act
T_1["with {type}, the helper opens those pages and no others"]:::act
T_2["none of it shows them a record"]:::act
T_3["the admin takes the last one back, and Setup is gone"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 -->|"next type"| T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a form on a partner’s website

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["the admin makes the form and copies its code"]:::act
T_1["a visitor to the partner’s site sends it, in {each} look"]:::act
T_2["a visitor who reads Spanish is told what they missed in Spanish"]:::act
T_3["the front desk has both entries"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 -->|"next look"| T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a ticket is refunded

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the admin connects Square and makes the ticket form"]:::act
T_1["{who} buys a ticket"]:::act
T_2["the front desk sees the payment, but can’t refund it"]:::act
T_3["the admin lets the front desk refund payments"]:::act
T_4["they start a refund and think better of it, then give it back"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 -->|"next who"| T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["it stays refunded, and the other ticket stays paid"]:::act
T_e((Pass)):::ends
T_5 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## every screen opens in English and in a second language

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["the admin offers the language and finds one of everything"]:::act
T_1["every screen, in English"]:::act
T_2["every screen, in the second language"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

# models/food-bank

## the food bank's {SIZE} run

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["week 0: households from the paper files, a drive, and the first shifts"]:::act
subgraph T_2["↻ Repeat RUN.weeks times"]
direction LR
T_2_0["week {week} of {RUN.weeks}"]:::act
T_2_0 -->|"again"| T_2_0
end
T_3["the reports match what was entered {ledger}"]:::act
T_4["Snapshot org"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2_0
T_2_0 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin sets up the food bank

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["Sign in (ADMIN.email, ADMIN.password)"]:::act
T_2["objects, fields and layouts"]:::act
T_3["profiles and users"]:::act
T_4["user groups"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["access rules on private objects"]:::act
T_6["email accounts"]:::act
T_7["views and dashboards"]:::act
T_8["public forms"]:::act
T_9["home pages and sidebars"]:::act
T_10["first day: agencies, sites and shifts"]:::act
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11["each person signs in to their own home page and sidebar"]:::act
T_12["Snapshot org"]:::act
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

# models/food-bank/processes

## a new household gets food on their first visit

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
subgraph T_0["If known"]
direction LR
T_0_0["the contact is already in Mission Flow from a holiday drive last year"]:::act
end
subgraph T_1["If online"]
direction LR
T_1_0["they pre-register at /f/register"]:::act
end
T_2["intake checks for them, then registers the household"]:::act
T_3["a pantry volunteer finds them by name and gives them food"]:::act
T_4["intake sees them among this month’s new households"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_0 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333
style T_1 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## user groups share the heavy loads

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["async function showsLoad(load: Load, id: string) { await open(page, #96;/o/foodDon…"]:::act
T_2["async function hidesLoad(load: Load, id: string) { const rows = await search(pa…"]:::act
T_3["the warehouse lead logs a load over the line and one under it"]:::act
T_4["the group members read the heavy load and not the light one"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the intake coordinator, in no group the rules name, reads neither load"]:::act
T_6["switching the rule off hides the heavy load from the groups"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a holiday food drive

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["the director sets up the drive with a goal"]:::act
T_2["the warehouse lead logs {number of loads} loads"]:::act
T_3["development thanks {number of large} large donors by email"]:::act
T_4["the director checks the total against the goal"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a household keeps its first site and last pounds

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["async function householdShows(id: string, want: { firstSite: string; lastPounds…"]:::act
T_2["intake registers the household and one not served yet"]:::act
T_3["a volunteer logs two visits, the older one second"]:::act
T_4["the household page picks the earliest site and the latest pounds"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["a visit today moves the last pounds"]:::act
T_6["a paper log visit from further back moves the first site"]:::act
T_7["development staff read the same two figures"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a household’s year at the pantry

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["async function householdShows(id: string, visits: { date: Date; pounds: number …"]:::act
T_2["they pre-register at /f/register"]:::act
T_3["intake registers them and files their pre-registration PDF"]:::act
T_4["volunteers record last December’s visit and this year’s"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["intake spots the visit entered twice"]:::act
T_6["the admin deletes the extra visit"]:::act
T_7["intake sees the household’s year add up"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a deleted food load comes back from the recycle bin

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the view and the bin are counted before anything is logged"]:::act
T_1["the warehouse lead logs two loads"]:::act
T_2["the warehouse lead can edit a load but not delete it"]:::act
T_3["the administrator deletes both loads, one of them by mistake"]:::act
T_4["the bin lists both deletes, newest first"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the administrator restores the mistaken load"]:::act
T_6["the other load is thrown away for good"]:::act
T_7["the pounds in the view are the restored load alone"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a volunteer shift from signup to hours

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["the director notes the volunteer hours so far"]:::act
T_2["the coordinator puts up next week’s shifts"]:::act
T_3["{number of online} volunteers sign up at /f/volunteer"]:::act
T_4["the coordinator turns each sign-up into a Shift Signup"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the coordinator calls volunteers to fill each short shift"]:::act
T_6["a full shift drops off the Unfilled shifts view"]:::act
T_7["after the shifts the coordinator marks who came"]:::act
T_8["the director sees the hours"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## last year’s households are imported

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the admin adds the church and imports the contacts"]:::act
T_1["they note each contact’s id for the households file"]:::act
T_2["a check of the households finds the misspelt church, and saves nothing"]:::act
T_3["the admin corrects the file, checks it again, and imports it"]:::act
T_4["the audit log has the import, by whom and from which file"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["intake finds the families in the Households list"]:::act
T_e((Pass)):::ends
T_5 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin checks the nightly jobs

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the admin looks over the jobs"]:::act
T_1["they run the clean-up now, and it finishes"]:::act
T_2["they move it to {newSchedule}"]:::act
T_3["they pause it, then set it going again"]:::act
T_4["they put it back on its own schedule"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin tidies the warehouse’s sidebar

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["the admin adds the guide to the warehouse’s sidebar"]:::act
T_1["the warehouse lead has the guide in their menu, and intake does not"]:::act
T_2["the guide moves, and the admin takes it off again"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## today follows the organization’s time zone

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["the admin logs two loads and makes a view of today’s"]:::act
T_1["in UTC, the view shows the load of today’s date there"]:::act
T_2["the admin sets the time zone to {place}, and the view follows"]:::act
T_3["set back to UTC, it shows the first again"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

# models/youth-mentoring

## the mentoring program's {SIZE} run

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
subgraph T_1["↻ Repeat RUN.weeks times"]
direction LR
T_1_0["week {week} of {RUN.weeks}"]:::act
T_1_0 -->|"again"| T_1_0
end
T_2["the reports match what was entered {ledger}"]:::act
T_3["Snapshot org"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1_0
T_1_0 --> T_2
T_2 --> T_3
T_3 --> T_e
end
style T_1 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin sets up the mentoring program

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["Sign in (ADMIN.email, ADMIN.password)"]:::act
T_2["objects, fields and layouts"]:::act
T_3["profiles and users"]:::act
T_4["user groups"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["access rules on private objects"]:::act
T_6["email accounts"]:::act
T_7["views and dashboards"]:::act
T_8["public forms"]:::act
T_9["home pages and sidebars"]:::act
T_10["first day: schools, cleared mentors, waiting youth and running matches"]:::act
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11["each person signs in to their own home page and sidebar"]:::act
T_12["Snapshot org"]:::act
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

# models/youth-mentoring/processes

## a mentor’s application file

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["recruitment fills in their pronouns on My account"]:::act
T_2["a mentor applies at /f/mentor"]:::act
T_3["the admin sees the confirmation went out, and the coordinator’s pronouns"]:::act
T_4["recruitment takes the application and files its PDF"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["recruitment notes how the mentor wants to be addressed"]:::act
T_6["the checks come back, one failing and run again"]:::act
T_7["recruitment approves them, cleared until the first check runs out"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## the recruitment checkers read the match file

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["the program manager matches the youth at the top of the waiting list"]:::act
T_2["async function checkerReads() { await signIn(page, RECRUITER, PASSWORD) await o…"]:::act
T_3["async function specialistSeesNothing() { await signIn(page, left.email, PASSWOR…"]:::act
T_4["the checker reads it through the group inside, the specialist does not"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the manager sees the match on hold"]:::act
T_6["the specialist reads none of it after the hold"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a match keeps its own history

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["the manager enrols a young person and matches them"]:::act
T_2["the admin hands it over, the specialist checks in, the manager closes it"]:::act
T_3["the match reads as closed"]:::act
T_4["the match tells back every change, newest first"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the young person keeps their own history, not the match's"]:::act
T_e((Pass)):::ends
T_5 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## the youth who has waited longest is matched

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["the program manager matches the youth at the top of the waiting list"]:::act
T_2["the admin hands it to {specialist.name} with a first check-in task"]:::act
T_3["{specialist.name} sees the match and the task"]:::act
T_4["{other.name} cannot see it"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a match’s numbers keep themselves

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["{specialist.name} logs the match’s check-ins"]:::act
T_2["the match shows its count, latest date and hours this year"]:::act
T_3["{mentor.full}’s clearance lapses"]:::act
T_4["{otherSpecialist.name} cannot log a check-in for {otherName}"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["recruitment renews the clearance and the check-in goes in"]:::act
T_e((Pass)):::ends
T_5 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a mentor applies and is approved

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["they apply at /f/mentor"]:::act
T_2["recruitment takes the application, interviews them and asks for the checks"]:::act
subgraph T_3[" "]
direction TB
subgraph T_3_y["If outcome is 'dropped'"]
direction LR
T_3_y_0["they stop answering, so recruitment declines the application"]:::act
end
subgraph T_3_n["If outcome is not 'dropped'"]
direction LR
T_3_n_0["recruitment records each check as it comes back"]:::act
end
T_3_y ~~~ T_3_n
end
T_4["Sign out"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the program manager sees where they stand in the pipeline"]:::act
T_e((Pass)):::ends
T_5 --> T_e
end
T_r0 ~~~ T_r1
end
style T_3_y fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333
style T_3_n fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333
style T_3 fill:none,stroke:none
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a month of check-ins with a safety flag

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Set timeout test"]:::act
T_1["a mentor sends their report at /f/mentor-report"]:::act
subgraph T_2["If peek"]
direction LR
T_2_0["the other specialist’s match link reaches them by mistake"]:::act
end
T_3["{specialist.name} works through their matches"]:::act
T_4["the program manager sees the flag, puts the match on hold and follows up"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_2 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an integration gets an API token

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["the admin issues a token that acts as the program manager"]:::act
T_1["the tool reads what the program manager may, and nothing more"]:::act
T_2["paused, the token stops working; ticked again, it works"]:::act
T_3["revoked, it is gone"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin changes the referral form

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["the admin adds a question to the referral form"]:::act
T_1["a counselor refers a young person and answers it"]:::act
T_2["the program manager reads the answer"]:::act
T_3["the admin takes the question off again"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## first sign-in on a fresh install

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["Start desktop (join(RUNS, #96;desktop-${info.project.name.replace(/\W+/g, '-')}-${info.workerIndex}#96;))"]:::act
T_1["try { await test.step('the app opens on its welcome, and catches a mistyped pas…"]:::act
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin turns on a plugin and staff use its screen

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["Mission Flow refuses a plugin from inside the building"]:::act
T_1["the admin turns the plugin on and opens its screen to program staff"]:::act
T_2["they let program staff read the plugin’s records: its screen shows people only what they may see"]:::act
T_3["they add two funders and the grants"]:::act
T_4["the admin sees every grant on the plugin’s screen"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["program staff may open the screen; match support may not"]:::act
T_6["turned off, the plugin takes its screen with it"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## a password that is too long is refused, with the reason

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the admin types a password of {N} characters, and is told why not"]:::act
T_1["{N} accented letters are too long as well"]:::act
T_2["exactly 72 characters is fine"]:::act
T_3["resetting it to one that is too long is refused"]:::act
T_4["the coordinator signs in with all 72"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["the admin turns the account off again"]:::act
T_e((Pass)):::ends
T_5 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## staff comment on a person and attach files

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the manager comments on a volunteer, mentioning someone else"]:::act
T_1["they attach a photo and a note, and open the photo"]:::act
T_2["the comment shows on the page of the person it mentions"]:::act
T_3["{specialist}, who may only read people, sees both and answers"]:::act
T_4["the manager deletes their comment and the files"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin installs a plugin from the catalog

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the admin opens the catalog"]:::act
T_1["they narrow it to one category, then see everything again"]:::act
T_2["they pick one and check what it adds"]:::act
T_3["they install it, and both lists say so"]:::act
T_4["it is still there after a reload; then they take it away"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an administrator adds a language of their own

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["English is all there is, and it cannot be switched off"]:::act
T_1["they add Swahili, and are told no to Arabic for now"]:::act
T_2["they write a word by hand"]:::act
T_3["the rest goes out as a spreadsheet and comes back filled in"]:::act
T_4["a coordinator reads the app in it"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## an admin updates a plugin whose new release clashes with their field

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0["the admin installs the plugin from its address"]:::act
T_1["its fields are locked; they add three of their own"]:::act
T_2["staff write a grant"]:::act
T_3["the admin renames one of their fields and deletes another"]:::act
T_4["the new release clashes with their field, and the plugin list says so"]:::act
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3
T_3 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["they give their field another name, or delete it and confirm"]:::act
T_6["they see what changes, and update"]:::act
T_7["the grant is as they left it, with what changed"]:::act
T_e((Pass)):::ends
T_5 --> T_6
T_6 --> T_7
T_7 --> T_e
end
T_r0 ~~~ T_r1
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```
