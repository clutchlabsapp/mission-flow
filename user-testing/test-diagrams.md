## Contents

- [arts-center/generate.spec.ts](#arts-centergeneratespects)
- [arts-center/processes/build-a-term.spec.ts](#arts-centerprocessesbuild-a-termspects)
- [arts-center/processes/grant-to-report.spec.ts](#arts-centerprocessesgrant-to-reportspects)
- [arts-center/processes/member-class-discount.spec.ts](#arts-centerprocessesmember-class-discountspects)
- [arts-center/setup.spec.ts](#arts-centersetupspects)
- [food-bank/generate.spec.ts](#food-bankgeneratespects)
- [food-bank/processes/first-visit.spec.ts](#food-bankprocessesfirst-visitspects)
- [food-bank/processes/holiday-drive.spec.ts](#food-bankprocessesholiday-drivespects)
- [food-bank/processes/shift-to-hours.spec.ts](#food-bankprocessesshift-to-hoursspects)
- [food-bank/setup.spec.ts](#food-banksetupspects)
- [youth-mentoring/generate.spec.ts](#youth-mentoringgeneratespects)
- [youth-mentoring/processes/making-a-match.spec.ts](#youth-mentoringprocessesmaking-a-matchspects)
- [youth-mentoring/processes/mentor-to-approved.spec.ts](#youth-mentoringprocessesmentor-to-approvedspects)
- [youth-mentoring/processes/monthly-check-in.spec.ts](#youth-mentoringprocessesmonthly-check-inspects)
- [youth-mentoring/setup.spec.ts](#youth-mentoringsetupspects)

## arts-center/generate.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["the arts center's {SIZE} run"]
direction TB
subgraph T1_r0[" "]
direction LR
subgraph T1_2["↻ Repeat RUN.weeks times"]
direction LR
T1_2_0["week {week} of {RUN.weeks}"]:::act
end
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["week 0: the front desk types in members from the paper files"]:::act --> T1_2 --> T1_3["the reports match what was entered {ledger}"]:::act --> T1_4["Snapshot org"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## arts-center/processes/build-a-term.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["building and filling a term"]
direction TB
subgraph T1_r0[" "]
direction LR
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["the education director sets up the term and its courses"]:::act --> T1_2["{number of regs} people register at /f/classes"]:::act --> T1_3["the front desk turns each registration into an enrollment"]:::act --> T1_4["the front desk withdraws {number of cancelling} who cancelled"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_5["the education director moves the first waitlisted student in and emails them"]:::act --> T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## arts-center/processes/grant-to-report.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["a grant from application to final report"]
direction TB
subgraph T1_r0[" "]
direction LR
subgraph T1_3["If declined"]
direction LR
T1_3_0["the declined grant stays in the pipeline, not in reports due"]:::act --> T1_3_1["Sign out"]:::act
end
T1_s((Start)) --> T1_0["Sign in (DEVELOPMENT, PASSWORD)"]:::act --> T1_1["the director adds the funder and the grant as a prospect"]:::act --> T1_2["applies, then hears back"]:::act --> T1_3 --> T1_4["records the payment (in two parts, if split)"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_5["adds a reminder 30 days before the report is due"]:::act --> T1_6["sees the grant in reports due and finishes the report"]:::act --> T1_7["Sign out"]:::act --> T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_3 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## arts-center/processes/member-class-discount.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["a member signs up for a class at a discount"]
direction TB
subgraph T1_r0[" "]
direction LR
subgraph T1_0["If joinedOnline"]
direction LR
T1_0_0["the family joins online at /f/join"]:::act
end
subgraph T1_4["↻ For each student in students"]
direction LR
T1_4_0["front desk enrolls {student.first} in {course.title}"]:::act
end
T1_s((Start)) --> T1_0 --> T1_1["Sign in (FRONT_DESK, PASSWORD)"]:::act --> T1_2["front desk adds the people and household"]:::act --> T1_3["front desk sells the membership and takes the dues"]:::act --> T1_4 --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
subgraph T1_5["If any enrolled"]
direction LR
T1_5_0["front desk records the class payment"]:::act
end
T1_5 --> T1_6["Sign out"]:::act --> T1_7["the education director sees the courses fill"]:::act --> T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_0 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4
style T1_4 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4
style T1_5 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## arts-center/setup.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["an admin sets up the arts center"]
direction TB
subgraph T1_r0[" "]
direction LR
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["Sign in (ADMIN.email, ADMIN.password)"]:::act --> T1_2["objects, fields and layouts"]:::act --> T1_3["profiles and users"]:::act --> T1_4["email accounts"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_5["views and dashboards"]:::act --> T1_6["public forms"]:::act --> T1_7["home pages and sidebars"]:::act --> T1_8["first day: plans, this term and its courses"]:::act --> T1_9["each person signs in to their own home page and sidebar"]:::act --> T1_10["Snapshot org"]:::act --> T1_turn1(("↴")):::turn
end
subgraph T1_r2[" "]
direction LR
T1_e((Pass))
end
T1_r0 ~~~ T1_r1 ~~~ T1_r2
end
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1_r2 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## food-bank/generate.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["the food bank's {SIZE} run"]
direction TB
subgraph T1_r0[" "]
direction LR
subgraph T1_2["↻ Repeat RUN.weeks times"]
direction LR
T1_2_0["week {week} of {RUN.weeks}"]:::act
end
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["week 0: households from the paper files, a drive, and the first shifts"]:::act --> T1_2 --> T1_3["the reports match what was entered {ledger}"]:::act --> T1_4["Snapshot org"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## food-bank/processes/first-visit.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["a new household gets food on their first visit"]
direction TB
subgraph T1_r0[" "]
direction LR
subgraph T1_0["If known"]
direction LR
T1_0_0["the contact is already in Mission Flow from a holiday drive last year"]:::act
end
subgraph T1_1["If online"]
direction LR
T1_1_0["they pre-register at /f/register"]:::act
end
T1_s((Start)) --> T1_0 --> T1_1 --> T1_2["intake checks for them, then registers the household"]:::act --> T1_3["a pantry volunteer finds them by name and gives them food"]:::act --> T1_4["intake sees them among this month’s new households"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_0 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4
style T1_1 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## food-bank/processes/holiday-drive.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["a holiday food drive"]
direction TB
subgraph T1_r0[" "]
direction LR
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["the director sets up the drive with a goal"]:::act --> T1_2["the warehouse lead logs {number of loads} loads"]:::act --> T1_3["development thanks {number of large} large donors by email"]:::act --> T1_4["the director checks the total against the goal"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## food-bank/processes/shift-to-hours.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["a volunteer shift from signup to hours"]
direction TB
subgraph T1_r0[" "]
direction LR
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["the director notes the volunteer hours so far"]:::act --> T1_2["the coordinator puts up next week’s shifts"]:::act --> T1_3["{number of online} volunteers sign up at /f/volunteer"]:::act --> T1_4["the coordinator turns each sign-up into a Shift Signup"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_5["the coordinator calls volunteers to fill each short shift"]:::act --> T1_6["after the shifts the coordinator marks who came"]:::act --> T1_7["the director sees the hours"]:::act --> T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## food-bank/setup.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["an admin sets up the food bank"]
direction TB
subgraph T1_r0[" "]
direction LR
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["Sign in (ADMIN.email, ADMIN.password)"]:::act --> T1_2["objects, fields and layouts"]:::act --> T1_3["profiles and users"]:::act --> T1_4["email accounts"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_5["views and dashboards"]:::act --> T1_6["public forms"]:::act --> T1_7["home pages and sidebars"]:::act --> T1_8["first day: agencies, sites and shifts"]:::act --> T1_9["each person signs in to their own home page and sidebar"]:::act --> T1_10["Snapshot org"]:::act --> T1_turn1(("↴")):::turn
end
subgraph T1_r2[" "]
direction LR
T1_e((Pass))
end
T1_r0 ~~~ T1_r1 ~~~ T1_r2
end
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1_r2 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## youth-mentoring/generate.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["the mentoring program's {SIZE} run"]
direction LR
subgraph T1_1["↻ Repeat RUN.weeks times"]
direction LR
T1_1_0["week {week} of {RUN.weeks}"]:::act
end
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1 --> T1_2["the reports match what was entered {ledger}"]:::act --> T1_3["Snapshot org"]:::act --> T1_e((Pass))
end
style T1_1 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## youth-mentoring/processes/making-a-match.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["the youth who has waited longest is matched"]
direction TB
subgraph T1_r0[" "]
direction LR
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["the program manager matches the youth at the top of the waiting list"]:::act --> T1_2["the admin hands it to {specialist.name} with a first check-in task"]:::act --> T1_3["{specialist.name} sees the match and the task"]:::act --> T1_4["{other.name} cannot see it"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## youth-mentoring/processes/mentor-to-approved.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["a mentor applies and is approved"]
direction TB
subgraph T1_r0[" "]
direction LR
subgraph T1_3["If outcome is 'dropped'"]
direction TB
subgraph T1_3_y["Yes"]
direction LR
T1_3_y_0["they stop answering, so recruitment declines the application"]:::act
end
subgraph T1_3_n["Otherwise"]
direction LR
T1_3_n_0["recruitment records each check as it comes back"]:::act
end
T1_3_y ~~~ T1_3_n
end
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["they apply at /f/mentor"]:::act --> T1_2["recruitment takes the application, interviews them and asks for the checks"]:::act --> T1_3 --> T1_4["Sign out"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_5["the program manager sees where they stand in the pipeline"]:::act --> T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_3_y fill:none,stroke:#C8C8C8
style T1_3_n fill:none,stroke:#C8C8C8
style T1_3 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## youth-mentoring/processes/monthly-check-in.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["a month of check-ins with a safety flag"]
direction TB
subgraph T1_r0[" "]
direction LR
subgraph T1_2["If peek"]
direction LR
T1_2_0["the other specialist’s match link reaches them by mistake"]:::act
end
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["a mentor sends their report at /f/mentor-report"]:::act --> T1_2 --> T1_3["{specialist.name} works through their matches"]:::act --> T1_4["the program manager sees the flag, puts the match on hold and follows up"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_e((Pass))
end
T1_r0 ~~~ T1_r1
end
style T1_2 fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```

## youth-mentoring/setup.spec.ts

```mermaid
flowchart TB
classDef act fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef turn font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T1["an admin sets up the mentoring program"]
direction TB
subgraph T1_r0[" "]
direction LR
T1_s((Start)) --> T1_0["Set timeout test"]:::act --> T1_1["Sign in (ADMIN.email, ADMIN.password)"]:::act --> T1_2["objects, fields and layouts"]:::act --> T1_3["profiles and users"]:::act --> T1_4["email accounts"]:::act --> T1_turn0(("↴")):::turn
end
subgraph T1_r1[" "]
direction LR
T1_5["views and dashboards"]:::act --> T1_6["public forms"]:::act --> T1_7["home pages and sidebars"]:::act --> T1_8["first day: schools, cleared mentors, waiting youth and running matches"]:::act --> T1_9["each person signs in to their own home page and sidebar"]:::act --> T1_10["Snapshot org"]:::act --> T1_turn1(("↴")):::turn
end
subgraph T1_r2[" "]
direction LR
T1_e((Pass))
end
T1_r0 ~~~ T1_r1 ~~~ T1_r2
end
style T1_r0 fill:none,stroke:none
style T1_r1 fill:none,stroke:none
style T1_r2 fill:none,stroke:none
style T1 fill:#F1F1EF,stroke:#C8C8C8
```
