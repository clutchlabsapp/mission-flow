## Key

```mermaid
%%{init: {"theme": "default"}}%%
flowchart LR
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
K0{{"Log in<br><i>I am logged in as ...</i>"}}:::login
K1[("Set up test data<br><i>a new Riverside student</i>")]:::setup
K2>"Open a page<br><i>I open the ... page</i>"]:::go
K3["Click<br><i>I click #quot;...#quot;</i>"]:::clicks
K4[/"Fill in a form<br><i>I fill in: ...</i>"/]:::form
K5[["Save or delete<br><i>I save</i>"]]:::save
K6(["Check<br><i>I see #quot;...#quot;</i>"]):::chk
K_loop["↻ a loop: for every ..."]
K_if["If ... (a choice)"]
K0 ~~~ K1 ~~~ K2
K3 ~~~ K4 ~~~ K5
K6 ~~~ K_loop ~~~ K_if
style K_loop fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style K_if fill:#FFFFFF,stroke:#888780,stroke-dasharray:5 4,color:#333333
```

## Contents

- [tests/arts-center](#testsarts-center)
  - [Building and filling a term](#building-and-filling-a-term)
    - [Two courses overfill, a place opens in each, and an empty course is cancelled](#two-courses-overfill-a-place-opens-in-each-and-an-empty-course-is-cancelled)
  - [A course keeps its own numbers](#a-course-keeps-its-own-numbers)
    - [A student withdraws, and the first on the waitlist takes the place](#a-student-withdraws-and-the-first-on-the-waitlist-takes-the-place)
    - [An enrollment is deleted outright, and the course stops counting it](#an-enrollment-is-deleted-outright-and-the-course-stops-counting-it)
  - [Staff read the dashboards shared with them](#staff-read-the-dashboards-shared-with-them)
    - [The front desk sees its own two dashboards, and development sees the money](#the-front-desk-sees-its-own-two-dashboards-and-development-sees-the-money)
    - [An enrolled student isn't counted as waiting](#an-enrolled-student-isnt-counted-as-waiting)
  - [Staff email several people at once, from the right address](#staff-email-several-people-at-once-from-the-right-address)
    - [The development director thanks a donor from the giving address, copying the board](#the-development-director-thanks-a-donor-from-the-giving-address-copying-the-board)
    - [The education director sends as herself once the account allows it](#the-education-director-sends-as-herself-once-the-account-allows-it)
    - [A person's second address is offered, and an email to it is kept on their record](#a-persons-second-address-is-offered-and-an-email-to-it-is-kept-on-their-record)
  - [The app reads well in English and in a second language](#the-app-reads-well-in-english-and-in-a-second-language)
    - [All the app's screens open in both languages, with no English left over](#all-the-apps-screens-open-in-both-languages-with-no-english-left-over)
  - [A course keeps its first and last enrollment](#a-course-keeps-its-first-and-last-enrollment)
    - [Enrollments arrive out of order, undated and on the same day](#enrollments-arrive-out-of-order-undated-and-on-the-same-day)
  - [A form on a partner's website](#a-form-on-a-partners-website)
    - [Visitors send the form from the partner's site, in both of its looks](#visitors-send-the-form-from-the-partners-site-in-both-of-its-looks)
  - [The front desk starts the day](#the-front-desk-starts-the-day)
    - [A membership is sold from the home page and found in the Members list](#a-membership-is-sold-from-the-home-page-and-found-in-the-members-list)
    - [An old bookmark to the reports still lands on Views](#an-old-bookmark-to-the-reports-still-lands-on-views)
    - [The front desk looks up "<question>" in the help (↻ for each question in 'dashboard', 'membership', 'files')](#the-front-desk-looks-up-question-in-the-help--for-each-question-in-dashboard-membership-files)
  - [A month at the arts center](#a-month-at-the-arts-center)
    - [The reports add up to everything people entered](#the-reports-add-up-to-everything-people-entered)
  - [A gift shop order is paid for online](#a-gift-shop-order-is-paid-for-online)
    - [Two deliveries by two people add up](#two-deliveries-by-two-people-add-up)
    - [A customer pays through Square's sandbox, and gets their money back](#a-customer-pays-through-squares-sandbox-and-gets-their-money-back)
  - [A grant from application to final report](#a-grant-from-application-to-final-report)
    - [A declined grant stays in the pipeline, with no report due](#a-declined-grant-stays-in-the-pipeline-with-no-report-due)
    - [A grant is awarded, paid and reported on](#a-grant-is-awarded-paid-and-reported-on)
    - [A restricted grant is tied to its program and paid in two parts](#a-restricted-grant-is-tied-to-its-program-and-paid-in-two-parts)
  - [A new member's paperwork](#a-new-members-paperwork)
    - [A family's paperwork is filed, and the day's other joins are printed](#a-familys-paperwork-is-filed-and-the-days-other-joins-are-printed)
  - [A member signs up for a class at a discount](#a-member-signs-up-for-a-class-at-a-discount)
    - [A family joins online, then enrolls two children at the member price](#a-family-joins-online-then-enrolls-two-children-at-the-member-price)
    - [An adult joins at the desk on the <plan> plan and takes a class (↻ for each plan in 'Individual', 'Patron'; dues in '60', '250'; method in 'Cash', 'Card'; discount in '10', '20'; paid in '198', '176')](#an-adult-joins-at-the-desk-on-the-plan-plan-and-takes-a-class--for-each-plan-in-individual-patron-dues-in-60-250-method-in-cash-card-discount-in-10-20-paid-in-198-176)
    - [A member waits for a place in a full course, and pays nothing yet](#a-member-waits-for-a-place-in-a-full-course-and-pays-nothing-yet)
  - [Staff reset a forgotten password with a code from their email](#staff-reset-a-forgotten-password-with-a-code-from-their-email)
    - [Rosa forgets her password, and resets it with the emailed code](#rosa-forgets-her-password-and-resets-it-with-the-emailed-code)
    - [Setup's front page says password reset is on once email can be sent](#setups-front-page-says-password-reset-is-on-once-email-can-be-sent)
  - [The front desk records how a person likes to be known](#the-front-desk-records-how-a-person-likes-to-be-known)
    - [Everything a person tells the front desk about themselves is kept](#everything-a-person-tells-the-front-desk-about-themselves-is-kept)
    - [The demographic choices are the standard ones, in their order](#the-demographic-choices-are-the-standard-ones-in-their-order)
    - [A birthday in the future is refused, and today is not](#a-birthday-in-the-future-is-refused-and-today-is-not)
  - [An administrator rebrands the center](#an-administrator-rebrands-the-center)
    - [The new look shows to everyone, and can be put back](#the-new-look-shows-to-everyone-and-can-be-put-back)
  - [A ticket is refunded](#a-ticket-is-refunded)
    - [The front desk is allowed to refund one ticket, and the other stays paid](#the-front-desk-is-allowed-to-refund-one-ticket-and-the-other-stays-paid)
  - [The education director reworks a view and a dashboard](#the-education-director-reworks-a-view-and-a-dashboard)
    - [A tile follows its view when the view is filtered](#a-tile-follows-its-view-when-the-view-is-filtered)
  - [The exhibition team reads the season records](#the-exhibition-team-reads-the-season-records)
    - [A rule shares the big exhibition, and a second one shares the rest](#a-rule-shares-the-big-exhibition-and-a-second-one-shares-the-rest)
  - [Setup's front page, and the details to send when asking for help](#setups-front-page-and-the-details-to-send-when-asking-for-help)
    - [The front page counts what the arts center holds, and says why password reset is off](#the-front-page-counts-what-the-arts-center-holds-and-says-why-password-reset-is-off)
    - [The support details name nobody](#the-support-details-name-nobody)
  - [Setting up the arts center](#setting-up-the-arts-center)
    - [An administrator builds the arts center, and staff enter its first day](#an-administrator-builds-the-arts-center-and-staff-enter-its-first-day)
  - [The admin shares out Setup, one part at a time](#the-admin-shares-out-setup-one-part-at-a-time)
    - [Each admin permission opens its own pages and no others](#each-admin-permission-opens-its-own-pages-and-no-others)
    - [A profile says what it is for, in the list of profiles](#a-profile-says-what-it-is-for-in-the-list-of-profiles)
  - [Records that update each other can't go round for ever](#records-that-update-each-other-cant-go-round-for-ever)
    - [Crews and stages that keep the one changed last from each other settle, and saving goes on](#crews-and-stages-that-keep-the-one-changed-last-from-each-other-settle-and-saving-goes-on)
    - [Totals that add each other up are refused in Setup](#totals-that-add-each-other-up-are-refused-in-setup)
- [tests/food-bank](#testsfood-bank)
  - [Today follows the organization's time zone](#today-follows-the-organizations-time-zone)
    - [A view of today's loads changes with the time zone, and changes back](#a-view-of-todays-loads-changes-with-the-time-zone-and-changes-back)
    - [A pickup time reads the same on a computer anywhere in the world](#a-pickup-time-reads-the-same-on-a-computer-anywhere-in-the-world)
  - [A new household gets food on their first visit](#a-new-household-gets-food-on-their-first-visit)
    - [A family registers before they come](#a-family-registers-before-they-come)
    - [Someone already in MissionFlow walks in, and isn't added again](#someone-already-in-missionflow-walks-in-and-isnt-added-again)
    - [A couple with no phone or email walks in](#a-couple-with-no-phone-or-email-walks-in)
  - [Formatting an email with the editor's buttons](#formatting-an-email-with-the-editors-buttons)
    - [A thank-you note with bold, italic, a link and a list, sent as it looks](#a-thank-you-note-with-bold-italic-a-link-and-a-list-sent-as-it-looks)
  - [A month at the food bank](#a-month-at-the-food-bank)
    - [The reports add up to everything people entered](#the-reports-add-up-to-everything-people-entered-1)
  - [A partner's address is entered with its country's own regions](#a-partners-address-is-entered-with-its-countrys-own-regions)
    - [The warehouse lead enters a donor company in Illinois, then a supplier in Ontario](#the-warehouse-lead-enters-a-donor-company-in-illinois-then-a-supplier-in-ontario)
    - [A country with no list of regions keeps a box to type in](#a-country-with-no-list-of-regions-keeps-a-box-to-type-in)
  - [User groups share the heavy loads](#user-groups-share-the-heavy-loads)
    - [The helpers read heavy loads only while the rule is on](#the-helpers-read-heavy-loads-only-while-the-rule-is-on)
  - [A holiday food drive](#a-holiday-food-drive)
    - [A load logged under the wrong program is moved, and the drive adds up](#a-load-logged-under-the-wrong-program-is-moved-and-the-drive-adds-up)
  - [A household keeps its first site and last pounds](#a-household-keeps-its-first-site-and-last-pounds)
    - [Visits arrive out of order, and one comes from an old paper log](#visits-arrive-out-of-order-and-one-comes-from-an-old-paper-log)
  - [A household's year at the pantry](#a-households-year-at-the-pantry)
    - [A visit entered twice is spotted and deleted, and the year adds up](#a-visit-entered-twice-is-spotted-and-deleted-and-the-year-adds-up)
  - [Last year's households are imported](#last-years-households-are-imported)
    - [A misspelt church stops one household until the file is corrected](#a-misspelt-church-stops-one-household-until-the-file-is-corrected)
  - [An administrator checks the nightly jobs](#an-administrator-checks-the-nightly-jobs)
    - [The clean-up runs now, is paused, and goes again](#the-clean-up-runs-now-is-paused-and-goes-again)
    - [The clean-up moves to <schedule>, then back to its own schedule (↻ for each how often in '1 days', '7 days', '3 days', '15 minutes'; start in '2026-12-01T04:20', '2026-12-02T02:45', '2026-12-01T02:45', '2026-12-01T09:05'; schedule in 'Daily at 04:20', 'Wednesdays at 02:45', 'Every 3 days at 02:45', 'Every 15 minutes, from 09:05')](#the-clean-up-moves-to-schedule-then-back-to-its-own-schedule--for-each-how-often-in-1-days-7-days-3-days-15-minutes-start-in-2026-12-01t0420-2026-12-02t0245-2026-12-01t0245-2026-12-01t0905-schedule-in-daily-at-0420-wednesdays-at-0245-every-3-days-at-0245-every-15-minutes-from-0905)
  - [Setup and data entry take fewer steps](#setup-and-data-entry-take-fewer-steps)
    - [A new household starts in its first box, with Owner after the fields](#a-new-household-starts-in-its-first-box-with-owner-after-the-fields)
    - [A link from far down a page opens the next page at its top](#a-link-from-far-down-a-page-opens-the-next-page-at-its-top)
    - [Income band choices are put in the order the intake desk needs](#income-band-choices-are-put-in-the-order-the-intake-desk-needs)
    - [A section moved to the top of the layout opens the form](#a-section-moved-to-the-top-of-the-layout-opens-the-form)
    - [An exported view is corrected in a spreadsheet and imported back onto the same records](#an-exported-view-is-corrected-in-a-spreadsheet-and-imported-back-onto-the-same-records)
  - [A deleted food load comes back from the recycle bin](#a-deleted-food-load-comes-back-from-the-recycle-bin)
    - [One of two deleted loads is restored, and the other is deleted for good](#one-of-two-deleted-loads-is-restored-and-the-other-is-deleted-for-good)
  - [Putting a record's related lists in order](#putting-a-records-related-lists-in-order)
    - [Moving Distributions above Shifts on a site's page](#moving-distributions-above-shifts-on-a-sites-page)
  - [Rough edges smoothed over](#rough-edges-smoothed-over)
    - [A help bubble closes when you tap away from it](#a-help-bubble-closes-when-you-tap-away-from-it)
    - [Copy works on a page served without https](#copy-works-on-a-page-served-without-https)
    - [Turning someone off asks first](#turning-someone-off-asks-first)
    - [Every editor can be saved from its foot as well as its top](#every-editor-can-be-saved-from-its-foot-as-well-as-its-top)
    - [The first group says why nothing can go inside it yet](#the-first-group-says-why-nothing-can-go-inside-it-yet)
    - [My account can be reached on any screen size](#my-account-can-be-reached-on-any-screen-size)
    - [A change in Setup › Objects says it still needs saving](#a-change-in-setup--objects-says-it-still-needs-saving)
    - [A slow list says it is loading](#a-slow-list-says-it-is-loading)
    - [The sign-in code box can be filled by a password manager](#the-sign-in-code-box-can-be-filled-by-a-password-manager)
  - [Setting up the food bank](#setting-up-the-food-bank)
    - [An administrator builds the food bank, and staff enter its first day](#an-administrator-builds-the-food-bank-and-staff-enter-its-first-day)
  - [A volunteer shift, from signing up to hours](#a-volunteer-shift-from-signing-up-to-hours)
    - [Three shifts fill up, one volunteer signs up twice, and one doesn't come](#three-shifts-fill-up-one-volunteer-signs-up-twice-and-one-doesnt-come)
  - [An administrator tidies the warehouse's sidebar](#an-administrator-tidies-the-warehouses-sidebar)
    - [A link to a guide is added for the warehouse, then taken off](#a-link-to-a-guide-is-added-for-the-warehouse-then-taken-off)
  - [Views filter on choices picked from a list, and group by owner](#views-filter-on-choices-picked-from-a-list-and-group-by-owner)
    - [A view of women who can be contacted, filtered on lists](#a-view-of-women-who-can-be-contacted-filtered-on-lists)
    - [Tasks summarized by who owns them](#tasks-summarized-by-who-owns-them)
  - [Views as boards, calendars and grids](#views-as-boards-calendars-and-grids)
    - [Moving a task's card to another column changes its status](#moving-a-tasks-card-to-another-column-changes-its-status)
    - [Someone who can only read the records can't move their cards](#someone-who-can-only-read-the-records-cant-move-their-cards)
    - [A calendar of shifts shows each on its day](#a-calendar-of-shifts-shows-each-on-its-day)
    - [Saving every changed row of a grid keeps the good ones when one is refused](#saving-every-changed-row-of-a-grid-keeps-the-good-ones-when-one-is-refused)
    - [New at the top of a grid adds an empty row there, which saves as a new task](#new-at-the-top-of-a-grid-adds-an-empty-row-there-which-saves-as-a-new-task)
    - [On a long grid, New at the bottom adds the row at the bottom](#on-a-long-grid-new-at-the-bottom-adds-the-row-at-the-bottom)
  - [Choosing the view a list opens on](#choosing-the-view-a-list-opens-on)
    - [A pinned view is the one the list opens on, until it is unpinned](#a-pinned-view-is-the-one-the-list-opens-on-until-it-is-unpinned)
    - [A pinned view follows me to a new browser](#a-pinned-view-follows-me-to-a-new-browser)
- [tests/youth-mentoring](#testsyouth-mentoring)
  - [Another tool gets an API token](#another-tool-gets-an-api-token)
    - [A token acts as the program manager, and stops when it is paused or revoked](#a-token-acts-as-the-program-manager-and-stops-when-it-is-paused-or-revoked)
  - [A mentor's application file](#a-mentors-application-file)
    - [A check fails, is run again, and the mentor is cleared until the first one expires](#a-check-fails-is-run-again-and-the-mentor-is-cleared-until-the-first-one-expires)
    - [A pronoun an administrator adds on Person can be chosen on My account](#a-pronoun-an-administrator-adds-on-person-can-be-chosen-on-my-account)
  - [An administrator installs a plugin from the catalog](#an-administrator-installs-a-plugin-from-the-catalog)
    - [A plugin is checked, installed and taken away again](#a-plugin-is-checked-installed-and-taken-away-again)
  - [An administrator changes the referral form](#an-administrator-changes-the-referral-form)
    - [A new question is asked, answered and taken off again](#a-new-question-is-asked-answered-and-taken-off-again)
  - [The recruitment checkers read the match file](#the-recruitment-checkers-read-the-match-file)
    - [A checker reads a match and puts it on hold, and Jamal never sees it](#a-checker-reads-a-match-and-puts-it-on-hold-and-jamal-never-sees-it)
  - [Staff comment on a person and attach files](#staff-comment-on-a-person-and-attach-files)
    - [A comment and two files are added, read by a specialist, and removed](#a-comment-and-two-files-are-added-read-by-a-specialist-and-removed)
  - [The first sign-in on a new install](#the-first-sign-in-on-a-new-install)
    - [A mistyped password is caught, and the data is kept safe](#a-mistyped-password-is-caught-and-the-data-is-kept-safe)
  - [A month at the mentoring program](#a-month-at-the-mentoring-program)
    - [The reports add up to everything people entered](#the-reports-add-up-to-everything-people-entered-2)
  - [A match keeps its own history](#a-match-keeps-its-own-history)
    - [A match is made, handed over, checked in on and closed](#a-match-is-made-handed-over-checked-in-on-and-closed)
  - [Text typed in a lookup box isn't mistaken for a record](#text-typed-in-a-lookup-box-isnt-mistaken-for-a-record)
    - [A misspelt school is pointed out, and then cleared, picked and emptied](#a-misspelt-school-is-pointed-out-and-then-cleared-picked-and-emptied)
    - [A visitor to the referral form can't send a school they only typed](#a-visitor-to-the-referral-form-cant-send-a-school-they-only-typed)
    - [An administrator can't set a default school they only typed](#an-administrator-cant-set-a-default-school-they-only-typed)
  - [The youth who has waited longest is matched](#the-youth-who-has-waited-longest-is-matched)
    - [A match is made and handed to Jamal, and Ana can't see it](#a-match-is-made-and-handed-to-jamal-and-ana-cant-see-it)
    - [A mentor whose checks have expired is refused, so another is chosen](#a-mentor-whose-checks-have-expired-is-refused-so-another-is-chosen)
  - [A match's numbers keep themselves](#a-matchs-numbers-keep-themselves)
    - [Check-ins logged out of order are counted right](#check-ins-logged-out-of-order-are-counted-right)
    - [A mentor's clearance lapses, and no check-in goes in until it is renewed](#a-mentors-clearance-lapses-and-no-check-in-goes-in-until-it-is-renewed)
  - [A mentor goes from applying to approved](#a-mentor-goes-from-applying-to-approved)
    - [All three checks come back clear, and the mentor is approved](#all-three-checks-come-back-clear-and-the-mentor-is-approved)
    - [An old reference check has expired, and is done again](#an-old-reference-check-has-expired-and-is-done-again)
    - [A failed <check> check declines the application (↻ for each check in 'Criminal', 'Driving', 'References')](#a-failed-check-check-declines-the-application--for-each-check-in-criminal-driving-references)
    - [An applicant stops answering, and is declined](#an-applicant-stops-answering-and-is-declined)
  - [A month of check-ins, with a safety concern](#a-month-of-check-ins-with-a-safety-concern)
    - [The mentor reports online, and the guardian raises a concern on a call](#the-mentor-reports-online-and-the-guardian-raises-a-concern-on-a-call)
    - [The concern comes in the online report, and another specialist's match stays closed to Ana](#the-concern-comes-in-the-online-report-and-another-specialists-match-stays-closed-to-ana)
  - [An administrator adds a language of their own](#an-administrator-adds-a-language-of-their-own)
    - [Swahili is added, translated and read](#swahili-is-added-translated-and-read)
    - [Words can't be changed while they are being saved](#words-cant-be-changed-while-they-are-being-saved)
  - [A password that is too long is refused, with the reason](#a-password-that-is-too-long-is-refused-with-the-reason)
    - [The administrator is told why, and exactly 72 characters works](#the-administrator-is-told-why-and-exactly-72-characters-works)
  - [A plugin's public pages](#a-plugins-public-pages)
    - [An administrator puts a plugin's page on the web, makes it the front page, and takes it down](#an-administrator-puts-a-plugins-page-on-the-web-makes-it-the-front-page-and-takes-it-down)
    - [A plugin page's script can't read MissionFlow as the person who opens it](#a-plugin-pages-script-cant-read-missionflow-as-the-person-who-opens-it)
  - [An administrator turns on a plugin, and staff use its screen](#an-administrator-turns-on-a-plugin-and-staff-use-its-screen)
    - [Program staff use the plugin's screen, and it goes when the plugin does](#program-staff-use-the-plugins-screen-and-it-goes-when-the-plugin-does)
    - [A plugin's screen shows its grants as a board, a calendar and a grid](#a-plugins-screen-shows-its-grants-as-a-board-a-calendar-and-a-grid)
  - [Staff record who a young person's family and contacts are](#staff-record-who-a-young-persons-family-and-contacts-are)
    - [A guardian added on a young person's page shows on both pages](#a-guardian-added-on-a-young-persons-page-shows-on-both-pages)
    - [Ending or changing a relationship on one side changes the other](#ending-or-changing-a-relationship-on-one-side-changes-the-other)
    - [Deleting either side, or a person, removes both sides](#deleting-either-side-or-a-person-removes-both-sides)
    - [A person can't be related to themselves, or have the same relationship twice](#a-person-cant-be-related-to-themselves-or-have-the-same-relationship-twice)
    - [Match support can read relationships but not add them](#match-support-can-read-relationships-but-not-add-them)
    - [A roll-up counts a person's guardians while they last](#a-roll-up-counts-a-persons-guardians-while-they-last)
    - [An administrator adds a relationship type, which needs its reverse](#an-administrator-adds-a-relationship-type-which-needs-its-reverse)
    - [An import with both halves of a pair makes one pair](#an-import-with-both-halves-of-a-pair-makes-one-pair)
  - [Setting up the mentoring program](#setting-up-the-mentoring-program)
    - [An administrator builds the mentoring program, and staff enter its first day](#an-administrator-builds-the-mentoring-program-and-staff-enter-its-first-day)
  - [A password someone else gives you is only for a while](#a-password-someone-else-gives-you-is-only-for-a-while)
    - [A new user is told their password is temporary, and replaces it](#a-new-user-is-told-their-password-is-temporary-and-replaces-it)
    - [A password an administrator resets is temporary too](#a-password-an-administrator-resets-is-temporary-too)
  - [An administrator updates a plugin whose new release clashes with their field](#an-administrator-updates-a-plugin-whose-new-release-clashes-with-their-field)
    - [The plugin's own fields are locked, and the administrator's can be renamed and deleted](#the-plugins-own-fields-are-locked-and-the-administrators-can-be-renamed-and-deleted)
    - [Their field is renamed out of the way, and keeps its values through the update](#their-field-is-renamed-out-of-the-way-and-keeps-its-values-through-the-update)
    - [Their field is deleted to make way, and the rest of the grant is kept](#their-field-is-deleted-to-make-way-and-the-rest-of-the-grant-is-kept)

# tests/arts-center

## Building and filling a term

### Two courses overfill, a place opens in each, and an empty course is cancelled

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {ana}")]:::setup
T_1[("And a new person, {ben}")]:::setup
T_2[("And a new person, {cleo}")]:::setup
T_3[("And a new person, {dev}")]:::setup
T_4[("And a new person, {eli}")]:::setup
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
T_5{{"And I am logged in as the education director"}}:::login
T_6[("When I create a new Initiative:<br>Name: Summer {n} term<br>Type: Other<br>Status: Planned<br>Start Date: in 60 days<br>End Date: in 150 days")]:::setup
subgraph T_7["↻ for every one of these"]
direction LR
T_7_0[("And I create a new Course for every one of these:<br>Course title: Term: Teaching artist: Room: Day and time: Sessions: Capacity: Fee: Age range<br>Letterpress {n}: Summer {n} term: Jordan O'Neill: Print shop: Wed 6–9pm: 6: 2: 190: Adults<br>Glazing {n}: Summer {n} term: Mei Tanaka: Ceramics studio: Tue 6–8pm: 8: 1: 220: Adults<br>Basket weaving {n}: Summer {n} term: Adaeze Okonkwo: Painting studio: Thu 10–12: 4: 3: 60: All ages")]:::setup
T_7_0 -->|"next"| T_7_0
end
subgraph T_8["↻ for every one of these visitors"]
direction LR
T_8_0[/"And I fill in the #quot;Class registration#quot; form as eve…"/]:::form
T_8_0 -->|"next"| T_8_0
end
T_9{{"And I log in as Sam Okafor"}}:::login
T_10>"And I open the #quot;Class registration#quot; entry from {ana}"]:::go
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7_0
T_7_0 --> T_8_0
T_8_0 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11(["Then the entry says #quot;{ana.email}#quot;"]):::chk
subgraph T_12["↻ for every one of these students from their entry"]
direction LR
T_12_0["When I enroll every one of these students from their entry:<br>Student: Class: Member: Fee: Status<br>{ana}: Letterpress {n}: yes: 190: Enrolled<br>{ben}: Letterpress {n}: no: 190: Enrolled<br>{cleo}: Letterpress {n}: no: 190: Waitlist<br>{dev}: Glazing {n}: no: 220: Enrolled<br>{eli}: Glazing {n}: yes: 220: Waitlist"]:::clicks
T_12_0 -->|"next"| T_12_0
end
T_13(["Then the Course #quot;Letterpress {n}#quot; shows:<br>Enrolled: 2<br>Waitlisted: 1<br>Fees collected: 361"]):::chk
T_14["When I edit the Enrollment #quot;{ben} – Letterpress {n}#quot;:<br>Status: Withdrawn"]:::clicks
T_15(["Then the record shows:<br>Status: Withdrawn"]):::chk
T_16["When I edit the Enrollment #quot;{dev} – Glazing {n}#quot;:<br>Status: Withdrawn"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12_0
T_12_0 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the record shows:<br>Status: Withdrawn"]):::chk
T_18{{"When I log in as the education director"}}:::login
T_19["And I edit the Enrollment #quot;{cleo} – Letterpress {n}#quot;:<br>Status: Enrolled"]:::clicks
T_20>"And I open the Person #quot;{cleo}#quot;"]:::go
T_21["And I email {cleo} from the open record, with the subject #quot;A place opened in Letterpress {n}#quot;"]:::clicks
T_22["And I edit the Enrollment #quot;{eli} – Glazing {n}#quot;:<br>Status: Enrolled"]:::clicks
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23>"And I open the Person #quot;{eli}#quot;"]:::go
T_24["And I email {eli} from the open record, with the subject #quot;A place opened in Glazing {n}#quot;"]:::clicks
T_25(["Then the Course #quot;Letterpress {n}#quot; shows:<br>Enrolled: 2<br>Waitlisted: 0"]):::chk
T_26(["And the Course #quot;Glazing {n}#quot; shows:<br>Enrolled: 1<br>Waitlisted: 0"]):::chk
T_27[["When I remove the Course #quot;Basket weaving {n}#quot;"]]:::save
T_28(["Then search finds 0 Course called #quot;Basket weaving {n}#quot;"]):::chk
T_turn4(("↴")):::turn
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_28
T_28 --> T_turn4
end
subgraph T_r5[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4 ~~~ T_r5
end
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_12 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T_r5 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A course keeps its own numbers

### A student withdraws, and the first on the waitlist takes the place

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {ana}")]:::setup
T_1[("And a new person, {ben}")]:::setup
T_2[("And a new person, {cleo}")]:::setup
T_3{{"And I am logged in as the education director"}}:::login
T_4[("When I create a new Course:<br>Course title: Raku firing {n}<br>Term: Spring term<br>Teaching artist: Mei Tanaka<br>Room: Ceramics studio<br>Day and time: Sun 2–5pm<br>Sessions: 4<br>Capacity: 2<br>Fee: 120<br>Age range: Adults")]:::setup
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
T_5(["Then the Course #quot;Raku firing {n}#quot; shows:<br>Enrolled: 0<br>Waitlisted: 0<br>Fees collected: 0<br>Places left: 2"]):::chk
T_6{{"When I log in as the front desk"}}:::login
subgraph T_7["↻ for every one of these students to the Course #quot;#quot;"]
direction LR
T_7_0["And I add every one of these students to the Course #quot;Raku firing {n}#quot;:<br>Student: Status: Discount applied: Paid amount<br>{ana}: Enrolled: 10: 108<br>{ben}: Enrolled: 0: 120<br>{cleo}: Waitlist: : "]:::clicks
T_7_0 -->|"next"| T_7_0
end
T_8(["Then the Course #quot;Raku firing {n}#quot; shows:<br>Enrolled: 2<br>Waitlisted: 1<br>Fees collected: 228<br>Places left: 0"]):::chk
T_9["When I edit the Enrollment #quot;{ana} – Raku firing {n}#quot;:<br>Status: Withdrawn"]:::clicks
T_10(["Then the Course #quot;Raku firing {n}#quot; shows:<br>Enrolled: 1<br>Waitlisted: 1<br>Fees collected: 120<br>Places left: 1"]):::chk
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7_0
T_7_0 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11["When I edit the Enrollment #quot;{cleo} – Raku firing {n}#quot;:<br>Status: Enrolled<br>Discount applied: 10<br>Paid amount: 108"]:::clicks
T_12(["Then the Course #quot;Raku firing {n}#quot; shows:<br>Enrolled: 2<br>Waitlisted: 0<br>Fees collected: 228<br>Places left: 0"]):::chk
T_13{{"When I log in as the education director"}}:::login
T_14>"And I open the #quot;Course fill#quot; view"]:::go
T_15(["Then the view shows for #quot;Raku firing {n}#quot;:<br>Enrolled: 2<br>Waitlisted: 0<br>Fees collected: 228<br>Places left: 0"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### An enrollment is deleted outright, and the course stops counting it

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {ana}")]:::setup
T_1[("And a new person, {ben}")]:::setup
T_2[("And a new person, {cleo}")]:::setup
T_3{{"And I am logged in as the education director"}}:::login
T_4[("When I create a new Course:<br>Course title: Raku firing {n}<br>Term: Spring term<br>Teaching artist: Mei Tanaka<br>Room: Ceramics studio<br>Day and time: Sun 2–5pm<br>Sessions: 4<br>Capacity: 2<br>Fee: 120<br>Age range: Adults")]:::setup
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
T_5(["Then the Course #quot;Raku firing {n}#quot; shows:<br>Enrolled: 0<br>Waitlisted: 0<br>Fees collected: 0<br>Places left: 2"]):::chk
T_6{{"When I log in as the front desk"}}:::login
subgraph T_7["↻ for every one of these students to the Course #quot;#quot;"]
direction LR
T_7_0["And I add every one of these students to the Course #quot;Raku firing {n}#quot;:<br>Student: Status: Discount applied: Paid amount<br>{ana}: Enrolled: 10: 108<br>{ben}: Enrolled: 0: 120<br>{cleo}: Waitlist: : "]:::clicks
T_7_0 -->|"next"| T_7_0
end
T_8(["Then the Course #quot;Raku firing {n}#quot; shows:<br>Enrolled: 2<br>Waitlisted: 1<br>Fees collected: 228<br>Places left: 0"]):::chk
T_9{{"When I log in as the admin"}}:::login
T_10[["And I remove the Enrollment #quot;{ben} – Raku firing {n}#quot;"]]:::save
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7_0
T_7_0 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11{{"And I log in as the front desk"}}:::login
T_12(["Then the Course #quot;Raku firing {n}#quot; shows:<br>Enrolled: 1<br>Waitlisted: 1<br>Fees collected: 108<br>Places left: 1"]):::chk
T_13["When I edit the Enrollment #quot;{cleo} – Raku firing {n}#quot;:<br>Status: Enrolled<br>Discount applied: 0<br>Paid amount: 120"]:::clicks
T_14(["Then the Course #quot;Raku firing {n}#quot; shows:<br>Enrolled: 2<br>Waitlisted: 0<br>Fees collected: 228<br>Places left: 0"]):::chk
T_15{{"When I log in as the education director"}}:::login
T_16>"And I open the #quot;Course fill#quot; view"]:::go
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the view shows for #quot;Raku firing {n}#quot;:<br>Enrolled: 2<br>Waitlisted: 0<br>Fees collected: 228<br>Places left: 0"]):::chk
T_e((Pass)):::ends
T_17 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Staff read the dashboards shared with them

### The front desk sees its own two dashboards, and development sees the money

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {member}")]:::setup
T_1[("And a new person, {student}")]:::setup
T_2{{"And I am logged in as the front desk"}}:::login
T_3[("When I create a new Supporter, {member}")]:::setup
T_4[("And I create a new Program Participant, {student}")]:::setup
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
T_5[("And I create a new Member:<br>Member name: {member}<br>Person: {member}<br>Plan: Family<br>Start date: 12 months ago<br>End date: in 14 days<br>Status: Active")]:::setup
T_6(["Then the record shows:<br>End date: in 14 days"]):::chk
T_7[("When I create a new Enrollment:<br>Enrollment: {student} – Screen printing<br>Course: Screen printing<br>Student: {student}<br>Member: {member}<br>Status: Waitlist")]:::setup
T_8(["Then the record shows:<br>Status: Waitlist"]):::chk
T_9(["And I am offered only the #quot;Classes#quot; and #quot;Membership#quot; dashboards"]):::chk
T_10>"When I open the #quot;Membership#quot; dashboard"]:::go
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
T_11(["Then its tiles are #quot;Members by plan, Ending in 30 days, Revenue by source#quot;"]):::chk
T_12(["And the #quot;Ending in 30 days#quot; tile counts at least 1"]):::chk
T_13(["And the #quot;Members by plan#quot; tile measures #quot;records#quot;"]):::chk
T_14(["And the #quot;Members by plan#quot; tile is a chart, with no figure of its own"]):::chk
T_15(["And the #quot;Revenue by source#quot; tile says #quot;This tile's view is gone, or is not shared with you#quot;"]):::chk
T_16(["And the #quot;Ending in 30 days#quot; tile on the #quot;Membership#quot; dashboard counts what the #quot;Memberships ending in the next 30 days#quot; view does"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17>"When I open the #quot;Classes#quot; dashboard"]:::go
T_18(["Then the #quot;On a waitlist#quot; tile counts at least 1"]):::chk
T_19(["And the #quot;On a waitlist#quot; tile on the #quot;Classes#quot; dashboard counts what the #quot;Waitlisted students by course#quot; view does"]):::chk
T_20>"When I open the #quot;Membership#quot; dashboard"]:::go
T_21["And I note the figure on the #quot;Ending in 30 days#quot; tile"]:::clicks
T_22{{"And I log in as the development director"}}:::login
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then I am offered only the #quot;Development#quot; and #quot;Membership#quot; dashboards"]):::chk
T_24>"When I open the #quot;Membership#quot; dashboard"]:::go
T_25(["Then the #quot;Revenue by source#quot; tile measures #quot;sum of amount#quot;"]):::chk
T_26(["And the #quot;Ending in 30 days#quot; tile shows the figure I noted"]):::chk
T_e((Pass)):::ends
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### An enrolled student isn't counted as waiting

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {member}")]:::setup
T_1[("And a new person, {student}")]:::setup
T_2{{"And I am logged in as the front desk"}}:::login
T_3[("When I create a new Supporter, {member}")]:::setup
T_4[("And I create a new Program Participant, {student}")]:::setup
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
T_5[("And I create a new Member:<br>Member name: {member}<br>Person: {member}<br>Plan: Family<br>Start date: 12 months ago<br>End date: in 14 days<br>Status: Active")]:::setup
T_6(["Then the record shows:<br>End date: in 14 days"]):::chk
T_7>"When I open the #quot;Classes#quot; dashboard"]:::go
T_8["And I note the figure on the #quot;On a waitlist#quot; tile"]:::clicks
T_9[("And I create a new Enrollment:<br>Enrollment: {student} – Screen printing<br>Course: Screen printing<br>Student: {student}<br>Status: Enrolled")]:::setup
T_10(["Then the record shows:<br>Status: Enrolled"]):::chk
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
T_11>"When I open the #quot;Classes#quot; dashboard"]:::go
T_12(["Then the #quot;On a waitlist#quot; tile shows the figure I noted"]):::chk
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

## Staff email several people at once, from the right address

### The development director thanks a donor from the giving address, copying the board

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow that keeps the email it sends")]:::setup
T_1[("And a new person with a surname no one else has, {donor}")]:::setup
T_2[("And a new person with a surname no one else has, {spouse}")]:::setup
T_3[("And a new person with a surname no one else has, {board}")]:::setup
T_4{{"And I am logged in as the admin"}}:::login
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
T_5["When I add the From address #quot;giving@arts.example.org#quot;, named #quot;Riverside Giving#quot;, sent through #quot;Arts center#quot;, for the #quot;Development#quot; profile"]:::clicks
T_6[("And I create a new Supporter, {donor}")]:::setup
T_7[("And I create a new Supporter, {spouse}")]:::setup
T_8[("And I create a new Supporter, {board}")]:::setup
T_9{{"And I log in as the front desk"}}:::login
T_10>"And I open the Person #quot;{donor}#quot;"]:::go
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
T_11["And I start an email from the open record"]:::clicks
T_12(["Then I can send it from:<br>Riverside Arts Center <hello@arts.example.org>"]):::chk
T_13{{"When I log in as the development director"}}:::login
T_14>"And I open the Person #quot;{donor}#quot;"]:::go
T_15["And I start an email from the open record"]:::clicks
T_16(["Then I can send it from:<br>Riverside Arts Center <hello@arts.example.org><br>Riverside Giving <giving@arts.example.org>"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17["When I send it from #quot;giving@arts.example.org#quot;"]:::clicks
T_18["And I add {spouse} to To, found by their surname"]:::clicks
T_19["And I type #quot;family-{n}@example.net#quot; in To"]:::clicks
T_20[["And I take #quot;family-{n}@example.net#quot; out of To"]]:::save
T_21["And I add {board} to Cc, found by their surname"]:::clicks
T_22["And I type #quot;treasurer-{n}@example.org#quot; in Bcc"]:::clicks
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23["And I write the subject #quot;Thank you, {donor.first} {n}#quot; and a short message"]:::clicks
T_24["And I send it"]:::clicks
T_25(["Then the open record's email #quot;Thank you, {donor.first} {n}#quot; shows:<br>From: giving@arts.example.org<br>To: {donor.email}, {spouse.email}<br>Cc: {board.email}<br>Bcc: treasurer-{n}@example.org"]):::chk
T_26(["And the email #quot;Thank you, {donor.first} {n}#quot; went out as:<br>From: giving@arts.example.org<br>To: {donor.email}, {spouse.email}<br>Cc: {board.email}<br>Bcc: treasurer-{n}@example.org"]):::chk
T_e((Pass)):::ends
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### The education director sends as herself once the account allows it

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow that keeps the email it sends")]:::setup
T_1[("And a new person, {parent}")]:::setup
T_2{{"And I am logged in as the admin"}}:::login
T_3["When I let the #quot;Education#quot; profile send as themselves through #quot;Arts center#quot;"]:::clicks
T_4[("And I create a new Supporter, {parent}")]:::setup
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
T_5{{"And I log in as the education director"}}:::login
T_6>"And I open the Person #quot;{parent}#quot;"]:::go
T_7["And I start an email from the open record"]:::clicks
T_8(["Then I can send it from:<br>Riverside Arts Center <hello@arts.example.org><br>Priya Nair <priya@arts.example.org>"]):::chk
T_9["When I send it from #quot;priya@arts.example.org#quot;"]:::clicks
T_10["And I write the subject #quot;About the spring class {n}#quot; and a short message"]:::clicks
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
T_11["And I send it"]:::clicks
T_12(["Then the email #quot;About the spring class {n}#quot; went out as:<br>From: priya@arts.example.org<br>To: {parent.email}"]):::chk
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

### A person's second address is offered, and an email to it is kept on their record

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow that keeps the email it sends")]:::setup
T_1[("And a new person with a surname no one else has, {member}")]:::setup
T_2{{"And I am logged in as the front desk"}}:::login
T_3[("When I create a new Person:<br>First Name: {member.first}<br>Last Name: {member.last}<br>Email: {member.email}<br>Alternate Email: work-{n}@example.org<br>Type: Supporter")]:::setup
T_4["And I start an email from the open record"]:::clicks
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
T_5(["Then typing #quot;{member.last}#quot; in To offers #quot;work-{n}@example.org#quot;, as their #quot;Alternate Email#quot;"]):::chk
T_6[["When I take #quot;{member.email}#quot; out of To"]]:::save
T_7(["Then Send is off, as To has nobody in it"]):::chk
T_8["When I add #quot;work-{n}@example.org#quot; to To, found by typing #quot;work-{n}#quot;"]:::clicks
T_9["And I write the subject #quot;Your membership card {n}#quot; and a short message"]:::clicks
T_10["And I send it"]:::clicks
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
T_11(["Then the email #quot;Your membership card {n}#quot; went out as:<br>From: hello@arts.example.org<br>To: work-{n}@example.org"]):::chk
T_12(["And search finds 1 Interaction called #quot;Your membership card {n}#quot;"]):::chk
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

## The app reads well in English and in a second language

### All the app's screens open in both languages, with no English left over

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1[("And a new person, {someone}")]:::setup
T_2[("And a new person, {relative}")]:::setup
T_3{{"And I am logged in as the admin"}}:::login
T_4>"When I open the languages and let people choose the run's second language"]:::go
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
T_5[("And I create a new Supporter, {someone}")]:::setup
T_6[("And I create a new Supporter, {relative}")]:::setup
T_7["And I add {relative} as {someone}'s #quot;Sibling#quot;"]:::clicks
subgraph T_8["↻ for every screen"]
direction LR
T_8_0(["Then every screen opens in English with no errors, its tab naming it"]):::chk
T_8_0 -->|"next"| T_8_0
end
T_9[/"When I choose the second language on my account"/]:::form
subgraph T_10["↻ for every screen"]
direction LR
T_10_0(["Then every screen opens in the second language with none of the app's words in English"]):::chk
T_10_0 -->|"next"| T_10_0
end
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8_0
T_8_0 --> T_9
T_9 --> T_10_0
T_10_0 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_10 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A course keeps its first and last enrollment

### Enrollments arrive out of order, undated and on the same day

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {middle}")]:::setup
T_1[("And a new person, {newest}")]:::setup
T_2[("And a new person, {oldest}")]:::setup
T_3[("And a new person, {undated}")]:::setup
T_4[("And a new person, {tiedOldest}")]:::setup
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
T_5[("And a new person, {tiedNewest}")]:::setup
T_6{{"And I am logged in as the education director"}}:::login
T_7[("When I create a new Course:<br>Course title: Glass blowing {n}<br>Term: Spring term<br>Teaching artist: Adaeze Okonkwo<br>Room: Painting studio<br>Day and time: Fri 3:30pm<br>Sessions: 4<br>Capacity: 8<br>Fee: 95<br>Age range: Adults")]:::setup
T_8(["Then the Course #quot;Glass blowing {n}#quot; shows:<br>First enrollment: —<br>Last enrollment paid: —<br>Enrolled: 0<br>Fees collected: 0"]):::chk
subgraph T_9["↻ for every one of these students to the Course #quot;#quot;"]
direction LR
T_9_0["When I add every one of these students to the Course #quot;Glass blowing {n}#quot;:<br>Student: Status: Enrolled on: Paid amount<br>{middle}: Enrolled: 21 days ago: 95<br>{newest}: Enrolled: today: 106<br>{oldest}: Enrolled: 42 days ago: 118"]:::clicks
T_9_0 -->|"next"| T_9_0
end
T_10(["Then the Course #quot;Glass blowing {n}#quot; shows:<br>First enrollment: {oldest}<br>Last enrollment paid: 106<br>Enrolled: 3"]):::chk
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_9_0
T_9_0 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
subgraph T_11["↻ for every one of these students to the Course #quot;#quot;"]
direction LR
T_11_0["When I add every one of these students to the Course #quot;Glass blowing {n}#quot;:<br>Student: Status: Paid amount<br>{undated}: Enrolled: 132"]:::clicks
T_11_0 -->|"next"| T_11_0
end
T_12(["Then the Course #quot;Glass blowing {n}#quot; shows:<br>First enrollment: {oldest}<br>Last enrollment paid: 106<br>Enrolled: 4"]):::chk
subgraph T_13["↻ for every one of these students to the Course #quot;#quot;"]
direction LR
T_13_0["When I add every one of these students to the Course #quot;Glass blowing {n}#quot;:<br>Student: Status: Enrolled on: Paid amount<br>{tiedOldest}: Enrolled: 42 days ago: 136"]:::clicks
T_13_0 -->|"next"| T_13_0
end
T_14(["Then the Course #quot;Glass blowing {n}#quot; shows:<br>First enrollment: {oldest}<br>Last enrollment paid: 106<br>Enrolled: 5"]):::chk
subgraph T_15["↻ for every one of these students to the Course #quot;#quot;"]
direction LR
T_15_0["When I add every one of these students to the Course #quot;Glass blowing {n}#quot;:<br>Student: Status: Enrolled on: Paid amount<br>{tiedNewest}: Enrolled: today: 148"]:::clicks
T_15_0 -->|"next"| T_15_0
end
T_16(["Then the Course #quot;Glass blowing {n}#quot; shows:<br>First enrollment: {oldest}<br>Last enrollment paid: 148<br>Enrolled: 6"]):::chk
T_turn2(("↴")):::turn
T_11_0 --> T_12
T_12 --> T_13_0
T_13_0 --> T_14
T_14 --> T_15_0
T_15_0 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17{{"When I log in as the front desk"}}:::login
T_18(["Then the Course #quot;Glass blowing {n}#quot; shows:<br>First enrollment: {oldest}<br>Last enrollment paid: 148"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_9 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_11 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_13 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_15 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A form on a partner's website

### Visitors send the form from the partner's site, in both of its looks

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {first}")]:::setup
T_1[("And a new person, {second}")]:::setup
T_2{{"And I am logged in as the admin"}}:::login
T_3[("When I create a new form for studio visits, #quot;Studio visits {n}#quot;")]:::setup
T_4["And I add its code to the partner's page #quot;/ours#quot;, in #quot;MissionFlow's look#quot;"]:::clicks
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
T_5["And I add its code to the partner's page #quot;/theirs#quot;, in #quot;The site's own look#quot;"]:::clicks
T_6>"And I open the languages and let people choose #quot;Spanish#quot;"]:::go
T_7(["Then the form on the partner's page #quot;/ours#quot; keeps its own colours"]):::chk
T_8(["And the form on the partner's page #quot;/theirs#quot; takes the partner's colours"]):::chk
T_9(["And the form on the partner's page #quot;/ours#quot; points out missing answers, and sends nothing"]):::chk
T_10(["And the form on the partner's page #quot;/theirs#quot; points out missing answers, and sends nothing"]):::chk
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
T_11[/"When I fill in the form on the partner's page #quot;/ou…"/]:::form
T_12[/"And I fill in the form on the partner's page #quot;/the…"/]:::form
T_13(["Then a visitor who reads Spanish is told what they missed in Spanish on the partner's page #quot;/ours#quot;"]):::chk
T_14{{"When I log in as the front desk"}}:::login
T_15>"And I open the #quot;Studio visits {n}#quot; entries"]:::go
T_16(["Then there are 2 entries"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["And there is 1 entry with #quot;{first}#quot; and #quot;Ceramics#quot;"]):::chk
T_18(["And there is 1 entry with #quot;{second}#quot; and #quot;Dance#quot;"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## The front desk starts the day

### A membership is sold from the home page and found in the Members list

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {member}")]:::setup
T_1{{"And I am logged in as the front desk"}}:::login
T_2(["Then I see the heading #quot;Front desk#quot;"]):::chk
T_3(["And I see the heading #quot;Waitlisted students by course#quot;"]):::chk
T_4(["And I see the heading #quot;Memberships ending in the next 30 days#quot;"]):::chk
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
T_5[("When I create a new Supporter, {member}")]:::setup
T_6>"And I go to the #quot;Home#quot; page from the menu"]:::go
T_7[/"And I fill in the form on the home page:<br>Member nam…"/]:::form
T_8[["And I save the form on the home page"]]:::save
T_9(["Then the home page says #quot;Saved {member}#quot;"]):::chk
T_10>"When I go to the #quot;Members#quot; page from the menu"]:::go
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
T_11(["Then I land on #quot;/o/member#quot;"]):::chk
T_12[/"When I search the #quot;Members#quot; list for #quot;{member}#quot;"/]:::form
T_13(["Then the list has 1 record"]):::chk
T_14["When I click #quot;{member}#quot; in the list"]:::clicks
T_15(["Then the record shows:<br>Plan: Individual<br>End date: in 200 days"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### An old bookmark to the reports still lands on Views

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the front desk"}}:::login
T_1>"When I open the address #quot;/reports#quot;"]:::go
T_2(["Then I land on #quot;/views#quot;"]):::chk
T_3(["And I see #quot;Memberships ending in the next 30 days#quot;"]):::chk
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

### The front desk looks up "<question>" in the help (↻ for each question in 'dashboard', 'membership', 'files')

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the front desk"}}:::login
T_1>"When I open the address #quot;/help#quot;"]:::go
T_2(["Then I see the heading #quot;Help#quot;"]):::chk
T_3(["And the help has no page about #quot;Audit log#quot;"]):::chk
T_4[/"When I search the help for #quot;<question>#quot;"/]:::form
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
T_5["And I click the first help page found"]:::clicks
T_6(["Then the help shows that page"]):::chk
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

## A month at the arts center

### The reports add up to everything people entered

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
subgraph T_0["↻ for every week at the arts center"]
direction LR
T_0_0["When I play out every week at the arts center"]:::clicks
T_0_0 -->|"next"| T_0_0
end
T_1{{"And I log in as the admin"}}:::login
subgraph T_2["↻ for every view in the model has records"]
direction LR
T_2_0(["Then every view in the model has records"]):::chk
T_2_0 -->|"next"| T_2_0
end
subgraph T_3["↻ for every total matches what was entered"]
direction LR
T_3_0(["And every total matches what was entered"]):::chk
T_3_0 -->|"next"| T_3_0
end
T_4[["When I save this as a demo"]]:::save
T_turn0(("↴")):::turn
T_s --> T_0_0
T_0_0 --> T_1
T_1 --> T_2_0
T_2_0 --> T_3_0
T_3_0 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_0 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A gift shop order is paid for online

### Two deliveries by two people add up

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1[("When I create a new Shop Item:<br>Item name: Glazed mug {n}<br>Price: 12.50")]:::setup
T_2[("And I create a new order form for the shop, #quot;Gift shop orders {n}#quot;")]:::setup
T_3{{"And I log in as Rosa Delgado"}}:::login
T_4[("And I create a new Stock Delivery:<br>Delivery: Glazed mug {n}, delivery 1<br>Item: Glazed mug {n}<br>Quantity: 7<br>Received on: today")]:::setup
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
T_5{{"And I log in as Sam Okafor"}}:::login
T_6[("And I create a new Stock Delivery:<br>Delivery: Glazed mug {n}, delivery 2<br>Item: Glazed mug {n}<br>Quantity: 5<br>Received on: today")]:::setup
T_7{{"When I log in as Rosa Delgado"}}:::login
T_8(["Then the Shop Item #quot;Glazed mug {n}#quot; shows:<br>Stock received: 12<br>In stock: 12"]):::chk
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

### A customer pays through Square's sandbox, and gets their money back

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1[("When I create a new Shop Item:<br>Item name: Glazed mug {n}<br>Price: 12.50")]:::setup
T_2[("And I create a new order form for the shop, #quot;Gift shop orders {n}#quot;")]:::setup
T_3{{"And I log in as Rosa Delgado"}}:::login
T_4[("And I create a new Stock Delivery:<br>Delivery: Glazed mug {n}, delivery 1<br>Item: Glazed mug {n}<br>Quantity: 7<br>Received on: today")]:::setup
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
T_5{{"And I log in as Sam Okafor"}}:::login
T_6[("And I create a new Stock Delivery:<br>Delivery: Glazed mug {n}, delivery 2<br>Item: Glazed mug {n}<br>Quantity: 5<br>Received on: today")]:::setup
T_7[("Given a new person, {customer}")]:::setup
T_8["And an access token for Square's sandbox"]:::clicks
T_9{{"When I log in as the admin"}}:::login
T_10["And I connect Square"]:::clicks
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
T_11["And I order 6 of #quot;Glazed mug {n}#quot; on the #quot;Gift shop orders {n}#quot; form as {customer}, and pay 75.00 on Square"]:::clicks
T_12{{"And I log in as Rosa Delgado"}}:::login
T_13>"And I open the payment from {customer} on the #quot;Gift shop orders {n}#quot; form"]:::go
T_14(["Then the payment of #quot;75.00 USD#quot; is #quot;Paid#quot;"]):::chk
T_15["When I note the payment's id"]:::clicks
T_16[("And I create a new Shop Order:<br>Order: {customer}, Glazed mug {n}<br>Item: Glazed mug {n}<br>Quantity: 6<br>Customer email: {customer.email}<br>Amount paid: 75<br>Payment ID: {payment}")]:::setup
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the record shows:<br>Payment ID: {payment}"]):::chk
T_18(["And the Shop Item #quot;Glazed mug {n}#quot; shows:<br>Sold: 6<br>In stock: 6"]):::chk
T_19{{"When I log in as the admin"}}:::login
T_20>"And I open the payment from {customer} on the #quot;Gift shop orders {n}#quot; form"]:::go
T_21["And I click #quot;Refund#quot; and confirm"]:::clicks
T_22(["Then Square has been asked for the refund"]):::chk
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A grant from application to final report

### A declined grant stays in the pipeline, with no report due

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the development director"}}:::login
T_1[("When I create a new Group:<br>Name: Harbor Arts Fund {n}<br>Type: Foundation<br>Website: https://harborfund{n}.example.org")]:::setup
T_2[("And I create a new Grant:<br>Grant name: Youth ceramics {n}<br>Funder: Harbor Arts Fund {n}<br>Stage: Prospect<br>Amount asked: 24000<br>Application deadline: in 20 days")]:::setup
T_3["And I edit the Grant #quot;Youth ceramics {n}#quot;:<br>Stage: Applied"]:::clicks
T_4(["Then the record shows:<br>Stage: Applied"]):::chk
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
T_5["When I edit the Grant #quot;Youth ceramics {n}#quot;:<br>Stage: Declined"]:::clicks
T_6>"And I open the #quot;Grant pipeline by stage#quot; view"]:::go
T_7(["Then the view lists #quot;Youth ceramics {n}#quot; under #quot;Declined#quot;"]):::chk
T_8>"When I open the #quot;Grant reports due in the next 60 days#quot; view"]:::go
T_9(["Then the view doesn't list #quot;Youth ceramics {n}#quot;"]):::chk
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

### A grant is awarded, paid and reported on

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the development director"}}:::login
T_1[("When I create a new Group:<br>Name: Harbor Arts Fund {n}<br>Type: Foundation<br>Website: https://harborfund{n}.example.org")]:::setup
T_2[("And I create a new Grant:<br>Grant name: Youth ceramics {n}<br>Funder: Harbor Arts Fund {n}<br>Stage: Prospect<br>Amount asked: 24000<br>Application deadline: in 20 days")]:::setup
T_3["And I edit the Grant #quot;Youth ceramics {n}#quot;:<br>Stage: Applied"]:::clicks
T_4(["Then the record shows:<br>Stage: Applied"]):::chk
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
T_5["When I edit the Grant #quot;Youth ceramics {n}#quot;:<br>Stage: Awarded<br>Amount awarded: 19200<br>Report due: in 50 days"]:::clicks
T_6(["Then the record shows:<br>Amount awarded: 19200"]):::chk
T_7[("When I create a new Transaction:<br>Direction: Incoming<br>Amount: 19200<br>Stage: Received<br>Date: today<br>Method: Bank Transfer<br>Group: Harbor Arts Fund {n}<br>Revenue source: Grants<br>Restriction: Unrestricted")]:::setup
T_8[("And I create a new Task:<br>Subject: Write the report for Youth ceramics {n}<br>Status: Open<br>Priority: High<br>Due Date: in 20 days<br>Group: Harbor Arts Fund {n}")]:::setup
T_9>"And I open the #quot;Grant reports due in the next 60 days#quot; view"]:::go
T_10(["Then the view lists #quot;Youth ceramics {n}#quot;"]):::chk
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
T_11>"When I open the address #quot;/o/task#quot;"]:::go
T_12["And I click #quot;Write the report for Youth ceramics {n}#quot; in the list"]:::clicks
T_13["And I edit the Task #quot;Write the report for Youth ceramics {n}#quot;:<br>Status: Done"]:::clicks
T_14(["Then the record shows:<br>Status: Done"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A restricted grant is tied to its program and paid in two parts

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the development director"}}:::login
T_1[("When I create a new Group:<br>Name: Harbor Arts Fund {n}<br>Type: Foundation<br>Website: https://harborfund{n}.example.org")]:::setup
T_2[("And I create a new Grant:<br>Grant name: Youth ceramics {n}<br>Funder: Harbor Arts Fund {n}<br>Stage: Prospect<br>Amount asked: 24000<br>Application deadline: in 20 days")]:::setup
T_3["And I edit the Grant #quot;Youth ceramics {n}#quot;:<br>Stage: Applied"]:::clicks
T_4(["Then the record shows:<br>Stage: Applied"]):::chk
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
T_5[("When I create a new Initiative:<br>Name: Youth ceramics {n} program<br>Type: Grant Cycle<br>Status: Active<br>Start Date: today<br>End Date: in 365 days")]:::setup
T_6["And I edit the Grant #quot;Youth ceramics {n}#quot;:<br>Stage: Awarded<br>Amount awarded: 24000<br>Report due: in 25 days<br>Restriction: Spend on the program only<br>Program: Youth ceramics {n} program"]:::clicks
T_7(["Then the record shows:<br>Amount awarded: 24000<br>Restriction: Spend on the program only<br>Program: Youth ceramics {n} program"]):::chk
T_8[("When I create a new Transaction:<br>Direction: Incoming<br>Amount: 12000<br>Stage: Received<br>Date: today<br>Method: Bank Transfer<br>Group: Harbor Arts Fund {n}<br>Revenue source: Grants<br>Restriction: Program Restricted")]:::setup
T_9[("And I create a new Transaction:<br>Direction: Incoming<br>Amount: 12000<br>Stage: Committed<br>Date: in 180 days<br>Method: Bank Transfer<br>Group: Harbor Arts Fund {n}<br>Revenue source: Grants<br>Restriction: Program Restricted")]:::setup
T_10(["Then the record shows:<br>Stage: Committed<br>Restriction: Program Restricted"]):::chk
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
T_11>"When I open the #quot;Grant reports due in the next 60 days#quot; view"]:::go
T_12(["Then the view lists #quot;Youth ceramics {n}#quot;"]):::chk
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

## A new member's paperwork

### A family's paperwork is filed, and the day's other joins are printed

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {parent}")]:::setup
T_1[("And a new relative of {parent}'s, {sister}")]:::setup
T_2[("And a new relative of {parent}'s, {brother}")]:::setup
T_3[("And a new person, {neighbor}")]:::setup
T_4[("And a new person, {patron}")]:::setup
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
T_5[/"When I fill in the #quot;Join or renew#quot; form as a visit…"/]:::form
T_6[/"And I fill in the #quot;Join or renew#quot; form as a visito…"/]:::form
T_7[/"And I fill in the #quot;Join or renew#quot; form as a visito…"/]:::form
T_8{{"And I log in as the admin"}}:::login
T_9(["Then the send log has #quot;Welcome to Riverside Arts Center#quot; to {parent}"]):::chk
T_10(["And the send log has #quot;Welcome to Riverside Arts Center#quot; to {neighbor}"]):::chk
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
T_11(["And the send log has #quot;Welcome to Riverside Arts Center#quot; to {patron}"]):::chk
T_12{{"When I log in as Sam Okafor"}}:::login
T_13[("And I create a new Family membership from the #quot;Join or renew#quot; entry from {parent}, with {sister} and {brother}")]:::setup
T_14[["And I save the #quot;Join or renew#quot; entry from {parent} as a PDF in the files of the Member #quot;{parent.last} family#quot;"]]:::save
T_15(["Then the PDF is in the files of the Member #quot;{parent.last} family#quot;"]):::chk
T_16[["When I save the #quot;Join or renew#quot; entries from {neighbor} and {patron} as one PDF"]]:::save
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the PDF has 2 pages"]):::chk
T_e((Pass)):::ends
T_17 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A member signs up for a class at a discount

### A family joins online, then enrolls two children at the member price

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {parent}")]:::setup
T_1[("And a new relative of {parent}'s, {sister}")]:::setup
T_2[("And a new relative of {parent}'s, {brother}")]:::setup
T_3[/"When I fill in the #quot;Join or renew#quot; form as a visit…"/]:::form
T_4{{"And I log in as the education director"}}:::login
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
T_5>"And I open the #quot;Enrollments by course#quot; view"]:::go
T_6{{"And I log in as the front desk"}}:::login
T_7>"And I open the #quot;Join or renew#quot; entry from {parent}"]:::go
T_8[("And I create a new Group:<br>Name: {parent.last} household<br>Type: Family")]:::setup
T_9[("And I create a new Supporter, {parent}, in the group #quot;{parent.last} household#quot;")]:::setup
T_10[("And I create a new Program Participant, {sister}, in the group #quot;{parent.last} household#quot;")]:::setup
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
T_11[("And I create a new Program Participant, {brother}, in the group #quot;{parent.last} household#quot;")]:::setup
T_12[("And I create a new Member:<br>Member name: {parent.last} family<br>Person: {parent}<br>Plan: Family<br>Start date: today<br>End date: in 12 months<br>Status: Active<br>Auto-renew: yes")]:::setup
T_13[("And I create a new Transaction:<br>Direction: Incoming<br>Amount: 150<br>Stage: Received<br>Date: today<br>Method: Check<br>Person: {parent}<br>Revenue source: Dues")]:::setup
T_14(["Then I see #quot;$150.00#quot;"]):::chk
T_15[/"When I choose the status #quot;Member created#quot; for the…"/]:::form
T_16[("And I create a new Enrollment:<br>Enrollment: {sister} – Hip-hop dance<br>Course: Hip-hop dance<br>Student: {sister}<br>Member: {parent.last} family<br>Status: Enrolled<br>Discount applied: 10<br>Paid amount: 108")]:::setup
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the record shows:<br>Paid amount: 108"]):::chk
T_18[("When I create a new Enrollment:<br>Enrollment: {brother} – Digital illustration<br>Course: Digital illustration<br>Student: {brother}<br>Member: {parent.last} family<br>Status: Enrolled<br>Discount applied: 10<br>Paid amount: 180")]:::setup
T_19(["Then the record shows:<br>Paid amount: 180"]):::chk
T_20[("When I create a new Transaction:<br>Direction: Incoming<br>Amount: 288<br>Stage: Received<br>Date: today<br>Method: Card<br>Person: {parent}<br>Revenue source: Class fees")]:::setup
T_21{{"And I log in as the education director"}}:::login
T_22(["Then the #quot;Enrollments by course#quot; view has changed since I first opened it:<br>Group: Records<br>Hip-hop dance: 1<br>Digital illustration: 1"]):::chk
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### An adult joins at the desk on the <plan> plan and takes a class (↻ for each plan in 'Individual', 'Patron'; dues in '60', '250'; method in 'Cash', 'Card'; discount in '10', '20'; paid in '198', '176')

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {member}")]:::setup
T_1{{"And I am logged in as the education director"}}:::login
T_2>"When I open the #quot;Enrollments by course#quot; view"]:::go
T_3{{"And I log in as the front desk"}}:::login
T_4[("And I create a new Supporter, {member}")]:::setup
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
T_5[("And I create a new Member:<br>Member name: {member}<br>Person: {member}<br>Plan: <plan><br>Start date: today<br>End date: in 12 months<br>Status: Active<br>Auto-renew: no")]:::setup
T_6[("And I create a new Transaction:<br>Direction: Incoming<br>Amount: <dues><br>Stage: Received<br>Date: today<br>Method: <method><br>Person: {member}<br>Revenue source: Dues")]:::setup
T_7[("And I create a new Enrollment:<br>Enrollment: {member} – Wheel throwing basics<br>Course: Wheel throwing basics<br>Student: {member}<br>Member: {member}<br>Status: Enrolled<br>Discount applied: <discount><br>Paid amount: <paid>")]:::setup
T_8(["Then the record shows:<br>Paid amount: <paid>"]):::chk
T_9[("When I create a new Transaction:<br>Direction: Incoming<br>Amount: <paid><br>Stage: Received<br>Date: today<br>Method: Card<br>Person: {member}<br>Revenue source: Class fees")]:::setup
T_10{{"And I log in as the education director"}}:::login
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
T_11(["Then the #quot;Enrollments by course#quot; view has changed since I first opened it:<br>Group: Records<br>Wheel throwing basics: 1"]):::chk
T_e((Pass)):::ends
T_11 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A member waits for a place in a full course, and pays nothing yet

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {member}")]:::setup
T_1[("And a new person, {early}")]:::setup
T_2{{"And I am logged in as the education director"}}:::login
T_3[("When I create a new Course:<br>Course title: Mosaic for two {n}<br>Term: Spring term<br>Teaching artist: Mei Tanaka<br>Room: Ceramics studio<br>Sessions: 6<br>Capacity: 1<br>Fee: 150")]:::setup
T_4{{"And I log in as the front desk"}}:::login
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
subgraph T_5["↻ for every one of these people"]
direction LR
T_5_0[("And I create a new Member for every one of these people:<br>Person: Plan<br>{early}: Individual<br>{member}: Individual")]:::setup
T_5_0 -->|"next"| T_5_0
end
subgraph T_6["↻ for every one of these students to the Course #quot;#quot;"]
direction LR
T_6_0["And I add every one of these students to the Course #quot;Mosaic for two {n}#quot;:<br>Student: Member: Status: Discount applied: Paid amount<br>{early}: {early}: Enrolled: 10: 135<br>{member}: {member}: Waitlist: : "]:::clicks
T_6_0 -->|"next"| T_6_0
end
T_7(["Then the Course #quot;Mosaic for two {n}#quot; shows:<br>Enrolled: 1<br>Waitlisted: 1<br>Places left: 0<br>Fees collected: 135"]):::chk
T_8{{"When I log in as the education director"}}:::login
T_9>"And I open the #quot;Waitlisted students by course#quot; view"]:::go
T_10(["Then the view lists #quot;{member}#quot; under #quot;Mosaic for two {n}#quot;"]):::chk
T_turn1(("↴")):::turn
T_5_0 --> T_6_0
T_6_0 --> T_7
T_7 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_5 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_6 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Staff reset a forgotten password with a code from their email

### Rosa forgets her password, and resets it with the emailed code

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow that keeps the email it sends")]:::setup
T_1["When Rosa Delgado asks for a code to reset their password"]:::clicks
T_2(["Then the reset email to Rosa Delgado has a 6-digit code, and no password"]):::chk
T_3["When I type a wrong code"]:::clicks
T_4(["Then the reset page says #quot;That code isn't right, or no longer works#quot;"]):::chk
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
T_5["When I type the code from the email, and choose a new password"]:::clicks
T_6(["Then Rosa Delgado signs in with the new password, and not the old one"]):::chk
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

### Setup's front page says password reset is on once email can be sent

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow that keeps the email it sends")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2(["Then Setup's front page says forgotten passwords can be reset by email"]):::chk
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## The front desk records how a person likes to be known

### Everything a person tells the front desk about themselves is kept

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {member}")]:::setup
T_1{{"And I am logged in as the front desk"}}:::login
T_2[("When I create a new Person:<br>First Name: {member.first}<br>Last Name: {member.last}<br>Preferred First Name: Sunny<br>Pronouns: she/they<br>Name Pronunciation: SUN-ee<br>Birthday: 9000 days ago<br>Gender: Non-binary<br>Race / Ethnicity: Asian, White<br>Email: {member.email}<br>Alternate Email: sunny-{n}@example.net<br>Type: Supporter")]:::setup
T_3(["Then the record shows:<br>Preferred First Name: Sunny<br>Pronouns: she/they<br>Name Pronunciation: SUN-ee<br>Birthday: 9000 days ago<br>Gender: Non-binary<br>Race / Ethnicity: Asian, White<br>Alternate Email: sunny-{n}@example.net"]):::chk
T_4["When I edit the Person #quot;{member}#quot;:<br>Gender: Prefer not to say<br>Race / Ethnicity: Prefer not to say"]:::clicks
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
T_5(["Then the record shows:<br>Gender: Prefer not to say<br>Race / Ethnicity: Asian, White, Prefer not to say"]):::chk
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

### The demographic choices are the standard ones, in their order

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the front desk"}}:::login
T_1(["Then a new Person offers these #quot;Gender#quot; choices, in order:<br>Woman<br>Man<br>Non-binary<br>Another gender<br>Prefer not to say"]):::chk
T_2(["And a new Person offers these #quot;Race / Ethnicity#quot; ticks, in order:<br>American Indian or Alaska Native<br>Asian<br>Black or African American<br>Hispanic or Latino<br>Middle Eastern or North African<br>Native Hawaiian or Pacific Islander<br>White<br>Prefer not to say"]):::chk
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A birthday in the future is refused, and today is not

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {member}")]:::setup
T_1{{"And I am logged in as the front desk"}}:::login
T_2(["Then MissionFlow refuses a new Person, saying #quot;Birthday cannot be in the future#quot;:<br>First Name: {member.first}<br>Last Name: {member.last}<br>Email: {member.email}<br>Birthday: in 3 days"]):::chk
T_3[("When I create a new Person:<br>First Name: {member.first}<br>Last Name: {member.last}<br>Email: {member.email}<br>Birthday: today")]:::setup
T_4(["Then the record shows:<br>Birthday: today"]):::chk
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

## An administrator rebrands the center

### The new look shows to everyone, and can be put back

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1>"When I go to the #quot;Overview#quot; page from the menu"]:::go
T_2(["Then I see the heading #quot;Setup#quot;"]):::chk
T_3(["And the overview counts at least 5 users"]):::chk
T_4(["And I see the heading #quot;Recent setup changes#quot;"]):::chk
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
T_5>"When I go to the #quot;Branding#quot; page from the menu"]:::go
T_6["And I note the name and colours the app has now"]:::clicks
T_7[/"And I fill in the app's name as #quot;Lantern Arts {n}#quot;…"/]:::form
T_8[["And I save the branding"]]:::save
T_9["And I add a logo"]:::clicks
T_10["And I edit the title of #quot;Waitlisted students by course#quot; on the #quot;Front desk#quot; home page to #quot;Waiting for a place#quot;"]:::clicks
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
T_11["And I log out"]:::clicks
T_12(["Then the sign-in page has the name #quot;Lantern Arts {n}#quot; and the new logo"]):::chk
T_13{{"When I log in as the front desk"}}:::login
T_14(["Then I see the heading #quot;Waiting for a place#quot;"]):::chk
T_15(["And I don't see the heading #quot;Waitlisted students by course#quot;"]):::chk
T_16{{"When I log in as the admin"}}:::login
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17["And I edit the title of #quot;Waitlisted students by course#quot; on the #quot;Front desk#quot; home page to #quot;#quot;"]:::clicks
T_18>"And I go to the #quot;Branding#quot; page from the menu"]:::go
T_19[["And I remove the logo"]]:::save
T_20[/"And I fill in the name and colours the app had bef…"/]:::form
T_21[["And I save the branding"]]:::save
T_22["And I log out"]:::clicks
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then the sign-in page has the name and logo it had before"]):::chk
T_e((Pass)):::ends
T_23 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A ticket is refunded

### The front desk is allowed to refund one ticket, and the other stays paid

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow with a pretend Square")]:::setup
T_1[("And a new person, {cancels}")]:::setup
T_2[("And a new person, {comes}")]:::setup
T_3{{"And I am logged in as the admin"}}:::login
T_4["When I connect Square"]:::clicks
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
T_5(["Then I see #quot;Connected to Stand-in Arts#quot;"]):::chk
T_6[("When I create a new ticket form, #quot;Workshop tickets {n}#quot;, at 45.50 a ticket")]:::setup
T_7["And I buy a ticket on the #quot;Workshop tickets {n}#quot; form as {cancels}, for #quot;45.50#quot;"]:::clicks
T_8["And I buy a ticket on the #quot;Workshop tickets {n}#quot; form as {comes}, for #quot;45.50#quot;"]:::clicks
T_9{{"And I log in as the front desk"}}:::login
T_10>"And I open the payment from {cancels} on the #quot;Workshop tickets {n}#quot; form"]:::go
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
T_11(["Then the payment of #quot;45.50 USD#quot; is #quot;Paid#quot;"]):::chk
T_12(["And there is no #quot;Refund#quot; button"]):::chk
T_13{{"When I log in as the admin"}}:::login
T_14["And I edit the profile #quot;Front Desk#quot; to allow #quot;Refund payments#quot;"]:::clicks
T_15{{"And I log in as the front desk"}}:::login
T_16>"And I open the payment from {cancels} on the #quot;Workshop tickets {n}#quot; form"]:::go
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17["And I click #quot;Refund#quot; and think better of it"]:::clicks
T_18(["Then the payment of #quot;45.50 USD#quot; is #quot;Paid#quot;"]):::chk
T_19(["And Square has been asked for no refunds"]):::chk
T_20["When I click #quot;Refund#quot; and confirm #quot;Refund 45.50 USD in full? The payment service gives it back to the payer.#quot;"]:::clicks
T_21(["Then the payment of #quot;45.50 USD#quot; is #quot;Refunded#quot;"]):::chk
T_22(["And there is no #quot;Refund#quot; button"]):::chk
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["And Square has been asked for one refund of 45.50 USD"]):::chk
T_24>"When I open the payment from {cancels} on the #quot;Workshop tickets {n}#quot; form"]:::go
T_25(["Then the payment of #quot;45.50 USD#quot; is #quot;Refunded#quot;"]):::chk
T_26>"When I open the payment from {comes} on the #quot;Workshop tickets {n}#quot; form"]:::go
T_27(["Then the payment of #quot;45.50 USD#quot; is #quot;Paid#quot;"]):::chk
T_e((Pass)):::ends
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## The education director reworks a view and a dashboard

### A tile follows its view when the view is filtered

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the education director"}}:::login
T_1[("When I create a new view #quot;Courses by size {n}#quot; of Courses, with the columns #quot;Course title, Capacity, Room#quot;")]:::setup
T_2[("And I create a new dashboard #quot;Class sizes {n}#quot; with the big number #quot;Courses#quot; from the view #quot;Courses by size {n}#quot;")]:::setup
T_3(["Then the #quot;Courses#quot; tile on the #quot;Class sizes {n}#quot; dashboard counts what the #quot;Courses by size {n}#quot; view does"]):::chk
T_4["When I edit the view #quot;Courses by size {n}#quot; to keep records whose #quot;Capacity#quot; is at least 12"]:::clicks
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
T_5(["Then the view kept only the records with a #quot;Capacity#quot; of at least 12"]):::chk
T_6(["And the view shows for #quot;Hip-hop dance#quot;:<br>Capacity: 15"]):::chk
subgraph T_7["↻ for every one of these"]
direction LR
T_7_0(["And the view lists every one of these:<br>Comics and zines<br>Watercolor landscapes<br>Painting for families"]):::chk
T_7_0 -->|"next"| T_7_0
end
T_8(["And the view lists none of these:<br>Wheel throwing basics<br>Wheel throwing for teens<br>Screen printing<br>Digital illustration"]):::chk
T_9(["And the #quot;Courses#quot; tile on the #quot;Class sizes {n}#quot; dashboard counts what the #quot;Courses by size {n}#quot; view does"]):::chk
T_10["When I edit the dashboard #quot;Class sizes {n}#quot;:<br>Rename the first tile to: Large classes<br>Add a table tile called: Which ones<br>From the view: Courses by size {n}"]:::clicks
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7_0
T_7_0 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11>"And I open the #quot;Class sizes {n}#quot; dashboard"]:::go
T_12(["Then its tiles are #quot;Large classes, Which ones#quot;"]):::chk
subgraph T_13["↻ for every one of these"]
direction LR
T_13_0(["And the #quot;Which ones#quot; tile lists every one of these:<br>Hip-hop dance<br>Comics and zines<br>Watercolor landscapes<br>Painting for families"]):::chk
T_13_0 -->|"next"| T_13_0
end
T_14(["And the #quot;Large classes#quot; tile on the #quot;Class sizes {n}#quot; dashboard counts what the #quot;Courses by size {n}#quot; view does"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13_0
T_13_0 --> T_14
T_14 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_13 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## The exhibition team reads the season records

### A rule shares the big exhibition, and a second one shares the rest

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the education director"}}:::login
T_1[("When I create a new Exhibition:<br>Title: Kiln-fired vessels {n}<br>Opens: in 10 days<br>Attendance: 180")]:::setup
T_2[("And I create a new Exhibition:<br>Title: Steel and driftwood {n}<br>Opens: in 10 days<br>Attendance: 60")]:::setup
T_3{{"And I log in as the development director"}}:::login
T_4(["Then I can't find or open the Exhibition #quot;Steel and driftwood {n}#quot;"]):::chk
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
T_5(["And the Exhibition #quot;Kiln-fired vessels {n}#quot; shows:<br>Title: Kiln-fired vessels {n}<br>Attendance: 180"]):::chk
T_6{{"When I log in as the front desk"}}:::login
T_7(["Then I can't find or open the Exhibition #quot;Kiln-fired vessels {n}#quot;"]):::chk
T_8(["And I can't find or open the Exhibition #quot;Steel and driftwood {n}#quot;"]):::chk
T_9{{"When I log in as the admin"}}:::login
T_10>"And I open the access rules of the Exhibition object"]:::go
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
T_11(["Then the access rule #quot;Leadership reads the season#quot; is listed"]):::chk
T_12["When I add the access rule #quot;The team reads all season records {n}#quot;, which lets the group #quot;Exhibition team#quot; read"]:::clicks
T_13{{"And I log in as the development director"}}:::login
T_14(["Then the Exhibition #quot;Steel and driftwood {n}#quot; shows:<br>Title: Steel and driftwood {n}<br>Attendance: 60"]):::chk
T_15(["And the Exhibition #quot;Kiln-fired vessels {n}#quot; shows:<br>Attendance: 180"]):::chk
T_16{{"When I log in as the front desk"}}:::login
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then I can't find or open the Exhibition #quot;Steel and driftwood {n}#quot;"]):::chk
T_18(["And I can't find or open the Exhibition #quot;Kiln-fired vessels {n}#quot;"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Setup's front page, and the details to send when asking for help

### The front page counts what the arts center holds, and says why password reset is off

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1[("And a new person, {member}")]:::setup
T_2{{"And I am logged in as the admin"}}:::login
T_3["When I note how many records Setup's front page counts"]:::clicks
T_4[("And I create a new Supporter, {member}")]:::setup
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
T_5(["Then Setup's front page counts 1 more record"]):::chk
subgraph T_6["↻ for every user"]
direction LR
T_6_0(["And Setup's front page counts every user, and its tiles lead to their pages"]):::chk
T_6_0 -->|"next"| T_6_0
end
T_7(["And Setup's front page says forgotten passwords can't be reset by email, because #quot;Email is only written to the log on this server#quot;"]):::chk
T_e((Pass)):::ends
T_5 --> T_6_0
T_6_0 --> T_7
T_7 --> T_e
end
T_r0 ~~~ T_r1
end
style T_6 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### The support details name nobody

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {member}")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2[("When I create a new Supporter, {member}")]:::setup
T_3(["Then Setup › Support's details give the version and counts, and no one's name or address"]):::chk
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

## Setting up the arts center

### An administrator builds the arts center, and staff enter its first day

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
subgraph T_1["↻ for every object in the model"]
direction LR
T_1_0[("When I create a new object for every object in the model")]:::setup
T_1_0 -->|"next"| T_1_0
end
subgraph T_2["↻ for every profile in the model"]
direction LR
T_2_0[("And I create a new profile for every profile in the model")]:::setup
T_2_0 -->|"next"| T_2_0
end
subgraph T_3["↻ for every person on staff"]
direction LR
T_3_0[("And I create a new user for every person on staff")]:::setup
T_3_0 -->|"next"| T_3_0
end
subgraph T_4["↻ for every group in the model"]
direction LR
T_4_0[("And I create a new user group for every group in the model")]:::setup
T_4_0 -->|"next"| T_4_0
end
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1_0
T_1_0 --> T_2_0
T_2_0 --> T_3_0
T_3_0 --> T_4_0
T_4_0 --> T_turn0
end
subgraph T_r1[" "]
direction LR
subgraph T_5["↻ for every rule in the model"]
direction LR
T_5_0["And I add an access rule for every rule in the model"]:::clicks
T_5_0 -->|"next"| T_5_0
end
subgraph T_6["↻ for every account in the model"]
direction LR
T_6_0[("And I create a new email account for every account in the model")]:::setup
T_6_0 -->|"next"| T_6_0
end
subgraph T_7["↻ for every view in the model"]
direction LR
T_7_0[("And I create a new view for every view in the model")]:::setup
T_7_0 -->|"next"| T_7_0
end
subgraph T_8["↻ for every dashboard in the model"]
direction LR
T_8_0[("And I create a new dashboard for every dashboard in the model")]:::setup
T_8_0 -->|"next"| T_8_0
end
subgraph T_9["↻ for every public form in the model"]
direction LR
T_9_0[("And I create a new form for every public form in the model")]:::setup
T_9_0 -->|"next"| T_9_0
end
subgraph T_10["↻ for every home page in the model"]
direction LR
T_10_0[("And I create a new home page for every home page in the model")]:::setup
T_10_0 -->|"next"| T_10_0
end
T_turn1(("↴")):::turn
T_5_0 --> T_6_0
T_6_0 --> T_7_0
T_7_0 --> T_8_0
T_8_0 --> T_9_0
T_9_0 --> T_10_0
T_10_0 --> T_turn1
end
subgraph T_r2[" "]
direction LR
subgraph T_11["↻ for every sidebar in the model"]
direction LR
T_11_0[("And I create a new sidebar for every sidebar in the model")]:::setup
T_11_0 -->|"next"| T_11_0
end
T_12[/"And I enter the membership plans"/]:::form
T_13{{"When I log in as the education director"}}:::login
T_14[/"And I enter the spring term, its teaching artists…"/]:::form
subgraph T_15["↻ for every person on staff signs in to their own home page and sidebar"]
direction LR
T_15_0(["Then every person on staff signs in to their own home page and sidebar"]):::chk
T_15_0 -->|"next"| T_15_0
end
T_16[["When I save this as the starting point for the other tests"]]:::save
T_turn2(("↴")):::turn
T_11_0 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15_0
T_15_0 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_1 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_4 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_5 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_6 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_9 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_10 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_11 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_15 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## The admin shares out Setup, one part at a time

### Each admin permission opens its own pages and no others

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2[("When I create a new profile #quot;Setup helper#quot; that opens nothing")]:::setup
T_3[("And I create a new user, #quot;Noor Haddad#quot;, with the profile #quot;Setup helper#quot;")]:::setup
subgraph T_4["↻ for every admin permission type"]
direction LR
T_4_0(["Then every admin permission type opens only its own pages for the helper:<br>Type: Pages<br>Look and navigation: /admin/home-pages, /admin/sidebars, /admin/branding, /admin/languages, /admin/translations<br>Profiles: /admin/users, /admin/profiles<br>Plugins and payments: /admin/plugins<br>Operations: /admin, /admin/jobs, /admin/support<br>Data model: /admin/objects, /admin/import, /admin/recycle-bin<br>Email: /admin/email<br>Forms: /admin/forms<br>Users and access: /admin/users, /admin/groups, /admin/tokens<br>Oversight: /admin/email, /admin/plugins, /admin/audit"]):::chk
T_4_0 -->|"next"| T_4_0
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
T_5[/"When I choose only the #quot;Users and access#quot; type for…"/]:::form
T_6(["Then the helper can't change an administrator, or give out a profile that opens Setup"]):::chk
T_7[/"When I choose only the #quot;Oversight#quot; type for the he…"/]:::form
T_8(["Then the helper can read a plugin's log, but not turn it on or add one"]):::chk
T_9(["And the helper sees no records"]):::chk
T_10[/"When I clear the #quot;Oversight#quot; type for the helper"/]:::form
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
T_11(["Then the helper's Setup is gone"]):::chk
T_e((Pass)):::ends
T_11 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_4 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A profile says what it is for, in the list of profiles

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2[("When I create a new profile #quot;Setup helper#quot; that opens nothing")]:::setup
T_3["And I describe the profile #quot;Setup helper#quot; as #quot;Volunteers who help with Setup {n}#quot;"]:::clicks
T_4(["Then the list of profiles says #quot;Setup helper#quot; is for #quot;Volunteers who help with Setup {n}#quot;"]):::chk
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

## Records that update each other can't go round for ever

### Crews and stages that keep the one changed last from each other settle, and saving goes on

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2[("When I create a new object, #quot;Crew#quot;, with a name and nothing else")]:::setup
T_3[("And I create a new object, #quot;Stage#quot;, with a name and nothing else")]:::setup
T_4["And I add these lookups to the object #quot;Crew#quot;:<br>Lookup: Looks up<br>Main stage: Stage<br>Second stage: Stage"]:::clicks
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
T_5["And I add these lookups to the object #quot;Stage#quot;:<br>Lookup: Looks up<br>Main crew: Crew<br>Second crew: Crew"]:::clicks
T_6["When I add these roll-ups to the object #quot;Crew#quot;:<br>Roll-up: Of: Through: Takes: Field: Latest by<br>Latest main stage: Stages: Main crew: Last: Name: Last changed<br>Latest second stage: Stages: Second crew: Last: Name: Last changed"]:::clicks
T_7["And I add these roll-ups to the object #quot;Stage#quot;:<br>Roll-up: Of: Through: Takes: Field: Latest by<br>Latest main crew: Crews: Main stage: Last: Name: Last changed<br>Latest second crew: Crews: Second stage: Last: Name: Last changed"]:::clicks
subgraph T_8["↻ for every one of these"]
direction LR
T_8_0[("And I create a new Crew for every one of these:<br>Name<br>Light crew<br>Sound crew")]:::setup
T_8_0 -->|"next"| T_8_0
end
subgraph T_9["↻ for every one of these"]
direction LR
T_9_0[("And I create a new Stage for every one of these:<br>Name: Main crew: Second crew<br>Garden stage: Light crew: Sound crew<br>Theater stage: Light crew: Sound crew")]:::setup
T_9_0 -->|"next"| T_9_0
end
subgraph T_10["↻ for every one of these"]
direction LR
T_10_0["And I edit the Crew for every one of these:<br>Crew: Main stage: Second stage<br>Light crew: Garden stage: Theater stage<br>Sound crew: Garden stage: Theater stage"]:::clicks
T_10_0 -->|"next"| T_10_0
end
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8_0
T_8_0 --> T_9_0
T_9_0 --> T_10_0
T_10_0 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11(["Then the Crew #quot;Light crew#quot; shows:<br>Latest main stage: Theater stage"]):::chk
T_12(["And the Crew #quot;Sound crew#quot; shows:<br>Latest second stage: Theater stage"]):::chk
T_13(["And the Stage #quot;Garden stage#quot; shows:<br>Latest main crew: Sound crew"]):::chk
T_14(["And the Stage #quot;Theater stage#quot; shows:<br>Latest second crew: Sound crew"]):::chk
T_15["When I edit the Stage #quot;Garden stage#quot;:<br>Name: Meadow stage"]:::clicks
T_16[("And I create a new Crew:<br>Name: Rigging crew")]:::setup
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the record shows:<br>Name: Rigging crew"]):::chk
T_e((Pass)):::ends
T_17 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_9 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_10 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### Totals that add each other up are refused in Setup

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2[("When I create a new object, #quot;Crew#quot;, with a name and nothing else")]:::setup
T_3[("And I create a new object, #quot;Stage#quot;, with a name and nothing else")]:::setup
T_4["And I add these lookups to the object #quot;Crew#quot;:<br>Lookup: Looks up<br>Main stage: Stage<br>Second stage: Stage"]:::clicks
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
T_5["And I add these lookups to the object #quot;Stage#quot;:<br>Lookup: Looks up<br>Main crew: Crew<br>Second crew: Crew"]:::clicks
T_6["When I add these roll-ups to the object #quot;Stage#quot;:<br>Roll-up: Of: Through: Takes: Field: Latest by<br>Crew points: Crews: Main stage: Count: : "]:::clicks
T_7["And I add these roll-ups to the object #quot;Crew#quot;:<br>Roll-up: Of: Through: Takes: Field: Latest by<br>Stage points: Stages: Main crew: Sum: Crew points: "]:::clicks
T_8(["Then MissionFlow refuses to change a roll-up on the object #quot;Stage#quot;, saying #quot;Roll-ups can't work on themselves#quot;:<br>Roll-up: Of: Through: Takes: Field: Latest by<br>Crew points: Crews: Main stage: Sum: Stage points: "]):::chk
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

# tests/food-bank

## Today follows the organization's time zone

### A view of today's loads changes with the time zone, and changes back

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1["And today has at least 5 minutes left in UTC"]:::clicks
T_2[("And a new time zone, {place}, where today is {dateThere}")]:::setup
T_3{{"And I am logged in as the admin"}}:::login
T_4(["Then the organization's time zone is #quot;UTC#quot;"]):::chk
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
subgraph T_5["↻ for every one of these"]
direction LR
T_5_0[("When I create a new Food Donation for every one of these:<br>Load: Received: Category: Weight (lb): Source<br>Bread run {n}: today: Bakery: 40: Grocery rescue<br>Milk run {n}: {dateThere}: Bakery: 25: Grocery rescue")]:::setup
T_5_0 -->|"next"| T_5_0
end
T_6[("And I create a new view #quot;Loads today {n}#quot; of the Food Donations received today with #quot;{n}#quot; in their name")]:::setup
T_7>"And I open the #quot;Loads today {n}#quot; view"]:::go
T_8(["Then the view lists only #quot;Bread run {n}#quot;"]):::chk
T_9[/"When I choose the time zone #quot;{place}#quot;"/]:::form
T_10>"And I open the #quot;Loads today {n}#quot; view"]:::go
T_turn1(("↴")):::turn
T_5_0 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11(["Then the view lists only #quot;Milk run {n}#quot;"]):::chk
T_12(["And the organization's time zone is #quot;{place}#quot;"]):::chk
T_13[/"When I choose the time zone #quot;UTC#quot;"/]:::form
T_14>"And I open the #quot;Loads today {n}#quot; view"]:::go
T_15(["Then the view lists only #quot;Bread run {n}#quot;"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_5 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A pickup time reads the same on a computer anywhere in the world

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2[/"When I choose the time zone #quot;America/Chicago#quot;"/]:::form
T_3["And I add these fields to the object #quot;Food Donation#quot;:<br>Label: Type<br>Pickup: datetime"]:::clicks
T_4["And I use a computer set to the time zone #quot;Asia/Tokyo#quot;"]:::clicks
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
T_5[("And I create a new Food Donation:<br>Load: Bread run {n}<br>Received: today<br>Category: Bakery<br>Weight (lb): 40<br>Source: Grocery rescue<br>Pickup: 2027-05-01T18:00")]:::setup
T_6(["Then the record shows:<br>Pickup: 5/1/2027, 6:00:00 PM"]):::chk
T_7>"When I open the Food Donation #quot;Bread run {n}#quot; to edit"]:::go
T_8(["Then the #quot;Pickup#quot; box holds #quot;2027-05-01T18:00#quot;, in the time zone #quot;America/Chicago#quot;"]):::chk
T_9["When I edit the Food Donation #quot;Bread run {n}#quot;:<br>Weight (lb): 55"]:::clicks
T_10["And I use a computer set to the time zone #quot;America/Los_Angeles#quot;"]:::clicks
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
T_11(["Then the Food Donation #quot;Bread run {n}#quot; shows:<br>Pickup: 5/1/2027, 6:00:00 PM<br>Weight (lb): 55"]):::chk
T_e((Pass)):::ends
T_11 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A new household gets food on their first visit

### A family registers before they come

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {contact}")]:::setup
T_1[/"When I fill in the #quot;Household pre-registration#quot; fo…"/]:::form
T_2{{"And I log in as the intake coordinator"}}:::login
T_3>"And I open the #quot;Household pre-registration#quot; entry from {contact}"]:::go
T_4(["Then the entry says #quot;60623#quot;"]):::chk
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
T_5(["And search finds 0 Person called #quot;{contact}#quot;"]):::chk
T_6[("When I create a new Program Participant, {contact}")]:::setup
T_7[("And I create a new Household:<br>Household name: {contact} household<br>Primary contact: {contact}<br>Adults: 1<br>Children: 2<br>Seniors: 1<br>Members: Ana (9), Ben (12), Rosa (71)<br>Zip code: 60623<br>Income band: Low<br>Eligibility date: today<br>Dietary needs: Halal, Diabetic")]:::setup
T_8[/"And I choose the status #quot;Registered#quot; for the #quot;Hous…"/]:::form
T_9(["Then search finds 1 Person called #quot;{contact}#quot;"]):::chk
T_10{{"When I log in as the pantry volunteer"}}:::login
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
subgraph T_11["↻ for every one of these visits"]
direction LR
T_11_0["And I give the #quot;{contact} household#quot; food on every one of these visits:<br>Visit: Date: Site: Pounds: Items<br>first visit: today: Main pantry: 46: 14"]:::clicks
T_11_0 -->|"next"| T_11_0
end
T_12{{"And I log in as the intake coordinator"}}:::login
T_13>"And I open the #quot;New households this month#quot; view"]:::go
T_14(["Then the view lists #quot;{contact} household#quot;"]):::chk
T_e((Pass)):::ends
T_11_0 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_11 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### Someone already in MissionFlow walks in, and isn't added again

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {contact}")]:::setup
T_1{{"And I am logged in as the intake coordinator"}}:::login
T_2[("When I create a new Supporter, {contact}")]:::setup
T_3(["Then search finds 1 Person called #quot;{contact}#quot;"]):::chk
T_4[("When I create a new Household:<br>Household name: {contact} household<br>Primary contact: {contact}<br>Adults: 1<br>Children: 0<br>Seniors: 0<br>Zip code: 60651<br>Income band: Very low<br>Eligibility date: today")]:::setup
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
T_5(["Then search finds 1 Person called #quot;{contact}#quot;"]):::chk
T_6{{"When I log in as the pantry volunteer"}}:::login
subgraph T_7["↻ for every one of these visits"]
direction LR
T_7_0["And I give the #quot;{contact} household#quot; food on every one of these visits:<br>Visit: Date: Site: Pounds: Items<br>first visit: today: Main pantry: 30: 8"]:::clicks
T_7_0 -->|"next"| T_7_0
end
T_8{{"And I log in as the intake coordinator"}}:::login
T_9>"And I open the #quot;New households this month#quot; view"]:::go
T_10(["Then the view lists #quot;{contact} household#quot;"]):::chk
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7_0
T_7_0 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A couple with no phone or email walks in

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person with no email or phone, {contact}")]:::setup
T_1{{"And I am logged in as the intake coordinator"}}:::login
T_2(["Then search finds 0 Person called #quot;{contact}#quot;"]):::chk
T_3[("When I create a new Program Participant, {contact}")]:::setup
T_4[("And I create a new Household:<br>Household name: {contact} household<br>Primary contact: {contact}<br>Adults: 0<br>Children: 0<br>Seniors: 2<br>Members: Ruth (78)<br>Zip code: 60612<br>Income band: Moderate<br>Eligibility date: today")]:::setup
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
T_5(["Then search finds 1 Person called #quot;{contact}#quot;"]):::chk
T_6{{"When I log in as the pantry volunteer"}}:::login
subgraph T_7["↻ for every one of these visits"]
direction LR
T_7_0["And I give the #quot;{contact} household#quot; food on every one of these visits:<br>Visit: Date: Site: Pounds: Items<br>first visit: today: Main pantry: 38: 11"]:::clicks
T_7_0 -->|"next"| T_7_0
end
T_8{{"And I log in as the intake coordinator"}}:::login
T_9>"And I open the #quot;New households this month#quot; view"]:::go
T_10(["Then the view lists #quot;{contact} household#quot;"]):::chk
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7_0
T_7_0 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Formatting an email with the editor's buttons

### A thank-you note with bold, italic, a link and a list, sent as it looks

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {giver}")]:::setup
T_1{{"And I am logged in as the development staff"}}:::login
T_2[("And I create a new Supporter, {giver}")]:::setup
T_3>"And I open the Person #quot;{giver}#quot;"]:::go
T_4["When I start an email from the open record"]:::clicks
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
T_5["And I type #quot;Thank you for your gift#quot; in the message"]:::clicks
T_6["And I select #quot;your gift#quot; in the message and click #quot;Bold#quot;"]:::clicks
T_7(["Then the message reads #quot;Thank you for **your gift**#quot;, with #quot;your gift#quot; selected"]):::chk
T_8["When I click #quot;Italic#quot; above the message"]:::clicks
T_9(["Then the message reads #quot;Thank you for ***your gift***#quot;, with #quot;your gift#quot; selected"]):::chk
T_10["When I click #quot;Italic#quot; above the message"]:::clicks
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
T_11(["Then the message reads #quot;Thank you for **your gift**#quot;, with #quot;your gift#quot; selected"]):::chk
T_12["When I type #quot; Read our news#quot; at the end of the message"]:::clicks
T_13["And I select #quot;our news#quot; in the message and click #quot;Link#quot;"]:::clicks
T_14(["Then the message reads #quot;Thank you for **your gift** Read [our news]()#quot;, with the cursor where the address goes"]):::chk
T_15["When I type #quot;https://example.org/news#quot; where the cursor is"]:::clicks
T_16["And I type #quot;\nCans\nRice#quot; at the end of the message"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17["And I select #quot;Cans\nRice#quot; in the message and click #quot;Bulleted list#quot;"]:::clicks
T_18(["Then the message reads #quot;Thank you for **your gift** Read [our news](https://example.org/news)\n- Cans\n- Rice#quot;, with #quot;- Cans\n- Rice#quot; selected"]):::chk
T_19(["And the preview shows #quot;your gift#quot; in bold, #quot;our news#quot; linking to #quot;https://example.org/news#quot;, and a list of #quot;Cans#quot; and #quot;Rice#quot;"]):::chk
T_20["When I send the email with the subject #quot;Thank you {n}#quot;"]:::clicks
T_21(["Then the email #quot;Thank you {n}#quot; is listed on the open record"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A month at the food bank

### The reports add up to everything people entered

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
subgraph T_0["↻ for every week at the food bank"]
direction LR
T_0_0["When I play out every week at the food bank"]:::clicks
T_0_0 -->|"next"| T_0_0
end
T_1{{"And I log in as the admin"}}:::login
subgraph T_2["↻ for every view in the model has records"]
direction LR
T_2_0(["Then every view in the model has records"]):::chk
T_2_0 -->|"next"| T_2_0
end
subgraph T_3["↻ for every total matches what was entered"]
direction LR
T_3_0(["And every total matches what was entered"]):::chk
T_3_0 -->|"next"| T_3_0
end
T_4[["When I save this as a demo"]]:::save
T_turn0(("↴")):::turn
T_s --> T_0_0
T_0_0 --> T_1
T_1 --> T_2_0
T_2_0 --> T_3_0
T_3_0 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_0 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A partner's address is entered with its country's own regions

### The warehouse lead enters a donor company in Illinois, then a supplier in Ontario

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the warehouse lead"}}:::login
T_1["When I start a new Group #quot;Prairie Foods {n}#quot;, a #quot;Company#quot;, in the country #quot;US#quot;"]:::clicks
T_2(["Then the countries are listed in the order of their names"]):::chk
T_3(["And State / Region is a list that offers #quot;Illinois#quot; and not #quot;Ontario#quot;"]):::chk
T_4[/"When I fill in the address:<br>Street: 400 W Lake St<br>Ci…"/]:::form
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
T_5[["And I save the group"]]:::save
T_6(["Then the group shows the country #quot;US#quot;, and:<br>State / Region: Illinois<br>City: Chicago"]):::chk
T_7["When I start a new Group #quot;Maple Grains {n}#quot;, a #quot;Company#quot;, in the country #quot;US#quot;"]:::clicks
T_8["And I change the country to #quot;CA#quot;"]:::clicks
T_9(["Then State / Region is a list that offers #quot;Ontario#quot; and not #quot;Illinois#quot;"]):::chk
T_10[/"When I fill in the address:<br>City: Toronto<br>State / Re…"/]:::form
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
T_11[["And I save the group"]]:::save
T_12(["Then the group shows the country #quot;CA#quot;, and:<br>State / Region: Ontario"]):::chk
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

### A country with no list of regions keeps a box to type in

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the warehouse lead"}}:::login
T_1["When I start a new Group #quot;Les Halles {n}#quot;, a #quot;Company#quot;, in the country #quot;FR#quot;"]:::clicks
T_2(["Then State / Region is a box to type in"]):::chk
T_3[/"When I fill in the address:<br>City: Paris<br>State / Regi…"/]:::form
T_4[["And I save the group"]]:::save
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
T_5(["Then the group shows the country #quot;FR#quot;, and:<br>State / Region: Île-de-France"]):::chk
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

## User groups share the heavy loads

### The helpers read heavy loads only while the rule is on

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {donor}")]:::setup
T_1{{"And I am logged in as the warehouse lead"}}:::login
T_2[("When I create a new Supporter, {donor}")]:::setup
subgraph T_3["↻ for every one of these"]
direction LR
T_3_0[("And I create a new Food Donation for every one of these:<br>Load: Received: Donor: Category: Weight (lb): Estimated value: Source: Drive<br>Heavy load {n}: 4 days ago: {donor}: Meat: 260: 494: Individual: Grocery rescue<br>Light load {n}: 2 days ago: {donor}: Bakery: 90: 171: Individual: Grocery rescue")]:::setup
T_3_0 -->|"next"| T_3_0
end
T_4{{"And I log in as the volunteer coordinator"}}:::login
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3_0
T_3_0 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5(["Then the Food Donation #quot;Heavy load {n}#quot; shows:<br>Load: Heavy load {n}<br>Weight (lb): 260"]):::chk
T_6(["And I can't find or open the Food Donation #quot;Light load {n}#quot;"]):::chk
T_7{{"When I log in as the pantry volunteer"}}:::login
T_8(["Then I can't find or open the Food Donation #quot;Light load {n}#quot;"]):::chk
T_9(["And the Food Donation #quot;Heavy load {n}#quot; shows:<br>Load: Heavy load {n}<br>Weight (lb): 260"]):::chk
T_10{{"When I log in as the intake coordinator"}}:::login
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
T_11(["Then I can't find or open the Food Donation #quot;Heavy load {n}#quot;"]):::chk
T_12(["And I can't find or open the Food Donation #quot;Light load {n}#quot;"]):::chk
T_13{{"When I log in as the admin"}}:::login
T_14>"And I open the access rules of the Food Donation object"]:::go
T_15(["Then the access rule #quot;Heavy loads go to the drive helpers#quot; shares records #quot;at least 200#quot; with #quot;Food drive helpers#quot;"]):::chk
T_16["When I edit the access rule #quot;Heavy loads go to the drive helpers#quot; to turn it off"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17{{"And I log in as the volunteer coordinator"}}:::login
T_18(["Then I can't find or open the Food Donation #quot;Heavy load {n}#quot;"]):::chk
T_19{{"When I log in as the pantry volunteer"}}:::login
T_20(["Then I can't find or open the Food Donation #quot;Heavy load {n}#quot;"]):::chk
T_21{{"When I log in as the warehouse lead"}}:::login
T_22(["Then the Food Donation #quot;Heavy load {n}#quot; shows:<br>Weight (lb): 260"]):::chk
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23{{"When I log in as the admin"}}:::login
T_24>"And I open the access rules of the Food Donation object"]:::go
T_25["And I edit the access rule #quot;Heavy loads go to the drive helpers#quot; to turn it on"]:::clicks
T_26{{"And I log in as the volunteer coordinator"}}:::login
T_27(["Then the Food Donation #quot;Heavy load {n}#quot; shows:<br>Weight (lb): 260"]):::chk
T_e((Pass)):::ends
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A holiday food drive

### A load logged under the wrong program is moved, and the drive adds up

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {giver}")]:::setup
T_1[("And a new person, {neighbor}")]:::setup
T_2{{"And I am logged in as the executive director"}}:::login
T_3>"When I open the #quot;Food in by drive#quot; view"]:::go
T_4[("And I create a new Initiative:<br>Name: Holiday food drive {n}<br>Type: Event<br>Status: Active<br>Start Date: 21 days ago<br>Goal (lb): 2000")]:::setup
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
T_5{{"And I log in as the warehouse lead"}}:::login
T_6[("And I create a new Supporter, {giver}")]:::setup
T_7[("And I create a new Supporter, {neighbor}")]:::setup
subgraph T_8["↻ for every one of these"]
direction LR
T_8_0[("And I create a new Group for every one of these:<br>Name: Type<br>Harbor Market {n}: Company<br>Mill Street High {n}: School")]:::setup
T_8_0 -->|"next"| T_8_0
end
subgraph T_9["↻ for every one of these"]
direction LR
T_9_0[("And I create a new Food Donation for every one of these:<br>Load: Received: Donor: Donor organization: Category: Weight (lb): Estimated value: Source: Drive<br>{giver} pickup: 12 days ago: {giver}: : Canned goods: 240: 456: Individual: Holiday food drive {n}<br>{neighbor} bag: 9 days ago: {neighbor}: : Dry goods: 35: 67: Individual: Holiday food drive {n}<br>Harbor Market {n} pallet: 5 days ago: : Harbor Market {n}: Produce: 410: 779: Food drive: Grocery rescue<br>Mill Street High {n} boxes: today: : Mill Street High {n}: Mixed: 180: 342: Food drive: Holiday food drive {n}")]:::setup
T_9_0 -->|"next"| T_9_0
end
T_10(["Then the Initiative #quot;Holiday food drive {n}#quot; shows:<br>Pounds collected: 455"]):::chk
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8_0
T_8_0 --> T_9_0
T_9_0 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11["When I edit the Food Donation #quot;Harbor Market {n} pallet#quot;:<br>Drive: Holiday food drive {n}"]:::clicks
T_12(["Then the record shows:<br>Drive: Holiday food drive {n}"]):::chk
T_13(["And the Initiative #quot;Holiday food drive {n}#quot; shows:<br>Pounds collected: 865"]):::chk
T_14{{"When I log in as the development staff"}}:::login
T_15>"And I open the Person #quot;{giver}#quot;"]:::go
T_16["And I email {giver} from the open record, with the subject #quot;Thank you for giving to the Holiday food drive {n}#quot;, copying {neighbor}"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the email #quot;Thank you for giving to the Holiday food drive {n}#quot; on the open record was copied to {neighbor}"]):::chk
T_18(["Then search finds 1 Interaction called #quot;Thank you for giving to the Holiday food drive {n}#quot;"]):::chk
T_19{{"When I log in as the executive director"}}:::login
T_20(["Then the Initiative #quot;Holiday food drive {n}#quot; shows:<br>Goal (lb): 2000<br>Pounds collected: 865"]):::chk
T_21(["And the #quot;Food in by drive#quot; view has changed since I first opened it:<br>Group: Records: Total<br>Holiday food drive {n}: 4: 865"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_9 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A household keeps its first site and last pounds

### Visits arrive out of order, and one comes from an old paper log

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {contact}")]:::setup
T_1[("And a new person, {waiting}")]:::setup
T_2{{"And I am logged in as the intake coordinator"}}:::login
T_3[("When I create a new Program Participant, {contact}")]:::setup
T_4[("And I create a new Program Participant, {waiting}")]:::setup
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
subgraph T_5["↻ for every one of these"]
direction LR
T_5_0[("And I create a new Household for every one of these:<br>Household name: Primary contact: Adults: Children: Seniors: Zip code: Income band: Eligibility date<br>{contact} household: {contact}: 2: 1: 0: 60644: Low: 13 months ago<br>{waiting} household: {waiting}: 1: 0: 0: 60612: Low: 20 days ago")]:::setup
T_5_0 -->|"next"| T_5_0
end
T_6(["Then the Household #quot;{waiting} household#quot; shows:<br>First site: —<br>Last pounds: —<br>Visits this year: 0<br>Pounds this year: 0"]):::chk
T_7{{"When I log in as the pantry volunteer"}}:::login
subgraph T_8["↻ for every one of these visits"]
direction LR
T_8_0["And I give the #quot;{contact} household#quot; food on every one of these visits:<br>Visit: Date: Site: Pounds: Items<br>second visit: 30 days ago: Mobile pantry: 41: 12<br>first visit: 60 days ago: Main pantry: 52: 16"]:::clicks
T_8_0 -->|"next"| T_8_0
end
T_9{{"And I log in as the intake coordinator"}}:::login
T_10(["Then the Household #quot;{contact} household#quot; shows:<br>First site: Main pantry<br>Last pounds: 41"]):::chk
T_turn1(("↴")):::turn
T_5_0 --> T_6
T_6 --> T_7
T_7 --> T_8_0
T_8_0 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11(["And the household's #quot;Visits this year#quot; counts the visits I recorded for this year"]):::chk
T_12{{"When I log in as the pantry volunteer"}}:::login
subgraph T_13["↻ for every one of these visits"]
direction LR
T_13_0["And I give the #quot;{contact} household#quot; food on every one of these visits:<br>Visit: Date: Site: Pounds: Items<br>today's visit: today: Grace Fellowship pantry: 47: 11"]:::clicks
T_13_0 -->|"next"| T_13_0
end
T_14{{"And I log in as the intake coordinator"}}:::login
T_15(["Then the Household #quot;{contact} household#quot; shows:<br>First site: Main pantry<br>Last pounds: 47"]):::chk
T_16(["And the household's #quot;Visits this year#quot; counts the visits I recorded for this year"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13_0
T_13_0 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17{{"When I log in as the pantry volunteer"}}:::login
subgraph T_18["↻ for every one of these visits"]
direction LR
T_18_0["And I give the #quot;{contact} household#quot; food on every one of these visits:<br>Visit: Date: Site: Pounds: Items<br>paper log visit: 90 days ago: Grace Fellowship pantry: 39: 9"]:::clicks
T_18_0 -->|"next"| T_18_0
end
T_19{{"And I log in as the intake coordinator"}}:::login
T_20(["Then the Household #quot;{contact} household#quot; shows:<br>First site: Grace Fellowship pantry<br>Last pounds: 47"]):::chk
T_21(["And the household's #quot;Visits this year#quot; counts the visits I recorded for this year"]):::chk
T_22{{"When I log in as the development staff"}}:::login
T_turn3(("↴")):::turn
T_17 --> T_18_0
T_18_0 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then the Household #quot;{contact} household#quot; shows:<br>First site: Grace Fellowship pantry<br>Last pounds: 47"]):::chk
T_e((Pass)):::ends
T_23 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_5 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_13 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_18 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A household's year at the pantry

### A visit entered twice is spotted and deleted, and the year adds up

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {contact}")]:::setup
T_1[/"When I fill in the #quot;Household pre-registration#quot; fo…"/]:::form
T_2{{"And I log in as the intake coordinator"}}:::login
T_3[("And I create a new Program Participant, {contact}")]:::setup
T_4[("And I create a new Household:<br>Household name: {contact} household<br>Primary contact: {contact}<br>Adults: 1<br>Children: 1<br>Seniors: 0<br>Members: Ana (9)<br>Zip code: 60624<br>Income band: Very low<br>Eligibility date: 13 months ago")]:::setup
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
T_5[/"And I choose the status #quot;Registered#quot; for the #quot;Hous…"/]:::form
T_6[["And I save the #quot;Household pre-registration#quot; entry from {contact} as a PDF in the files of the Household #quot;{contact} household#quot;"]]:::save
T_7(["Then the PDF is in the files of the Household #quot;{contact} household#quot;"]):::chk
T_8{{"When I log in as the pantry volunteer"}}:::login
subgraph T_9["↻ for every one of these visits"]
direction LR
T_9_0["And I give the #quot;{contact} household#quot; food on every one of these visits:<br>Visit: Date: Site: Pounds: Items<br>December visit: December 12 last year: Main pantry: 40: 12<br>January visit: January 1: Main pantry: 44: 15<br>January visit: January 1: Main pantry: 44: 15<br>latest visit: today: Main pantry: 37: 10"]:::clicks
T_9_0 -->|"next"| T_9_0
end
T_10{{"And I log in as the intake coordinator"}}:::login
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_9_0
T_9_0 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11(["Then the Household #quot;{contact} household#quot; shows:<br>Visits this year: 3<br>Pounds this year: 125<br>Last visit: today"]):::chk
T_12{{"When I log in as the admin"}}:::login
T_13>"And I open the Household #quot;{contact} household#quot;"]:::go
T_14(["Then its #quot;Distributions#quot; list has 2 rows with #quot;{contact} household, January visit#quot;"]):::chk
T_15[["When I remove the first #quot;Distributions#quot; row with #quot;{contact} household, January visit#quot;"]]:::save
T_16{{"And I log in as the intake coordinator"}}:::login
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the Household #quot;{contact} household#quot; shows:<br>Visits this year: 2<br>Pounds this year: 81<br>Last visit: today"]):::chk
T_18>"When I open the #quot;Households served this year#quot; view"]:::go
T_19(["Then the view shows for #quot;{contact} household#quot;:<br>Visits this year: 2<br>Pounds this year: 81"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_19
T_19 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_9 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Last year's households are imported

### A misspelt church stops one household until the file is corrected

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person with a surname no one else has, {ana}")]:::setup
T_1[("And a new person with a surname no one else has, {ben}")]:::setup
T_2[("And a new person with a surname no one else has, {cleo}")]:::setup
T_3{{"And I am logged in as the admin"}}:::login
T_4[("When I create a new Group:<br>Name: St. Brigid {n}<br>Type: Congregation")]:::setup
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
T_5[/"And I choose the file #quot;contacts-{n}.csv#quot; to import…"/]:::form
T_6["And I click #quot;Import#quot;"]:::clicks
T_7(["Then the import says #quot;Imported: 3 created.#quot;"]):::chk
T_8["When I note the ids of {ana}, {ben} and {cleo} from the People list"]:::clicks
T_9[/"And I choose the file #quot;households-{n}.csv#quot; to impo…"/]:::form
T_10["And I click #quot;Check#quot;"]:::clicks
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
T_11(["Then the import says #quot;2 created, 1 failed#quot;"]):::chk
T_12(["And the import stopped only at line 3, on #quot;St. Bridget {n}#quot;"]):::chk
T_13[/"When I choose the file #quot;households-{n}.csv#quot; to imp…"/]:::form
T_14["And I click #quot;Check#quot;"]:::clicks
T_15(["Then the import says #quot;nothing was saved: 3 created.#quot;"]):::chk
T_16["When I click #quot;Import#quot;"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the import says #quot;Imported: 3 created.#quot;"]):::chk
T_18>"When I go to the #quot;Audit Log#quot; page from the menu"]:::go
T_19(["Then the audit log has 1 line with #quot;households-{n}.csv#quot;, by the admin"]):::chk
T_20[/"When I choose to see only sign-ins in the audit lo…"/]:::form
T_21(["Then the audit log has 0 lines with #quot;households-{n}.csv#quot;, by the admin"]):::chk
T_22(["And the view lists #quot;Signed in#quot;"]):::chk
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23{{"When I log in as the intake coordinator"}}:::login
T_24>"And I go to the #quot;Households#quot; page from the menu"]:::go
T_25(["Then I land on #quot;/o/household#quot;"]):::chk
T_26[/"When I search the #quot;Households#quot; list for #quot;-{n}#quot;"/]:::form
T_27(["Then the list has 3 records"]):::chk
subgraph T_28["↻ for every one of these"]
direction LR
T_28_0(["And the view lists every one of these:<br>{ana} household<br>{ben} household<br>{cleo} household"]):::chk
T_28_0 -->|"next"| T_28_0
end
T_turn4(("↴")):::turn
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_28_0
T_28_0 --> T_turn4
end
subgraph T_r5[" "]
direction LR
T_29["When I click #quot;{ben} household#quot; in the list"]:::clicks
T_30(["Then the record shows:<br>Primary contact: {ben}<br>Referred by: St. Brigid {n}<br>Size: 2<br>Eligibility date: 300 days ago"]):::chk
T_e((Pass)):::ends
T_29 --> T_30
T_30 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4 ~~~ T_r5
end
style T_28 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T_r5 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## An administrator checks the nightly jobs

### The clean-up runs now, is paused, and goes again

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1>"When I go to the #quot;Scheduled jobs#quot; page from the menu"]:::go
T_2(["Then the job #quot;Clean up#quot; runs #quot;Every hour#quot;"]):::chk
subgraph T_3["↻ for every one of these"]
direction LR
T_3_0(["Then the jobs include every one of these, and none has failed:<br>Send email<br>Recount roll-ups<br>Nightly roll-up recount<br>Clean up"]):::chk
T_3_0 -->|"next"| T_3_0
end
T_4(["And the jobs follow a time zone"]):::chk
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3_0
T_3_0 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5["When I click #quot;Run now#quot; for the job #quot;Clean up#quot;"]:::clicks
T_6(["Then the jobs page says #quot;Clean up will run in a moment.#quot;"]):::chk
T_7(["And the job #quot;Clean up#quot; finishes, and says how long it took"]):::chk
T_8["When I click #quot;Pause#quot; for the job #quot;Clean up#quot;"]:::clicks
T_9(["Then the jobs page says #quot;Clean up is paused.#quot;"]):::chk
T_10(["And the job #quot;Clean up#quot; is paused"]):::chk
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
T_11["When I click #quot;Resume#quot; for the job #quot;Clean up#quot;"]:::clicks
T_12(["Then the jobs page says #quot;is running on its schedule again#quot;"]):::chk
T_13(["And the job #quot;Clean up#quot; is not paused"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### The clean-up moves to <schedule>, then back to its own schedule (↻ for each how often in '1 days', '7 days', '3 days', '15 minutes'; start in '2026-12-01T04:20', '2026-12-02T02:45', '2026-12-01T02:45', '2026-12-01T09:05'; schedule in 'Daily at 04:20', 'Wednesdays at 02:45', 'Every 3 days at 02:45', 'Every 15 minutes, from 09:05')

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1>"When I go to the #quot;Scheduled jobs#quot; page from the menu"]:::go
T_2(["Then the job #quot;Clean up#quot; runs #quot;Every hour#quot;"]):::chk
subgraph T_3["↻ for every <how often> starting at #quot;#quot; for the job #quot;#quot;"]
direction LR
T_3_0[/"When I choose every <how often> starting at #quot;<star…"/]:::form
T_3_0 -->|"next"| T_3_0
end
T_4(["Then the jobs page says #quot;Clean up's schedule is saved.#quot;"]):::chk
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3_0
T_3_0 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_5(["And the job #quot;Clean up#quot; runs #quot;<schedule>#quot;"]):::chk
T_6(["And the job #quot;Clean up#quot; runs #quot;Changed from every hour#quot;"]):::chk
T_7["When I click #quot;Schedule#quot; for the job #quot;Clean up#quot;"]:::clicks
T_8["And I click #quot;Use its own schedule#quot;"]:::clicks
T_9(["Then the jobs page says #quot;is back on its own schedule#quot;"]):::chk
T_10(["And the job #quot;Clean up#quot; runs only #quot;Every hour#quot;"]):::chk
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
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Setup and data entry take fewer steps

### A new household starts in its first box, with Owner after the fields

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I start a new Household"]:::clicks
T_2(["Then the cursor is in the #quot;Household name#quot; box"]):::chk
subgraph T_3["↻ for every other box on the form"]
direction LR
T_3_0(["And Owner comes after every other box on the form"]):::chk
T_3_0 -->|"next"| T_3_0
end
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_3_0
T_3_0 --> T_e
end
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A link from far down a page opens the next page at its top

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I scroll to the bottom of the Objects list in Setup, on a short window"]:::clicks
T_2["And I follow the last object's link"]:::clicks
T_3(["Then the new page is at its top"]):::chk
T_4["When I go back"]:::clicks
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
T_5(["Then the Objects list is scrolled down where I left it"]):::chk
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

### Income band choices are put in the order the intake desk needs

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I edit the field #quot;Income band#quot; on the #quot;Household#quot; object"]:::clicks
T_2(["Then the field editor sits beside the list of fields on a wide screen, or under it on a narrow one"]):::chk
T_3["When I move the choice #quot;Above limit#quot; to the top, then apply and save the object"]:::clicks
T_4(["Then a new Household offers these #quot;Income band#quot; choices, in order:<br>Above limit<br>Very low<br>Low<br>Moderate"]):::chk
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

### A section moved to the top of the layout opens the form

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I move #quot;Members#quot; into a new section #quot;Visit notes {n}#quot; on the #quot;Household#quot; layout, move the section to the top, and save"]:::clicks
T_2(["Then a new Household's form starts with the section #quot;Visit notes {n}#quot;, holding #quot;Members#quot;"]):::chk
T_3["When I put #quot;Members#quot; back in the first section of the #quot;Household#quot; layout, remove the section #quot;Visit notes {n}#quot;, and save"]:::clicks
T_4(["Then a new Household's form has no section #quot;Visit notes {n}#quot;, and still has #quot;Members#quot;"]):::chk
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

### An exported view is corrected in a spreadsheet and imported back onto the same records

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person with a surname no one else has, {ana}")]:::setup
T_1[("And a new person with a surname no one else has, {ben}")]:::setup
T_2{{"And I am logged in as the admin"}}:::login
T_3[/"When I choose the file #quot;contacts-{n}.csv#quot; to impor…"/]:::form
T_4["And I click #quot;Import#quot;"]:::clicks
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
T_5(["Then the import says #quot;Imported: 2 created.#quot;"]):::chk
T_6["When I note the ids of {ana} and {ben} from the People list"]:::clicks
T_7[/"And I choose the file #quot;households-{n}.csv#quot; to impo…"/]:::form
T_8["And I click #quot;Import#quot;"]:::clicks
T_9(["Then the import says #quot;Imported: 2 created.#quot;"]):::chk
T_10["When I export the #quot;New households this month#quot; view"]:::clicks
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
T_11(["Then the export starts with the column #quot;Record ID#quot;"]):::chk
T_12["When I keep only the exported rows for #quot;{ana} household#quot; and #quot;{ben} household#quot;, with #quot;Zip code#quot; changed to #quot;60699#quot;"]:::clicks
T_13["And I import the changed rows as #quot;Households#quot;, with #quot;Record ID#quot; mapped to the record's ID"]:::clicks
T_14(["Then the import says #quot;Imported: 2 updated.#quot;"]):::chk
T_15>"When I go to the #quot;Households#quot; page from the menu"]:::go
T_16[/"And I search the #quot;Households#quot; list for #quot;-{n}#quot;"/]:::form
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the list has 2 records"]):::chk
T_18["When I click #quot;{ben} household#quot; in the list"]:::clicks
T_19(["Then the record shows:<br>Zip code: 60699"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_19
T_19 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A deleted food load comes back from the recycle bin

### One of two deleted loads is restored, and the other is deleted for good

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {donor}")]:::setup
T_1{{"And I am logged in as the warehouse lead"}}:::login
T_2>"When I open the #quot;Food in by category#quot; view"]:::go
T_3{{"And I log in as the admin"}}:::login
T_4["And I note how many deletes the recycle bin holds"]:::clicks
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
T_5{{"And I log in as the warehouse lead"}}:::login
T_6[("And I create a new Supporter, {donor}")]:::setup
subgraph T_7["↻ for every one of these"]
direction LR
T_7_0[("And I create a new Food Donation for every one of these:<br>Load: Received: Donor: Category: Weight (lb): Estimated value: Source: Drive<br>Apples {n}: today: {donor}: Produce: 120: 228: Individual: Grocery rescue<br>Old yogurt {n}: today: {donor}: Dairy: 80: 152: Individual: Grocery rescue")]:::setup
T_7_0 -->|"next"| T_7_0
end
T_8(["Then the #quot;Food in by category#quot; view has changed since I first opened it:<br>Group: Records: Total<br>Produce: 1: 120<br>Dairy: 1: 80<br>Everything: 2: "]):::chk
T_9>"When I open the Food Donation #quot;Apples {n}#quot;"]:::go
T_10(["Then I can edit the open record but not delete it"]):::chk
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7_0
T_7_0 --> T_8
T_8 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11{{"When I log in as the admin"}}:::login
T_12[["And I remove the Food Donation #quot;Apples {n}#quot;"]]:::save
T_13[["And I remove the Food Donation #quot;Old yogurt {n}#quot;"]]:::save
subgraph T_14["↻ for any more"]
direction LR
T_14_0(["Then the Food Donation #quot;Apples {n}#quot; has no page any more"]):::chk
T_14_0 -->|"next"| T_14_0
end
T_15(["And the recycle bin starts with, newest first:<br>Record: Object: By<br>Old yogurt {n}: Food Donation: Administrator<br>Apples {n}: Food Donation: Administrator"]):::chk
T_16["When I click #quot;Restore#quot; for #quot;Apples {n}#quot; in the recycle bin"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14_0
T_14_0 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then I see #quot;1 record restored.#quot;"]):::chk
T_18(["And the recycle bin has #quot;Old yogurt {n}#quot; but not #quot;Apples {n}#quot;"]):::chk
T_19(["And the Food Donation #quot;Apples {n}#quot; shows:<br>Load: Apples {n}<br>Weight (lb): 120<br>Estimated value: 228"]):::chk
T_20["When I click #quot;Delete for good#quot; for #quot;Old yogurt {n}#quot; in the recycle bin"]:::clicks
T_21(["Then I see #quot;1 record deleted for good.#quot;"]):::chk
T_22(["And the recycle bin holds as many deletes as before"]):::chk
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
subgraph T_23["↻ for any more"]
direction LR
T_23_0(["And the Food Donation #quot;Old yogurt {n}#quot; has no page any more"]):::chk
T_23_0 -->|"next"| T_23_0
end
T_24{{"When I log in as the warehouse lead"}}:::login
T_25(["Then the #quot;Food in by category#quot; view has changed since I first opened it:<br>Group: Records: Total<br>Produce: 1: 120<br>Dairy: 0: 0<br>Everything: 1: "]):::chk
T_e((Pass)):::ends
T_23_0 --> T_24
T_24 --> T_25
T_25 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_14 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_23 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Putting a record's related lists in order

### Moving Distributions above Shifts on a site's page

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1>"When I open the layout of Site"]:::go
T_2(["Then the first related list can't move up, and the last can't move down"]):::chk
T_3["When I move the #quot;Distributions#quot; related list above #quot;Shifts#quot;"]:::clicks
T_4[["And I save the layout"]]:::save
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
T_5>"And I open the Site #quot;Main pantry#quot;"]:::go
T_6(["Then its related lists show #quot;Distributions#quot; before #quot;Shifts#quot;"]):::chk
T_7>"When I open the layout of Site"]:::go
T_8["And I move the #quot;Shifts#quot; related list above #quot;Distributions#quot;"]:::clicks
T_9[["And I save the layout"]]:::save
T_10>"And I open the Site #quot;Main pantry#quot;"]:::go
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
T_11(["Then its related lists show #quot;Shifts#quot; before #quot;Distributions#quot;"]):::chk
T_e((Pass)):::ends
T_11 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Rough edges smoothed over

### A help bubble closes when you tap away from it

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1>"When I open the help for views on the Household list"]:::go
T_2["And I tap the page's heading"]:::clicks
T_3(["Then no help bubble is open"]):::chk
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

### Copy works on a page served without https

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I start a new Office 365 email account on a page without clipboard access"]:::clicks
T_2["And I copy the redirect address"]:::clicks
T_3(["Then the screen says it copied the redirect address, and the clipboard holds it"]):::chk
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

### Turning someone off asks first

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["And there is a user {temp}"]:::clicks
T_2["When I untick Active for {temp} and cancel"]:::clicks
T_3(["Then {temp} is still active"]):::chk
T_4["When I untick Active for {temp} and confirm"]:::clicks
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
T_5(["Then {temp} is turned off"]):::chk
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

### Every editor can be saved from its foot as well as its top

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
subgraph T_1["↻ for each of these editors has its Save button at the top and at the bottom"]
direction LR
T_1_0(["Then each of these editors has its Save button at the top and at the bottom:<br>Profiles<br>Objects<br>Layouts<br>Views<br>Dashboards<br>Forms<br>Home pages<br>Sidebars<br>Groups<br>Branding<br>Languages<br>Translations<br>Record edit"]):::chk
T_1_0 -->|"next"| T_1_0
end
T_2[["When I save a profile with the Save button at its foot"]]:::save
T_3(["Then the foot of the profile says it saved"]):::chk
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

### The first group says why nothing can go inside it yet

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
subgraph T_1["↻ for any others"]
direction LR
T_1_0["When I start the first group, before there are any others"]:::clicks
T_1_0 -->|"next"| T_1_0
end
T_2(["Then it says there are no other groups yet, rather than that none can go inside"]):::chk
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1_0
T_1_0 --> T_2
T_2 --> T_e
end
style T_1 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### My account can be reached on any screen size

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I open My account"]:::clicks
T_2(["Then I am on My account"]):::chk
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A change in Setup › Objects says it still needs saving

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I change the label of #quot;Household name#quot; on the #quot;Household#quot; object and apply it"]:::clicks
T_2(["Then a bar stays in view saying the object's changes aren't saved yet"]):::chk
T_3["When I discard the changes from that bar"]:::clicks
T_4(["Then the bar is gone and #quot;Household name#quot; has its old label"]):::chk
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

### A slow list says it is loading

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When the Household list is slow to load"]:::clicks
T_2(["Then it says Loading until the list arrives"]):::chk
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_2
T_2 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### The sign-in code box can be filled by a password manager

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction LR
T_s((Start)):::ends
T_0["When I reach the step that asks for the code from my authenticator"]:::clicks
T_1(["Then the code box is one a password manager such as Bitwarden can fill"]):::chk
T_e((Pass)):::ends
T_s --> T_0
T_0 --> T_1
T_1 --> T_e
end
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Setting up the food bank

### An administrator builds the food bank, and staff enter its first day

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
subgraph T_1["↻ for every object in the model"]
direction LR
T_1_0[("When I create a new object for every object in the model")]:::setup
T_1_0 -->|"next"| T_1_0
end
subgraph T_2["↻ for every profile in the model"]
direction LR
T_2_0[("And I create a new profile for every profile in the model")]:::setup
T_2_0 -->|"next"| T_2_0
end
subgraph T_3["↻ for every person on staff"]
direction LR
T_3_0[("And I create a new user for every person on staff")]:::setup
T_3_0 -->|"next"| T_3_0
end
subgraph T_4["↻ for every group in the model"]
direction LR
T_4_0[("And I create a new user group for every group in the model")]:::setup
T_4_0 -->|"next"| T_4_0
end
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1_0
T_1_0 --> T_2_0
T_2_0 --> T_3_0
T_3_0 --> T_4_0
T_4_0 --> T_turn0
end
subgraph T_r1[" "]
direction LR
subgraph T_5["↻ for every rule in the model"]
direction LR
T_5_0["And I add an access rule for every rule in the model"]:::clicks
T_5_0 -->|"next"| T_5_0
end
subgraph T_6["↻ for every account in the model"]
direction LR
T_6_0[("And I create a new email account for every account in the model")]:::setup
T_6_0 -->|"next"| T_6_0
end
subgraph T_7["↻ for every view in the model"]
direction LR
T_7_0[("And I create a new view for every view in the model")]:::setup
T_7_0 -->|"next"| T_7_0
end
subgraph T_8["↻ for every dashboard in the model"]
direction LR
T_8_0[("And I create a new dashboard for every dashboard in the model")]:::setup
T_8_0 -->|"next"| T_8_0
end
subgraph T_9["↻ for every public form in the model"]
direction LR
T_9_0[("And I create a new form for every public form in the model")]:::setup
T_9_0 -->|"next"| T_9_0
end
subgraph T_10["↻ for every home page in the model"]
direction LR
T_10_0[("And I create a new home page for every home page in the model")]:::setup
T_10_0 -->|"next"| T_10_0
end
T_turn1(("↴")):::turn
T_5_0 --> T_6_0
T_6_0 --> T_7_0
T_7_0 --> T_8_0
T_8_0 --> T_9_0
T_9_0 --> T_10_0
T_10_0 --> T_turn1
end
subgraph T_r2[" "]
direction LR
subgraph T_11["↻ for every sidebar in the model"]
direction LR
T_11_0[("And I create a new sidebar for every sidebar in the model")]:::setup
T_11_0 -->|"next"| T_11_0
end
T_12[/"And I enter the partner agencies and the sites"/]:::form
T_13{{"When I log in as the volunteer coordinator"}}:::login
T_14[/"And I enter the next two weeks of shifts"/]:::form
subgraph T_15["↻ for every person on staff signs in to their own home page and sidebar"]
direction LR
T_15_0(["Then every person on staff signs in to their own home page and sidebar"]):::chk
T_15_0 -->|"next"| T_15_0
end
T_16[["When I save this as the starting point for the other tests"]]:::save
T_turn2(("↴")):::turn
T_11_0 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15_0
T_15_0 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_1 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_4 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_5 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_6 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_9 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_10 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_11 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_15 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A volunteer shift, from signing up to hours

### Three shifts fill up, one volunteer signs up twice, and one doesn't come

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {ada}")]:::setup
T_1[("And a new person, {bo}")]:::setup
T_2[("And a new person, {cy}")]:::setup
T_3[("And a new person, {di}")]:::setup
T_4[("And a new person, {em}")]:::setup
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
T_5{{"And I am logged in as the executive director"}}:::login
T_6>"When I open the #quot;Volunteer hours by status#quot; view"]:::go
T_7{{"And I log in as the volunteer coordinator"}}:::login
subgraph T_8["↻ for every one of these"]
direction LR
T_8_0[("And I create a new Shift for every one of these:<br>Shift: Site: Shift date: Starts: Ends: Role: Slots needed<br>Sorting {n}: Main pantry: in 7 days: 9:00: 12:00: Sorting: 3<br>Distribution {n}: Main pantry: in 9 days: 13:00: 17:00: Distribution: 2<br>Driving {n}: Mobile pantry: in 8 days: 8:00: 14:00: Driver: 1")]:::setup
T_8_0 -->|"next"| T_8_0
end
subgraph T_9["↻ for every one of these visitors"]
direction LR
T_9_0[/"And I fill in the #quot;Volunteer sign-up#quot; form as ever…"/]:::form
T_9_0 -->|"next"| T_9_0
end
subgraph T_10["↻ for every one of these sign-ups from their entry"]
direction LR
T_10_0[["And I take every one of these sign-ups from their entry:<br>Volunteer: Shift: Result<br>{ada}: Sorting {n}: added<br>{bo}: Sorting {n}: added<br>{cy}: Sorting {n}: added<br>{di}: Distribution {n}: added<br>{ada}: Sorting {n}: already on it"]]:::save
T_10_0 -->|"next"| T_10_0
end
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8_0
T_8_0 --> T_9_0
T_9_0 --> T_10_0
T_10_0 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11>"And I open the Shift #quot;Sorting {n}#quot;"]:::go
T_12(["Then its #quot;Shift Signups#quot; list has 1 row with #quot;{ada}#quot;"]):::chk
T_13>"When I open the #quot;Unfilled shifts#quot; view"]:::go
T_14(["Then the view doesn't list #quot;Sorting {n}#quot;"]):::chk
T_15(["And the view shows for #quot;Distribution {n}#quot;:<br>Signed up: 1<br>Places left: 1"]):::chk
T_16(["And the view shows for #quot;Driving {n}#quot;:<br>Signed up: 0<br>Places left: 1"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17[("When I create a new Interaction:<br>Subject: Asked to cover Distribution {n}: no<br>Type: Call<br>Date: today<br>Person: {bo}")]:::setup
T_18>"And I open the #quot;Unfilled shifts#quot; view"]:::go
T_19(["Then the view shows for #quot;Distribution {n}#quot;:<br>Places left: 1"]):::chk
T_20[("When I create a new Interaction:<br>Subject: Asked to cover Distribution {n}: yes<br>Type: Call<br>Date: today")]:::setup
T_21["And I add {em} to the shift #quot;Distribution {n}#quot;"]:::clicks
T_22[("And I create a new Interaction:<br>Subject: Asked to cover Driving {n}: yes<br>Type: Call<br>Date: today<br>Person: {ada}")]:::setup
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23["And I add {ada} to the shift #quot;Driving {n}#quot;"]:::clicks
T_24>"And I open the #quot;Unfilled shifts#quot; view"]:::go
T_25(["Then the view lists none of these:<br>Sorting {n}<br>Distribution {n}<br>Driving {n}"]):::chk
subgraph T_26["↻ for every one of these"]
direction LR
T_26_0["When I edit the Shift Signup for every one of these:<br>Shift Signup: Status: Hours<br>{ada} – Sorting {n}: Attended: 3<br>{bo} – Sorting {n}: Attended: 3<br>{cy} – Sorting {n}: No-show: <br>{di} – Distribution {n}: Attended: 4<br>{em} – Distribution {n}: Attended: 4<br>{ada} – Driving {n}: Attended: 6"]:::clicks
T_26_0 -->|"next"| T_26_0
end
T_27{{"And I log in as the executive director"}}:::login
T_28(["Then the #quot;Volunteer hours by status#quot; view has changed since I first opened it:<br>Group: Records: Total<br>Attended: 5: 20<br>No-show: 1: "]):::chk
T_turn4(("↴")):::turn
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26_0
T_26_0 --> T_27
T_27 --> T_28
T_28 --> T_turn4
end
subgraph T_r5[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4 ~~~ T_r5
end
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_9 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_10 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_26 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T_r5 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## An administrator tidies the warehouse's sidebar

### A link to a guide is added for the warehouse, then taken off

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I add a group #quot;Guides#quot; to the #quot;Warehouse#quot; sidebar, with the link #quot;Cold storage rules {n}#quot; to #quot;https://example.org/food-safety#quot;"]:::clicks
T_2{{"And I log in as the warehouse lead"}}:::login
T_3(["Then my menu has the #quot;Warehouse#quot; sidebar's usual links, then #quot;Cold storage rules {n}#quot; under #quot;Guides#quot;"]):::chk
T_4(["And the menu link #quot;Cold storage rules {n}#quot; leads to #quot;https://example.org/food-safety#quot; in a new tab"]):::chk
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
T_5{{"When I log in as the intake coordinator"}}:::login
T_6(["Then my menu doesn't have #quot;Cold storage rules {n}#quot;"]):::chk
T_7{{"When I log in as the admin"}}:::login
T_8[["And I remove the newest group from the #quot;Warehouse#quot; sidebar"]]:::save
T_9{{"And I log in as the warehouse lead"}}:::login
T_10(["Then my menu has only the #quot;Warehouse#quot; sidebar's usual links"]):::chk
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
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Views filter on choices picked from a list, and group by owner

### A view of women who can be contacted, filtered on lists

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person with a surname no one else has, {ana}")]:::setup
T_1[("And a new relative of {ana}'s, {ben}")]:::setup
T_2[("And a new relative of {ana}'s, {cleo}")]:::setup
T_3{{"And I am logged in as the admin"}}:::login
subgraph T_4["↻ for every one of these"]
direction LR
T_4_0[("When I create a new Person for every one of these:<br>First Name: Last Name: Email: Gender: Type<br>{ana.first}: {ana.last}: {ana.email}: Woman: Supporter<br>{ben.first}: {ben.last}: {ben.email}: Man: Supporter<br>{cleo.first}: {cleo.last}: {cleo.email}: Woman: Volunteer")]:::setup
T_4_0 -->|"next"| T_4_0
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
T_5(["Then a filter on the Person field #quot;Gender#quot; that #quot;equals#quot; offers:<br>Woman<br>Man<br>Non-binary<br>Another gender<br>Prefer not to say"]):::chk
T_6(["And a filter on the Person field #quot;Do Not Contact#quot; that #quot;equals#quot; offers:<br>Yes<br>No"]):::chk
T_7["When I make a view of Person called #quot;Women to call {n}#quot;, showing #quot;Full Name, Email, Gender, Type#quot;, where:<br>Field: Operator: Value<br>Last Name: contains: {ana.last}<br>Gender: equals: Woman<br>Do Not Contact: equals: No"]:::clicks
T_8>"And I open the #quot;Women to call {n}#quot; view"]:::go
subgraph T_9["↻ for every one of these"]
direction LR
T_9_0(["Then the view lists every one of these:<br>{ana.email}<br>{cleo.email}"]):::chk
T_9_0 -->|"next"| T_9_0
end
T_10(["And the view lists none of these:<br>{ben.email}"]):::chk
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8
T_8 --> T_9_0
T_9_0 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_4 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_9 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### Tasks summarized by who owns them

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the intake coordinator"}}:::login
T_1[("When I create a new Task:<br>Subject: Call the church {n}<br>Status: Open")]:::setup
T_2{{"And I log in as the admin"}}:::login
T_3[("And I create a new Task:<br>Subject: Order the boxes {n}<br>Status: Open")]:::setup
T_4["And I make a view of Task called #quot;Tasks by owner {n}#quot;, showing #quot;Subject, Status#quot;, grouped by #quot;Owner#quot;, where:<br>Field: Operator: Value<br>Subject: contains: {n}"]:::clicks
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
T_5>"And I open the #quot;Tasks by owner {n}#quot; view"]:::go
T_6(["Then the view lists #quot;Call the church {n}#quot; under #quot;Grace Kim#quot;"]):::chk
T_7(["And the view lists #quot;Order the boxes {n}#quot; under #quot;Administrator#quot;"]):::chk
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

## Views as boards, calendars and grids

### Moving a task's card to another column changes its status

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["And there is an open task {chore}"]:::clicks
T_2["When I make a kanban view of Task with columns from #quot;Status#quot;, shared with #quot;Pantry Staff#quot;"]:::clicks
T_3["And I open that board"]:::clicks
T_4(["Then the {chore} card is in the #quot;Open#quot; column"]):::chk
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
T_5["When I drag the {chore} card to #quot;Done#quot;"]:::clicks
T_6(["Then the {chore} card is in the #quot;Done#quot; column"]):::chk
T_7(["And {chore} is saved with the status #quot;Done#quot;"]):::chk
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

### Someone who can only read the records can't move their cards

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I make a kanban view of Site with columns from #quot;Site type#quot;, shared with #quot;Pantry Staff#quot;"]:::clicks
T_2{{"And I am logged in as the intake coordinator"}}:::login
T_3["And I open that board"]:::clicks
T_4(["Then the board shows the sites, and none of them can be moved"]):::chk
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

### A calendar of shifts shows each on its day

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["And there is a shift {drill} at the main pantry 40 days from now"]:::clicks
T_2["When I make a calendar view of Shift on #quot;Shift date#quot;"]:::clicks
T_3["And I open that calendar"]:::clicks
T_4(["Then this week does not show {drill}"]):::chk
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
T_5["When I show the month of {drill}"]:::clicks
T_6(["Then {drill} is on its day"]):::chk
T_7>"When I open the day of {drill}"]:::go
T_8(["Then the day shows {drill} all day"]):::chk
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

### Saving every changed row of a grid keeps the good ones when one is refused

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["And there is an open task {first}"]:::clicks
T_2["And there is an open task {second}"]:::clicks
T_3["When I make an editable grid of this run's tasks"]:::clicks
T_4["And I open that grid"]:::clicks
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
T_5["And in the grid I set {first}'s #quot;Status#quot; to #quot;Done#quot;"]:::clicks
T_6["And in the grid I set {second}'s #quot;Subject#quot; to #quot;#quot;"]:::clicks
T_7[["And I save all the changes"]]:::save
T_8(["Then {second}'s row is highlighted as not saved"]):::chk
T_9(["And {first}'s row is saved"]):::chk
T_10(["And {first} is saved with the status #quot;Done#quot;"]):::chk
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
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### New at the top of a grid adds an empty row there, which saves as a new task

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["And there is an open task {first}"]:::clicks
T_2["When I make an editable grid of this run's tasks"]:::clicks
T_3["And I open that grid"]:::clicks
T_4(["Then the grid has New beside Save all at the top only"]):::chk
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
T_5(["And New looks different from Save all"]):::chk
T_6["When I click New at the top of the grid"]:::clicks
T_7(["Then the grid's first row is new and empty"]):::chk
T_8["When in the new row I set #quot;Subject#quot; to a task {added} and #quot;Status#quot; to #quot;Open#quot;"]:::clicks
T_9[["And I save all the changes"]]:::save
T_10(["Then the new row is saved as {added}"]):::chk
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
T_11(["And {added} is saved with the status #quot;Open#quot;"]):::chk
T_e((Pass)):::ends
T_11 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### On a long grid, New at the bottom adds the row at the bottom

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["And there are 9 open tasks"]:::clicks
T_2["When I make an editable grid of this run's tasks"]:::clicks
T_3["And I open that grid"]:::clicks
T_4(["Then the grid has New beside Save all at the top and the bottom"]):::chk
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
T_5["When I click New at the bottom of the grid"]:::clicks
T_6(["Then the grid's last row is new and empty"]):::chk
T_7["When I click New at the top of the grid"]:::clicks
T_8(["Then the grid's first row is new and empty"]):::chk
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

## Choosing the view a list opens on

### A pinned view is the one the list opens on, until it is unpinned

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I make a table view of Task called {early}"]:::clicks
T_2["And I make a table view of Task called {late}"]:::clicks
T_3>"And I open the Task list"]:::go
T_4(["Then Edit view and New view sit beside the view picker"]):::chk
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
T_5[/"When I choose the view {early}"/]:::form
T_6["And I pin the view"]:::clicks
T_7[/"And I choose the view {late}"/]:::form
T_8>"And I open the Task list again"]:::go
T_9(["Then the list shows the view {early}, pinned"]):::chk
T_10["When I unpin the view"]:::clicks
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
T_11[/"And I choose the view {late}"/]:::form
T_12>"And I open the Task list again"]:::go
T_13(["Then the list shows the view {late}, not pinned"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A pinned view follows me to a new browser

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I make a table view of Task called {mine}"]:::clicks
T_2>"And I open the Task list"]:::go
T_3[/"And I choose the view {mine}"/]:::form
T_4["And I pin the view"]:::clicks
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
T_5["And I sign in again on a new browser as the admin"]:::clicks
T_6>"And I open the Task list"]:::go
T_7(["Then the list shows the view {mine}, pinned"]):::chk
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

# tests/youth-mentoring

## Another tool gets an API token

### A token acts as the program manager, and stops when it is paused or revoked

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1[("When I create a new API token, #quot;Funder report {n}#quot;, that acts as the program manager until in 90 days")]:::setup
T_2(["Then the token is shown once, and never again"]):::chk
T_3(["And the tool can read youth profiles, such as #quot;Johnson#quot;"]):::chk
T_4(["And the tool gets the answer 200 from #quot;/api/events?after=0&limit=10#quot;"]):::chk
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
T_5(["And the tool gets the answer 403 from #quot;/api/admin/users#quot;"]):::chk
T_6(["And a tool with the wrong token gets the answer 401 from #quot;/api/records/youthProfile#quot;"]):::chk
T_7[/"When I clear the tick that makes the token active"/]:::form
T_8(["Then the tool gets the answer 401 from #quot;/api/records/youthProfile#quot;"]):::chk
T_9["When I add the tick that makes the token active"]:::clicks
T_10(["Then the tool gets the answer 200 from #quot;/api/records/youthProfile#quot;"]):::chk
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
T_11[["When I remove the token with #quot;Revoke#quot;"]]:::save
T_12(["Then the tool gets the answer 401 from #quot;/api/records/youthProfile#quot;"]):::chk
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

## A mentor's application file

### A check fails, is run again, and the mentor is cleared until the first one expires

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {mentor}")]:::setup
T_1{{"And I am logged in as the recruitment coordinator"}}:::login
T_2[/"When I choose #quot;she/they#quot; as my pronouns, and enter…"/]:::form
T_3[/"And I fill in the #quot;Mentor application#quot; form as a v…"/]:::form
T_4{{"And I log in as the admin"}}:::login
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
T_5(["Then the send log has #quot;Thank you for applying to mentor#quot; to {mentor}"]):::chk
T_6(["And the Users page shows #quot;(she/they)#quot; for Tess Lindqvist"]):::chk
T_7{{"When I log in as the recruitment coordinator"}}:::login
T_8[("And I create a new Volunteer, {mentor}")]:::setup
T_9[("And I create a new Mentor Application:<br>Application: {mentor} application<br>Mentor: {mentor}<br>Applied: today<br>Stage: Applied<br>Interests: Reading<br>Availability: Weekday evenings")]:::setup
T_10[/"And I choose the status #quot;Applied#quot; for the #quot;Mentor…"/]:::form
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
T_11[["And I save the #quot;Mentor application#quot; entry from {mentor} as a PDF in the files of the Mentor Application #quot;{mentor} application#quot;"]]:::save
T_12(["Then the PDF is in the files of the Mentor Application #quot;{mentor} application#quot;"]):::chk
T_13["When I edit the Person #quot;{mentor}#quot;:<br>Pronouns: they/them"]:::clicks
T_14(["Then the record shows:<br>Pronouns: they/them"]):::chk
T_15["When I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Interviewed<br>Interviewed on: today"]:::clicks
subgraph T_16["↻ for every one of these"]
direction LR
T_16_0[("And I create a new Background Check for every one of these:<br>Check: Application: Check type: Requested: Result<br>Criminal check – {mentor}: {mentor} application: Criminal: today: Pending<br>Driving check – {mentor}: {mentor} application: Driving: today: Pending<br>References check – {mentor}: {mentor} application: References: today: Pending")]:::setup
T_16_0 -->|"next"| T_16_0
end
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16_0
T_16_0 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Background check"]:::clicks
T_18(["Then the Mentor Application #quot;{mentor} application#quot; shows:<br>Checks cleared: 0"]):::chk
subgraph T_19["↻ for every one of these"]
direction LR
T_19_0["When I edit the Background Check for every one of these:<br>Background Check: Result: Cleared on: Expires<br>Criminal check – {mentor}: Clear: today: in 1095 days<br>Driving check – {mentor}: Failed: : <br>References check – {mentor}: Clear: today: in 730 days"]:::clicks
T_19_0 -->|"next"| T_19_0
end
T_20(["Then the Mentor Application #quot;{mentor} application#quot; shows:<br>Checks cleared: 2"]):::chk
T_21[("When I create a new Background Check:<br>Check: Driving check (again) – {mentor}<br>Application: {mentor} application<br>Check type: Driving<br>Requested: today<br>Result: Pending")]:::setup
T_22["And I edit the Background Check #quot;Driving check (again) – {mentor}#quot;:<br>Result: Clear<br>Cleared on: today<br>Expires: in 365 days"]:::clicks
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19_0
T_19_0 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then the Mentor Application #quot;{mentor} application#quot; shows:<br>Checks cleared: 3<br>Clearance ends: in 365 days"]):::chk
T_24["When I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Trained<br>Trained on: today"]:::clicks
T_25["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Approved<br>Cleared until: in 365 days"]:::clicks
T_26(["Then the record shows:<br>Stage: Approved<br>Cleared until: in 365 days"]):::chk
T_e((Pass)):::ends
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_16 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_19 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A pronoun an administrator adds on Person can be chosen on My account

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2["When I add the choice #quot;ze/zir#quot; to the #quot;Pronouns#quot; field on the #quot;Person#quot; object"]:::clicks
T_3{{"And I log in as the recruitment coordinator"}}:::login
T_4[/"And I choose #quot;ze/zir#quot; as my pronouns, and enter ho…"/]:::form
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
T_5{{"And I log in as the admin"}}:::login
T_6(["Then the Users page shows #quot;(ze/zir)#quot; for the recruitment coordinator"]):::chk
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

## An administrator installs a plugin from the catalog

### A plugin is checked, installed and taken away again

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow that can reach the plugin catalog")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2>"When I open the plugin catalog"]:::go
T_3(["Then a category shows only its own plugins, and all of them come back after"]):::chk
T_4(["And searching for a plugin by name shows it, and clearing the search shows them all"]):::chk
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
T_5[/"When I choose a plugin from the catalog and check…"/]:::form
T_6(["Then the preview names that plugin, and warns to trust who made it"]):::chk
T_7["When I click #quot;Install#quot;"]:::clicks
T_8(["Then the plugin is installed and on, and the catalog no longer offers it"]):::chk
T_9>"When I open the address #quot;/admin/plugins#quot;"]:::go
T_10(["Then the installed plugin is #quot;On#quot;"]):::chk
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
T_11[["When I remove the installed plugin"]]:::save
T_12(["Then the installed plugin is #quot;Removed#quot;"]):::chk
T_13(["And the catalog offers it again"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## An administrator changes the referral form

### A new question is asked, answered and taken off again

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[("And a new relative of {youth}'s, {guardian}")]:::setup
T_2{{"And I am logged in as the admin"}}:::login
T_3["When I add the question #quot;How soon do they need a mentor?#quot; to the #quot;Youth referral#quot; form, with the choices #quot;This week, This month, No hurry#quot;"]:::clicks
T_4[/"And I fill in the #quot;Youth referral#quot; form as a visit…"/]:::form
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
T_5{{"And I log in as the program manager"}}:::login
T_6>"And I open the #quot;Youth referral#quot; entry from {youth}"]:::go
T_7(["Then the entry answers #quot;How soon do they need a mentor?#quot; with #quot;This month#quot;"]):::chk
T_8{{"When I log in as the admin"}}:::login
T_9[["And I remove the last question from the #quot;Youth referral#quot; form"]]:::save
T_10(["Then the #quot;Youth referral#quot; form asks #quot;Why are you referring them?#quot;"]):::chk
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
T_11(["And the #quot;Youth referral#quot; form doesn't ask #quot;How soon do they need a mentor?#quot;"]):::chk
T_e((Pass)):::ends
T_11 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## The recruitment checkers read the match file

### A checker reads a match and puts it on hold, and Jamal never sees it

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1{{"And I am logged in as the program manager"}}:::login
T_2[("And a new youth who likes #quot;Science#quot;, {youth}, waiting for 40 days")]:::setup
T_3[("When I create a new Match:<br>Match: Wei Zhang & {youth}<br>Youth: {youth}<br>Mentor application: Wei Zhang application<br>Mentor: Wei Zhang<br>Start date: 12 days ago<br>Status: Active")]:::setup
T_4["And I edit the Youth Profile #quot;{youth}#quot;:<br>Status: Matched"]:::clicks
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
T_5{{"And I log in as Jamal Reed"}}:::login
T_6(["Then I can't find or open the Match #quot;Wei Zhang & {youth}#quot;"]):::chk
T_7{{"When I log in as the recruitment coordinator"}}:::login
T_8(["Then the Match #quot;Wei Zhang & {youth}#quot; shows:<br>Match: Wei Zhang & {youth}<br>Status: Active<br>Start date: 12 days ago"]):::chk
T_9["When I edit the Match #quot;Wei Zhang & {youth}#quot;:<br>Status: On hold"]:::clicks
T_10{{"And I log in as the program manager"}}:::login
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
T_11(["Then the Match #quot;Wei Zhang & {youth}#quot; shows:<br>Match: Wei Zhang & {youth}<br>Status: On hold"]):::chk
T_12{{"When I log in as Jamal Reed"}}:::login
T_13(["Then I can't find or open the Match #quot;Wei Zhang & {youth}#quot;"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Staff comment on a person and attach files

### A comment and two files are added, read by a specialist, and removed

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person with a surname no one else has, {volunteer}")]:::setup
T_1[("And a new person with a surname no one else has, {reference}")]:::setup
T_2{{"And I am logged in as the program manager"}}:::login
T_3[("When I create a new Supporter, {reference}")]:::setup
T_4[("And I create a new Volunteer, {volunteer}")]:::setup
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
T_5(["Then I see #quot;No comments yet.#quot;"]):::chk
T_6[/"When I enter the comment #quot;Spoke today, very keen.…"/]:::form
T_7(["Then the comment #quot;Spoke today, very keen#quot; is by #quot;Nadia Brooks#quot; and links to {reference}"]):::chk
T_8["When I add a photo, #quot;badge-{n}.png#quot;, and a note, #quot;call-notes-{n}.txt#quot;, to the files"]:::clicks
T_9(["Then the files list #quot;badge-{n}.png#quot; and #quot;call-notes-{n}.txt#quot;, by #quot;Nadia Brooks#quot;"]):::chk
T_10(["And the photo #quot;badge-{n}.png#quot; opens in the viewer and downloads"]):::chk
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
T_11["When I click the mention of {reference} in the comment #quot;Spoke today, very keen#quot;"]:::clicks
T_12(["Then I see the heading #quot;{reference}#quot;"]):::chk
T_13(["And the comment #quot;Spoke today, very keen#quot; says it #quot;mentioned this on#quot; the page of {volunteer}"]):::chk
T_14{{"When I log in as Jamal Reed"}}:::login
T_15>"And I open the Person #quot;{volunteer}#quot;"]:::go
T_16(["Then I see #quot;Spoke today, very keen#quot;"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["And I can't delete the comment #quot;Spoke today, very keen#quot;"]):::chk
T_18(["And the files list #quot;badge-{n}.png#quot; but can't be added to or removed"]):::chk
T_19[/"When I enter the comment #quot;Thanks, I will follow up…"/]:::form
T_20(["Then I can delete the comment #quot;Thanks, I will follow up ({n})#quot;"]):::chk
T_21{{"When I log in as the program manager"}}:::login
T_22>"And I open the Person #quot;{volunteer}#quot;"]:::go
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23[["And I remove the comment #quot;Spoke today, very keen#quot;"]]:::save
T_24[["And I remove the file #quot;badge-{n}.png#quot;"]]:::save
T_25[["And I remove the file #quot;call-notes-{n}.txt#quot;"]]:::save
T_26>"And I open the Person #quot;{volunteer}#quot;"]:::go
T_27(["Then I see #quot;Thanks, I will follow up ({n})#quot;"]):::chk
T_28(["And I don't see #quot;Spoke today, very keen#quot;"]):::chk
T_turn4(("↴")):::turn
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_28
T_28 --> T_turn4
end
subgraph T_r5[" "]
direction LR
T_29(["And there are no files"]):::chk
T_e((Pass)):::ends
T_29 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4 ~~~ T_r5
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T_r5 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## The first sign-in on a new install

### A mistyped password is caught, and the data is kept safe

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new install of the desktop app")]:::setup
T_1[("And a new person, {founder}")]:::setup
T_2>"When I open the desktop app"]:::go
T_3(["Then I land on #quot;/welcome#quot;"]):::chk
T_4[/"When I fill in my name as {founder}, and a passwor…"/]:::form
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
T_5["And I click #quot;Create my account#quot;"]:::clicks
T_6(["Then I'm told #quot;The passwords don't match#quot;"]):::chk
T_7[/"When I enter the password again without the mistak…"/]:::form
T_8["And I click #quot;Create my account#quot;"]:::clicks
T_9(["Then I see the heading #quot;Keep your data safe#quot;"]):::chk
T_10["When I click #quot;Save key…#quot;"]:::clicks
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
T_11(["Then the key is saved on the computer"]):::chk
T_12["When I click #quot;Choose a folder…#quot;"]:::clicks
T_13(["Then the first backup is in the backup folder"]):::chk
T_14["When I click #quot;Open MissionFlow#quot;"]:::clicks
T_15(["Then I see the heading #quot;Welcome, {founder}#quot;"]):::chk
T_16>"When I go to the #quot;This computer#quot; page from the menu"]:::go
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
subgraph T_17["↻ for every day"]
direction LR
T_17_0(["Then this computer backs up every day, and lists 1 backup"]):::chk
T_17_0 -->|"next"| T_17_0
end
T_18["When I click #quot;Back up now#quot;"]:::clicks
T_19(["Then I see #quot;Backed up.#quot;"]):::chk
T_20(["And the backups listed are all in the backup folder"]):::chk
T_21["When I log out"]:::clicks
T_22["And I log in to the desktop app as {founder}"]:::clicks
T_turn3(("↴")):::turn
T_17_0 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then I see the heading #quot;Welcome, {founder}#quot;"]):::chk
T_24["When I close the desktop app and open it again"]:::clicks
T_25(["Then I land on #quot;/login#quot;"]):::chk
T_26["When I log in to the desktop app as {founder}"]:::clicks
T_27(["Then I see the heading #quot;Welcome, {founder}#quot;"]):::chk
T_e((Pass)):::ends
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_17 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A month at the mentoring program

### The reports add up to everything people entered

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
subgraph T_0["↻ for every week at the mentoring program"]
direction LR
T_0_0["When I play out every week at the mentoring program"]:::clicks
T_0_0 -->|"next"| T_0_0
end
T_1{{"And I log in as the admin"}}:::login
subgraph T_2["↻ for every view in the model has records"]
direction LR
T_2_0(["Then every view in the model has records"]):::chk
T_2_0 -->|"next"| T_2_0
end
subgraph T_3["↻ for every total matches what was entered"]
direction LR
T_3_0(["And every total matches what was entered"]):::chk
T_3_0 -->|"next"| T_3_0
end
T_4[["When I save this as a demo"]]:::save
T_turn0(("↴")):::turn
T_s --> T_0_0
T_0_0 --> T_1
T_1 --> T_2_0
T_2_0 --> T_3_0
T_3_0 --> T_4
T_4 --> T_turn0
end
subgraph T_r1[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1
end
style T_0 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A match keeps its own history

### A match is made, handed over, checked in on and closed

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1{{"And I am logged in as the program manager"}}:::login
T_2[("And a new youth who likes #quot;Cooking#quot;, {youth}, waiting for 30 days")]:::setup
T_3[("When I create a new Match:<br>Match: Rosa Delgado & {youth}<br>Youth: {youth}<br>Mentor application: Rosa Delgado application<br>Mentor: Rosa Delgado<br>Start date: today<br>Status: Active")]:::setup
T_4["And I edit the Youth Profile #quot;{youth}#quot;:<br>Status: Matched"]:::clicks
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
T_5>"And I open the Match #quot;Rosa Delgado & {youth}#quot;"]:::go
T_6(["Then its history reads, newest first:<br>What: From: To: By<br>Created: —: Rosa Delgado & {youth}: Nadia Brooks"]):::chk
T_7{{"When I log in as the admin"}}:::login
T_8["And I edit the Match #quot;Rosa Delgado & {youth}#quot;:<br>Owner: Ana Souza"]:::clicks
T_9{{"And I log in as Ana Souza"}}:::login
T_10["And I add a check-in to the match #quot;Rosa Delgado & {youth}#quot;:<br>Date: today<br>Spoke with: Guardian<br>Meetings this month: 4<br>Hours: 9"]:::clicks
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
T_11{{"And I log in as the program manager"}}:::login
T_12["And I edit the Match #quot;Rosa Delgado & {youth}#quot;:<br>Status: Closed<br>Close reason: Moved away"]:::clicks
T_13["And I edit the Youth Profile #quot;{youth}#quot;:<br>Status: Closed"]:::clicks
T_14(["Then the Match #quot;Rosa Delgado & {youth}#quot; shows:<br>Status: Closed<br>Close reason: Moved away<br>Last check-in: today"]):::chk
T_15(["And its history reads, newest first:<br>What: From: To: By<br>Status: Active: Closed: Nadia Brooks<br>Close reason: —: Moved away: Nadia Brooks<br>Last check-in: —: today: Ana Souza<br>Latest check-in: —: today: —<br>Hours this year: 0: 9: —<br>Check-ins: 0: 1: —<br>Owner changed: Nadia Brooks: Ana Souza: Administrator<br>Created: —: Rosa Delgado & {youth}: Nadia Brooks"]):::chk
T_16(["And the Youth Profile #quot;{youth}#quot; shows:<br>Status: Closed"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["And its history reads, newest first:<br>What: From: To: By<br>Status: Matched: Closed: Nadia Brooks<br>Status: Waiting: Matched: Nadia Brooks<br>Created: —: {youth}: Nadia Brooks"]):::chk
T_e((Pass)):::ends
T_17 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Text typed in a lookup box isn't mistaken for a record

### A misspelt school is pointed out, and then cleared, picked and emptied

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1{{"And I am logged in as the program manager"}}:::login
T_2[("And a new youth who likes #quot;Art#quot;, {youth}, waiting for 20 days")]:::setup
T_3>"When I open the Youth Profile #quot;{youth}#quot; to edit"]:::go
T_4[/"And I clear the #quot;School#quot; box"/]:::form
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
T_5["And I click #quot;Save#quot;"]:::clicks
T_6(["Then the record shows:<br>School: —"]):::chk
T_7>"When I open the Youth Profile #quot;{youth}#quot; to edit"]:::go
T_8[/"And I enter #quot;Rosevelt Hihg#quot; in the #quot;School#quot; box wi…"/]:::form
T_9(["Then the #quot;School#quot; box says #quot;Nothing is picked yet#quot;"]):::chk
T_10["When I click #quot;Save#quot;"]:::clicks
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
T_11(["Then the #quot;School#quot; box says #quot;Nothing is picked yet#quot;"]):::chk
T_12(["And the record isn't saved"]):::chk
T_13[/"When I choose #quot;Roosevelt High School#quot; in the #quot;Scho…"/]:::form
T_14["And I click #quot;Save#quot;"]:::clicks
T_15(["Then the record shows:<br>School: Roosevelt High School"]):::chk
T_16>"When I open the Youth Profile #quot;{youth}#quot; to edit"]:::go
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17[/"And I enter #quot;Lincon#quot; in the #quot;School#quot; box without p…"/]:::form
T_18["And I click #quot;Save#quot;"]:::clicks
T_19(["Then the #quot;School#quot; box says #quot;Nothing is picked yet#quot;"]):::chk
T_20(["And the record isn't saved"]):::chk
T_21[/"When I clear the #quot;School#quot; box"/]:::form
T_22["And I click #quot;Save#quot;"]:::clicks
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then the record shows:<br>School: —"]):::chk
T_e((Pass)):::ends
T_23 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A visitor to the referral form can't send a school they only typed

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[/"When I fill in the #quot;Youth referral#quot; form as a visi…"/]:::form
T_2(["Then the visitor's #quot;School#quot; box says #quot;Nothing is picked yet#quot;, and nothing is sent"]):::chk
T_3[/"When I clear the visitor's #quot;School#quot; box, and send…"/]:::form
T_4(["Then the visitor is thanked"]):::chk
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
T_5{{"When I log in as the program manager"}}:::login
T_6>"And I open the #quot;Youth referral#quot; entry from {youth}"]:::go
T_7(["Then the entry says #quot;They'd like this.#quot;"]):::chk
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

### An administrator can't set a default school they only typed

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1["When I edit the field #quot;School#quot; of the object #quot;Youth Profile#quot;"]:::clicks
T_2[/"And I enter #quot;Rosevelt Hihg#quot; in the #quot;Default value#quot;…"/]:::form
T_3["And I click #quot;Apply#quot;"]:::clicks
T_4(["Then the #quot;Default value#quot; box says #quot;Nothing is picked yet#quot;"]):::chk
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
T_5(["And the field isn't applied"]):::chk
T_6[/"When I clear the #quot;Default value#quot; box"/]:::form
T_7["And I click #quot;Apply#quot;"]:::clicks
T_8(["Then the field is applied"]):::chk
T_9["When I give the question #quot;School#quot; of the #quot;Youth referral#quot; form a default value"]:::clicks
T_10[/"And I enter #quot;Rosevelt Hihg#quot; in the #quot;Default value#quot;…"/]:::form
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
T_11["And I click #quot;Save#quot;"]:::clicks
T_12(["Then the #quot;Default value#quot; box says #quot;Nothing is picked yet#quot;"]):::chk
T_13(["And the form isn't saved"]):::chk
T_14[/"When I clear the #quot;Default value#quot; box"/]:::form
T_15["And I click #quot;Save#quot;"]:::clicks
T_16(["Then the form is saved"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## The youth who has waited longest is matched

### A match is made and handed to Jamal, and Ana can't see it

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1{{"And I am logged in as the program manager"}}:::login
T_2[("And a new youth who likes #quot;Gaming, Science#quot;, {youth}, waiting for 500 days")]:::setup
T_3>"When I open the #quot;Youth waiting to be matched#quot; view"]:::go
T_4(["Then the view starts with #quot;{youth}#quot;"]):::chk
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
T_5[("When I create a new Match:<br>Match: Wei Zhang & {youth}<br>Youth: {youth}<br>Mentor application: Wei Zhang application<br>Mentor: Wei Zhang<br>Start date: today<br>Status: Active")]:::setup
T_6["And I edit the Youth Profile #quot;{youth}#quot;:<br>Status: Matched"]:::clicks
T_7{{"And I log in as the admin"}}:::login
T_8["And I edit the Match #quot;Wei Zhang & {youth}#quot;:<br>Owner: Jamal Reed"]:::clicks
T_9[("And I create a new Task:<br>Owner: Jamal Reed<br>Subject: First check-in: Wei Zhang & {youth}<br>Status: Open<br>Due Date: in 7 days")]:::setup
T_10{{"And I log in as Jamal Reed"}}:::login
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
T_11(["Then I see #quot;Wei Zhang & {youth}#quot;"]):::chk
T_12(["And search finds 1 Task called #quot;First check-in: Wei Zhang & {youth}#quot;"]):::chk
T_13{{"When I log in as Ana Souza"}}:::login
T_14(["Then I don't see #quot;Wei Zhang & {youth}#quot;"]):::chk
T_15(["And search finds 0 Match called #quot;Wei Zhang & {youth}#quot;"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A mentor whose checks have expired is refused, so another is chosen

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1{{"And I am logged in as the program manager"}}:::login
T_2[("And a new youth who likes #quot;Gaming, Science#quot;, {youth}, waiting for 500 days")]:::setup
T_3>"When I open the #quot;Youth waiting to be matched#quot; view"]:::go
T_4(["Then the view starts with #quot;{youth}#quot;"]):::chk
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
T_5(["Then MissionFlow refuses a new Match, saying #quot;background checks are current#quot;:<br>Match: Kai Nakamura & {youth}<br>Youth: {youth}<br>Mentor application: Kai Nakamura application<br>Mentor: Kai Nakamura<br>Start date: today<br>Status: Active"]):::chk
T_6[("When I create a new Match:<br>Match: Wei Zhang & {youth}<br>Youth: {youth}<br>Mentor application: Wei Zhang application<br>Mentor: Wei Zhang<br>Start date: today<br>Status: Active")]:::setup
T_7["And I edit the Youth Profile #quot;{youth}#quot;:<br>Status: Matched"]:::clicks
T_8{{"And I log in as the admin"}}:::login
T_9["And I edit the Match #quot;Wei Zhang & {youth}#quot;:<br>Owner: Ana Souza"]:::clicks
T_10{{"And I log in as Ana Souza"}}:::login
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
T_11(["Then I see #quot;Wei Zhang & {youth}#quot;"]):::chk
T_12{{"When I log in as Jamal Reed"}}:::login
T_13(["Then search finds 0 Match called #quot;Wei Zhang & {youth}#quot;"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A match's numbers keep themselves

### Check-ins logged out of order are counted right

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[("And a new match of {youth} with #quot;Rosa Delgado#quot;, run by Jamal Reed for 500 days")]:::setup
T_2{{"And I am logged in as Jamal Reed"}}:::login
T_3["When I add a check-in to the match #quot;{match}#quot;:<br>Date: January 1<br>Spoke with: Youth<br>Meetings this month: 2<br>Hours: 6"]:::clicks
T_4["And I add a check-in to the match #quot;{match}#quot;:<br>Date: today<br>Spoke with: Guardian<br>Meetings this month: 1<br>Hours: 3"]:::clicks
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
T_5["And I add a check-in to the match #quot;{match}#quot;:<br>Date: December 12 last year<br>Spoke with: Mentor<br>Meetings this month: 4<br>Hours: 8"]:::clicks
T_6(["Then the Match #quot;{match}#quot; shows:<br>Check-ins: 3<br>Latest check-in: today<br>Hours this year: 9"]):::chk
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

### A mentor's clearance lapses, and no check-in goes in until it is renewed

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {mentor}")]:::setup
T_1[("And a new person, {youth}")]:::setup
T_2[("And a new mentor, {mentor}, cleared for 45 more days")]:::setup
T_3[("And a new match of {youth} with #quot;{mentor}#quot;, run by Ana Souza for 25 days")]:::setup
T_4{{"When I log in as the recruitment coordinator"}}:::login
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
T_5["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Cleared until: 1 day ago"]:::clicks
T_6{{"And I log in as Ana Souza"}}:::login
T_7(["Then MissionFlow refuses a new Match Check-in, saying #quot;whose background checks are current#quot;:<br>Check-in: {match}, refused<br>Match: {match}<br>Date: today<br>Spoke with: Mentor<br>Meetings this month: 2<br>Hours: 4"]):::chk
T_8{{"When I log in as the recruitment coordinator"}}:::login
T_9["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Cleared until: in 365 days"]:::clicks
T_10{{"And I log in as Ana Souza"}}:::login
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
T_11["And I add a check-in to the match #quot;{match}#quot;:<br>Date: today<br>Spoke with: Mentor<br>Meetings this month: 2<br>Hours: 4"]:::clicks
T_12(["Then the Match #quot;{match}#quot; shows:<br>Check-ins: 1<br>Latest check-in: today"]):::chk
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

## A mentor goes from applying to approved

### All three checks come back clear, and the mentor is approved

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {mentor}")]:::setup
T_1[/"When I fill in the #quot;Mentor application#quot; form as a…"/]:::form
T_2{{"And I log in as the recruitment coordinator"}}:::login
T_3[("And I create a new Volunteer, {mentor}")]:::setup
T_4[("And I create a new Mentor Application:<br>Application: {mentor} application<br>Mentor: {mentor}<br>Applied: today<br>Stage: Applied<br>Interests: Art, Music<br>Availability: Saturday mornings")]:::setup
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
T_5(["Then the record shows:<br>Stage: Applied"]):::chk
T_6[/"When I choose the status #quot;Applied#quot; for the #quot;Mentor…"/]:::form
T_7["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Interviewed<br>Interviewed on: today"]:::clicks
subgraph T_8["↻ for every one of these"]
direction LR
T_8_0[("And I create a new Background Check for every one of these:<br>Check: Application: Check type: Requested: Result<br>Criminal check – {mentor}: {mentor} application: Criminal: today: Pending<br>Driving check – {mentor}: {mentor} application: Driving: today: Pending<br>References check – {mentor}: {mentor} application: References: today: Pending")]:::setup
T_8_0 -->|"next"| T_8_0
end
T_9["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Background check"]:::clicks
subgraph T_10["↻ for every one of these"]
direction LR
T_10_0["When I edit the Background Check for every one of these:<br>Background Check: Result: Cleared on: Expires<br>References check – {mentor}: Clear: today: in 700 days<br>Criminal check – {mentor}: Clear: today: in 550 days<br>Driving check – {mentor}: Clear: today: in 730 days"]:::clicks
T_10_0 -->|"next"| T_10_0
end
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8_0
T_8_0 --> T_9
T_9 --> T_10_0
T_10_0 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Trained<br>Trained on: tomorrow"]:::clicks
T_12["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Approved<br>Cleared until: in 550 days"]:::clicks
T_13(["Then the record shows:<br>Stage: Approved"]):::chk
T_14{{"When I log in as the program manager"}}:::login
T_15>"And I open the #quot;Mentor pipeline by stage#quot; view"]:::go
T_16(["Then the view lists #quot;{mentor} application#quot; under #quot;Approved#quot;"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_10 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### An old reference check has expired, and is done again

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {mentor}")]:::setup
T_1[/"When I fill in the #quot;Mentor application#quot; form as a…"/]:::form
T_2{{"And I log in as the recruitment coordinator"}}:::login
T_3[("And I create a new Volunteer, {mentor}")]:::setup
T_4[("And I create a new Mentor Application:<br>Application: {mentor} application<br>Mentor: {mentor}<br>Applied: today<br>Stage: Applied<br>Interests: Art, Music<br>Availability: Saturday mornings")]:::setup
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
T_5(["Then the record shows:<br>Stage: Applied"]):::chk
T_6[/"When I choose the status #quot;Applied#quot; for the #quot;Mentor…"/]:::form
T_7["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Interviewed<br>Interviewed on: today"]:::clicks
subgraph T_8["↻ for every one of these"]
direction LR
T_8_0[("And I create a new Background Check for every one of these:<br>Check: Application: Check type: Requested: Result<br>Criminal check – {mentor}: {mentor} application: Criminal: today: Pending<br>Driving check – {mentor}: {mentor} application: Driving: today: Pending<br>References check – {mentor}: {mentor} application: References: today: Pending")]:::setup
T_8_0 -->|"next"| T_8_0
end
T_9["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Background check"]:::clicks
subgraph T_10["↻ for every one of these"]
direction LR
T_10_0["When I edit the Background Check for every one of these:<br>Background Check: Result: Cleared on: Expires<br>Driving check – {mentor}: Clear: today: in 600 days<br>References check – {mentor}: Clear: 740 days ago: 10 days ago<br>Criminal check – {mentor}: Clear: today: in 730 days"]:::clicks
T_10_0 -->|"next"| T_10_0
end
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8_0
T_8_0 --> T_9
T_9 --> T_10_0
T_10_0 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11[("And I create a new Background Check:<br>Check: References check (renewed) – {mentor}<br>Application: {mentor} application<br>Check type: References<br>Requested: today<br>Result: Pending")]:::setup
T_12["And I edit the Background Check #quot;References check (renewed) – {mentor}#quot;:<br>Result: Clear<br>Cleared on: today<br>Expires: in 730 days"]:::clicks
T_13["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Trained<br>Trained on: tomorrow"]:::clicks
T_14["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Approved<br>Cleared until: in 600 days"]:::clicks
T_15(["Then the record shows:<br>Stage: Approved"]):::chk
T_16{{"When I log in as the program manager"}}:::login
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17>"And I open the #quot;Mentor pipeline by stage#quot; view"]:::go
T_18(["Then the view lists #quot;{mentor} application#quot; under #quot;Approved#quot;"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_10 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A failed <check> check declines the application (↻ for each check in 'Criminal', 'Driving', 'References')

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {mentor}")]:::setup
T_1[/"When I fill in the #quot;Mentor application#quot; form as a…"/]:::form
T_2{{"And I log in as the recruitment coordinator"}}:::login
T_3[("And I create a new Volunteer, {mentor}")]:::setup
T_4[("And I create a new Mentor Application:<br>Application: {mentor} application<br>Mentor: {mentor}<br>Applied: today<br>Stage: Applied<br>Interests: Art, Music<br>Availability: Saturday mornings")]:::setup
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
T_5(["Then the record shows:<br>Stage: Applied"]):::chk
T_6[/"When I choose the status #quot;Applied#quot; for the #quot;Mentor…"/]:::form
T_7["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Interviewed<br>Interviewed on: today"]:::clicks
subgraph T_8["↻ for every one of these"]
direction LR
T_8_0[("And I create a new Background Check for every one of these:<br>Check: Application: Check type: Requested: Result<br>Criminal check – {mentor}: {mentor} application: Criminal: today: Pending<br>Driving check – {mentor}: {mentor} application: Driving: today: Pending<br>References check – {mentor}: {mentor} application: References: today: Pending")]:::setup
T_8_0 -->|"next"| T_8_0
end
T_9["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Background check"]:::clicks
T_10["When I edit the Background Check #quot;<check> check – {mentor}#quot;:<br>Result: Failed"]:::clicks
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8_0
T_8_0 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Declined"]:::clicks
T_12{{"And I log in as the program manager"}}:::login
T_13>"And I open the #quot;Mentor pipeline by stage#quot; view"]:::go
T_14(["Then the view lists #quot;{mentor} application#quot; under #quot;Declined#quot;"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### An applicant stops answering, and is declined

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {mentor}")]:::setup
T_1[/"When I fill in the #quot;Mentor application#quot; form as a…"/]:::form
T_2{{"And I log in as the recruitment coordinator"}}:::login
T_3[("And I create a new Volunteer, {mentor}")]:::setup
T_4[("And I create a new Mentor Application:<br>Application: {mentor} application<br>Mentor: {mentor}<br>Applied: today<br>Stage: Applied<br>Interests: Art, Music<br>Availability: Saturday mornings")]:::setup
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
T_5(["Then the record shows:<br>Stage: Applied"]):::chk
T_6[/"When I choose the status #quot;Applied#quot; for the #quot;Mentor…"/]:::form
T_7["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Interviewed<br>Interviewed on: today"]:::clicks
subgraph T_8["↻ for every one of these"]
direction LR
T_8_0[("And I create a new Background Check for every one of these:<br>Check: Application: Check type: Requested: Result<br>Criminal check – {mentor}: {mentor} application: Criminal: today: Pending<br>Driving check – {mentor}: {mentor} application: Driving: today: Pending<br>References check – {mentor}: {mentor} application: References: today: Pending")]:::setup
T_8_0 -->|"next"| T_8_0
end
T_9["And I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Background check"]:::clicks
T_10["When I edit the Mentor Application #quot;{mentor} application#quot;:<br>Stage: Declined"]:::clicks
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7
T_7 --> T_8_0
T_8_0 --> T_9
T_9 --> T_10
T_10 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11{{"And I log in as the program manager"}}:::login
T_12>"And I open the #quot;Mentor pipeline by stage#quot; view"]:::go
T_13(["Then the view lists #quot;{mentor} application#quot; under #quot;Declined#quot;"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A month of check-ins, with a safety concern

### The mentor reports online, and the guardian raises a concern on a call

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[("And a new match of {youth} with #quot;Rosa Delgado#quot;, run by Jamal Reed for 200 days")]:::setup
T_2[/"When I fill in the #quot;Monthly mentor report#quot; form as…"/]:::form
T_3{{"And I log in as Jamal Reed"}}:::login
T_4>"And I open the #quot;Matches with no check-in this month#quot; view"]:::go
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
T_5(["Then the view lists #quot;{match}#quot;"]):::chk
T_6>"When I open the #quot;Active matches#quot; view"]:::go
T_7(["Then the view lists #quot;{match}#quot;"]):::chk
T_8["When I add a check-in to the match #quot;{match}#quot;:<br>Date: today<br>Spoke with: Mentor<br>Meetings this month: 3<br>Hours: 7"]:::clicks
T_9[/"And I choose the status #quot;Logged#quot; for the #quot;Monthly…"/]:::form
T_10>"And I open the #quot;Matches with no check-in this month#quot; view"]:::go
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
T_11(["Then the view doesn't list #quot;{match}#quot;"]):::chk
T_12["When I add a check-in to the match #quot;{match}#quot;:<br>Date: today<br>Spoke with: Guardian<br>Meetings this month: 0<br>Hours: 0<br>Safety concern: The mentor has been texting late at night ({n})"]:::clicks
T_13{{"And I log in as the program manager"}}:::login
T_14(["Then I see #quot;The mentor has been texting late at night ({n})#quot;"]):::chk
T_15>"When I open the #quot;Check-ins flagged with a safety concern#quot; view"]:::go
T_16(["Then the view lists #quot;The mentor has been texting late at night ({n})#quot;"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17["When I edit the Match #quot;{match}#quot;:<br>Status: On hold"]:::clicks
T_18[("And I create a new Task:<br>Subject: Safety follow-up: {match}<br>Status: Open<br>Priority: High<br>Due Date: in 2 days<br>Notes: The mentor has been texting late at night ({n})")]:::setup
T_19(["Then the Match #quot;{match}#quot; shows:<br>Status: On hold"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_19
T_19 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### The concern comes in the online report, and another specialist's match stays closed to Ana

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[("And a new person, {neighbor}")]:::setup
T_2[("And a new match of {neighbor} with #quot;Wei Zhang#quot;, run by Jamal Reed for 60 days")]:::setup
T_3["And I note that match as {theirs}"]:::clicks
T_4[("And a new match of {youth} with #quot;Rosa Delgado#quot;, run by Ana Souza for 10 days")]:::setup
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
T_5[/"When I fill in the #quot;Monthly mentor report#quot; form as…"/]:::form
T_6{{"And I log in as Ana Souza"}}:::login
T_7>"And I open the #quot;Matches with no check-in this month#quot; view"]:::go
T_8(["Then the view doesn't list #quot;{match}#quot;"]):::chk
T_9["When I add a check-in to the match #quot;{match}#quot;:<br>Date: today<br>Spoke with: Mentor<br>Meetings this month: 2<br>Hours: 5<br>Safety concern: They were left alone at home for days ({n})"]:::clicks
T_10[/"And I choose the status #quot;Logged#quot; for the #quot;Monthly…"/]:::form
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
T_11(["Then I can't find or open the Match #quot;{theirs}#quot;"]):::chk
T_12{{"When I log in as the program manager"}}:::login
T_13(["Then I see #quot;They were left alone at home for days ({n})#quot;"]):::chk
T_14>"When I open the #quot;Check-ins flagged with a safety concern#quot; view"]:::go
T_15(["Then the view lists #quot;They were left alone at home for days ({n})#quot;"]):::chk
T_16["When I edit the Match #quot;{match}#quot;:<br>Status: On hold"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17[("And I create a new Task:<br>Subject: Safety follow-up: {match}<br>Status: Open<br>Priority: High<br>Due Date: in 2 days<br>Notes: They were left alone at home for days ({n})")]:::setup
T_18(["Then the Match #quot;{match}#quot; shows:<br>Status: On hold"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## An administrator adds a language of their own

### Swahili is added, translated and read

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2>"When I open the languages"]:::go
T_3(["Then English is complete, and can't be switched off"]):::chk
T_4(["And #quot;Spanish#quot; isn't offered yet"]):::chk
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
T_5["When I add the language Arabic, which reads right to left"]:::clicks
T_6(["Then I'm told it reads #quot;right to left#quot;"]):::chk
T_7[["When I remove Arabic, and add Swahili"]]:::save
T_8(["Then #quot;Swahili#quot; has 0 words written, of more than 100"]):::chk
T_9["When I go to write the words for #quot;Swahili#quot;"]:::clicks
T_10[/"And I enter #quot;Watu#quot; for #quot;People#quot;, and mark it check…"/]:::form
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
T_11(["Then leaving #quot;{title}#quot; out of #quot;Unpin {title}#quot; is pointed out"]):::chk
T_12[/"When I fill in #quot;Nyumbani#quot; for #quot;Home#quot; in the export…"/]:::form
T_13(["Then I'm told 1 word was read and 1 row was skipped"]):::chk
T_14[["When I save the words"]]:::save
T_15>"And I open the languages and let people choose #quot;Swahili#quot;"]:::go
T_16(["Then #quot;Swahili#quot; has 2 words written, of more than 100"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17{{"When I log in as the recruitment coordinator"}}:::login
T_18>"And I open the address #quot;/account#quot;"]:::go
T_19(["Then the browser has fetched the words 0 times"]):::chk
T_20[/"When I choose the language #quot;Swahili#quot; on my account"/]:::form
T_21(["Then the menu says #quot;Nyumbani#quot;"]):::chk
T_22>"When I open the address #quot;/o/person#quot;"]:::go
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then I see the heading #quot;Watu#quot;"]):::chk
T_24>"When I open the address #quot;/account#quot;"]:::go
T_25(["Then the menu says #quot;Nyumbani#quot;"]):::chk
T_26(["And the browser has fetched the words 1 time"]):::chk
T_27[/"When I choose the organization's language on my ac…"/]:::form
T_28(["Then the menu says #quot;Home#quot;"]):::chk
T_turn4(("↴")):::turn
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_28
T_28 --> T_turn4
end
subgraph T_r5[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4 ~~~ T_r5
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T_r5 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### Words can't be changed while they are being saved

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2>"When I open the languages"]:::go
T_3["And I add the language Swahili"]:::clicks
T_4["And I go to write the words for #quot;Swahili#quot;"]:::clicks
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
T_5["And I type #quot;Ondoa {title}#quot; for #quot;Unpin {title}#quot;"]:::clicks
T_6[["And I save the words, and nothing can be changed until they are saved"]]:::save
T_7["And I type #quot;Bandua {title}#quot; for #quot;Unpin {title}#quot;"]:::clicks
T_8[["And I save the words"]]:::save
T_9>"And I open the translations of #quot;sw#quot; again"]:::go
T_10(["Then #quot;Unpin {title}#quot; is written as #quot;Bandua {title}#quot;"]):::chk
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
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A password that is too long is refused, with the reason

### The administrator is told why, and exactly 72 characters works

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1[/"When I fill in a new user, #quot;Robin Vale {n}#quot;, with…"/]:::form
T_2["And I click #quot;Create user#quot;"]:::clicks
T_3(["Then I'm told #quot;Password must be 72 characters or fewer#quot;"]):::chk
T_4(["And the new user's form keeps what I typed, and nobody was added"]):::chk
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
T_5[/"When I enter a password of 40 accented letters for…"/]:::form
T_6["And I click #quot;Create user#quot;"]:::clicks
T_7(["Then I'm told #quot;Password must be 72 characters or fewer#quot;"]):::chk
T_8(["And the new user's form keeps what I typed, and nobody was added"]):::chk
T_9[/"When I enter a password of 72 characters for the n…"/]:::form
T_10["And I click #quot;Create user#quot;"]:::clicks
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
T_11(["Then the Users page lists the new user, with no error"]):::chk
T_12[/"When I choose a password of 73 characters when I r…"/]:::form
T_13(["Then I'm told #quot;Password must be 72 characters or fewer#quot;"]):::chk
T_14["When I log out"]:::clicks
T_15(["Then the new user can sign in with all 72 characters"]):::chk
T_16{{"When I log in as the admin"}}:::login
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17["And I click the new user's account off"]:::clicks
T_18(["Then the new user's account is off"]):::chk
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A plugin's public pages

### An administrator puts a plugin's page on the web, makes it the front page, and takes it down

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow with the Grant Tracking plugin turned off")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2>"When I open the address #quot;/admin/plugins#quot;"]:::go
T_3["And I click #quot;Turn on#quot; for the plugin #quot;Grant Tracking#quot;"]:::clicks
subgraph T_4["↻ for every one of these"]
direction LR
T_4_0[("And I create a new Funder for every one of these:<br>Name<br>Harbor Foundation {n}")]:::setup
T_4_0 -->|"next"| T_4_0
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
T_5["And I turn on the page #quot;Our funders#quot; of the plugin #quot;Grant Tracking#quot; at #quot;/thank-you#quot;"]:::clicks
T_6["And I log out"]:::clicks
T_7["And I visit the public page #quot;/thank-you#quot;"]:::clicks
T_8(["Then the public page shows #quot;Thank you to our funders#quot; and #quot;Harbor Foundation {n}#quot;"]):::chk
T_9["When I visit the address #quot;/#quot;"]:::clicks
T_10(["Then I land on #quot;/login#quot;"]):::chk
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
T_11{{"When I log in as the admin"}}:::login
T_12["And I make the page #quot;Our funders#quot; of the plugin #quot;Grant Tracking#quot; the front page"]:::clicks
T_13["And I log out"]:::clicks
T_14["And I visit the public page #quot;/#quot;"]:::clicks
T_15(["Then the public page shows #quot;Thank you to our funders#quot; and #quot;Harbor Foundation {n}#quot;"]):::chk
T_16["When I follow the public page's link #quot;Sign in#quot;"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then I land on #quot;/login#quot;"]):::chk
T_18{{"When I log in as the admin"}}:::login
T_19["And I turn off the page #quot;Our funders#quot; of the plugin #quot;Grant Tracking#quot;"]:::clicks
T_20["And I log out"]:::clicks
T_21["And I visit the address #quot;/thank-you#quot;"]:::clicks
T_22(["Then I land on #quot;/login#quot;"]):::chk
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23["When I visit the address #quot;/#quot;"]:::clicks
T_24(["Then I land on #quot;/login#quot;"]):::chk
T_e((Pass)):::ends
T_23 --> T_24
T_24 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_4 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A plugin page's script can't read MissionFlow as the person who opens it

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow with the Grant Tracking plugin turned off")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2>"When I open the address #quot;/admin/plugins#quot;"]:::go
T_3["And I click #quot;Turn on#quot; for the plugin #quot;Grant Tracking#quot;"]:::clicks
T_4["And I turn on the page #quot;Grant news#quot; of the plugin #quot;Grant Tracking#quot; at #quot;/grant-news#quot;"]:::clicks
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
T_5["And I visit the public page #quot;/grant-news#quot;"]:::clicks
T_6(["Then the public page shows #quot;The script ran.#quot; and #quot;The app's data stayed out of reach.#quot;"]):::chk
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

## An administrator turns on a plugin, and staff use its screen

### Program staff use the plugin's screen, and it goes when the plugin does

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow with the Grant Tracking plugin turned off")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2>"When I open the address #quot;/admin/plugins#quot;"]:::go
T_3(["Then the plugin #quot;Grant Tracking#quot; is #quot;Off#quot;"]):::chk
T_4[/"When I search for plugin releases at #quot;https://127.…"/]:::form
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
T_5(["Then I'm told #quot;not on the public internet#quot;"]):::chk
T_6>"When I open the address #quot;/admin/plugins#quot;"]:::go
T_7["And I click #quot;Turn on#quot; for the plugin #quot;Grant Tracking#quot;"]:::clicks
T_8(["Then the plugin #quot;Grant Tracking#quot; is #quot;On#quot;"]):::chk
T_9[/"When I choose #quot;Program Staff#quot; to see the screen of…"/]:::form
T_10["And I edit the profile #quot;Program Staff#quot; to read and see all #quot;Funders#quot; and #quot;Grants#quot;"]:::clicks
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
subgraph T_11["↻ for every one of these"]
direction LR
T_11_0[("And I create a new Funder for every one of these:<br>Name<br>Harbor Foundation {n}<br>Another Fund {n}")]:::setup
T_11_0 -->|"next"| T_11_0
end
subgraph T_12["↻ for every one of these"]
direction LR
T_12_0[("And I create a new Grant for every one of these:<br>Name: Funder: Amount: Status: Report deadline<br>Mentoring grant 1: Harbor Foundation {n}: 12000: Awarded: in 60 days<br>Mentoring grant 2: Harbor Foundation {n}: 4500: Applied: in 60 days<br>Mentoring grant 3: Harbor Foundation {n}: 8000: Declined: in 60 days<br>Unrelated grant: Another Fund {n}: 100: Awarded: ")]:::setup
T_12_0 -->|"next"| T_12_0
end
T_13>"And I open the address #quot;/p/grants/overview#quot;"]:::go
T_14(["Then I see the heading #quot;Grants by funder#quot;"]):::chk
T_15(["And the plugin's screen counts #quot;4#quot; Grants and #quot;$12,100#quot; Awarded"]):::chk
T_16[/"When I choose the funder #quot;Harbor Foundation {n}#quot; o…"/]:::form
T_turn2(("↴")):::turn
T_11_0 --> T_12_0
T_12_0 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then the plugin's screen counts #quot;3#quot; Grants and #quot;$12,000#quot; Awarded"]):::chk
T_18(["And the plugin's screen lists 3 grants"]):::chk
T_19["When I click #quot;Clear#quot;"]:::clicks
T_20(["Then the plugin's screen counts #quot;4#quot; Grants and #quot;$12,100#quot; Awarded"]):::chk
T_21{{"When I log in as the program manager"}}:::login
T_22>"And I open the address #quot;/p/grants/overview#quot;"]:::go
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then I see the heading #quot;Grants by funder#quot;"]):::chk
T_24(["And the plugin's screen counts #quot;4#quot; Grants and #quot;$12,100#quot; Awarded"]):::chk
T_25{{"When I log in as Jamal Reed"}}:::login
T_26(["Then the address #quot;/p/grants/overview#quot; refuses me, without the heading #quot;Grants by funder#quot;"]):::chk
T_27{{"When I log in as the admin"}}:::login
T_28>"And I open the address #quot;/admin/plugins#quot;"]:::go
T_turn4(("↴")):::turn
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_28
T_28 --> T_turn4
end
subgraph T_r5[" "]
direction LR
T_29["And I click #quot;Turn off#quot; for the plugin #quot;Grant Tracking#quot;"]:::clicks
T_30(["Then the plugin #quot;Grant Tracking#quot; is #quot;Off#quot;"]):::chk
T_31(["And the address #quot;/p/grants/overview#quot; refuses me, without the heading #quot;Grants by funder#quot;"]):::chk
T_e((Pass)):::ends
T_29 --> T_30
T_30 --> T_31
T_31 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4 ~~~ T_r5
end
style T_11 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_12 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T_r5 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A plugin's screen shows its grants as a board, a calendar and a grid

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow with the Grant Tracking plugin turned off")]:::setup
T_1{{"And I am logged in as the admin"}}:::login
T_2>"When I open the address #quot;/admin/plugins#quot;"]:::go
T_3["And I click #quot;Turn on#quot; for the plugin #quot;Grant Tracking#quot;"]:::clicks
subgraph T_4["↻ for every one of these"]
direction LR
T_4_0[("And I create a new Grant for every one of these:<br>Name: Amount: Status: Report deadline<br>Pipeline grant A: 1000: Applied: today<br>Pipeline grant B: 2000: Applied: ")]:::setup
T_4_0 -->|"next"| T_4_0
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
T_5>"And I open the address #quot;/p/grants/pipeline#quot;"]:::go
T_6(["Then the card #quot;Pipeline grant A#quot; is in the #quot;Applied#quot; column"]):::chk
T_7(["And the calendar shows #quot;Pipeline grant A#quot; today"]):::chk
T_8["When I drag the card #quot;Pipeline grant A#quot; to #quot;Awarded#quot;"]:::clicks
T_9(["Then the card #quot;Pipeline grant A#quot; is in the #quot;Awarded#quot; column"]):::chk
T_10["When in the grid I set the #quot;Amount#quot; of #quot;Pipeline grant A#quot; to #quot;-5#quot;"]:::clicks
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
T_11["And in the grid I set the #quot;Amount#quot; of #quot;Pipeline grant B#quot; to #quot;2500#quot;"]:::clicks
T_12[["And I save all the changes on the screen"]]:::save
T_13(["Then the grid row #quot;Pipeline grant A#quot; is highlighted with #quot;An amount can't be below zero#quot;"]):::chk
T_14(["And the grid row #quot;Pipeline grant B#quot; is saved"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_4 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Staff record who a young person's family and contacts are

### A guardian added on a young person's page shows on both pages

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[("And a new relative of {youth}'s, {guardian}")]:::setup
T_2{{"And I am logged in as the program manager"}}:::login
T_3[("When I create a new Program Participant, {youth}")]:::setup
T_4[("And I create a new Supporter, {guardian}")]:::setup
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
T_5["And I add {guardian} as {youth}'s #quot;Guardian#quot;:<br>Start Date: 300 days ago<br>Notes: Signs the consent forms"]:::clicks
T_6(["Then {youth}'s relationships read:<br>Related Person: Relationship: Active: Start Date<br>{guardian}: Guardian: Yes: 300 days ago"]):::chk
T_7(["And {guardian}'s relationships read:<br>Related Person: Relationship: Active: Start Date<br>{youth}: Ward: Yes: 300 days ago"]):::chk
T_8(["And {guardian}'s relationship to {youth} leads to its other side, which can't be changed by hand"]):::chk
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

### Ending or changing a relationship on one side changes the other

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[("And a new relative of {youth}'s, {aunt}")]:::setup
T_2{{"And I am logged in as the program manager"}}:::login
T_3[("When I create a new Program Participant, {youth}")]:::setup
T_4[("And I create a new Supporter, {aunt}")]:::setup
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
T_5["And I add {aunt} as {youth}'s #quot;Emergency contact#quot;"]:::clicks
T_6["And I add {aunt} as {youth}'s #quot;Parent's sibling#quot;"]:::clicks
T_7(["Then {aunt}'s relationships read:<br>Related Person: Relationship: Active<br>{youth}: Emergency contact for: Yes<br>{youth}: Sibling's child: Yes"]):::chk
T_8["When I edit {aunt}'s #quot;Emergency contact for#quot; relationship to {youth}:<br>Relationship: Authorized pickup for<br>End Date: today"]:::clicks
T_9(["Then {youth}'s relationships read:<br>Related Person: Relationship: Active<br>{aunt}: Authorized pickup: No<br>{aunt}: Parent's sibling: Yes"]):::chk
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

### Deleting either side, or a person, removes both sides

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[("And a new person, {mentor}")]:::setup
T_2[("And a new person, {coach}")]:::setup
T_3{{"And I am logged in as the program manager"}}:::login
T_4[("When I create a new Program Participant, {youth}")]:::setup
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
T_5[("And I create a new Volunteer, {mentor}")]:::setup
T_6[("And I create a new Volunteer, {coach}")]:::setup
T_7["And I add {mentor} as {youth}'s #quot;Mentor#quot;"]:::clicks
T_8["And I add {coach} as {youth}'s #quot;Caregiver#quot;"]:::clicks
T_9["And I delete {mentor}'s relationship to {youth}"]:::clicks
T_10(["Then {mentor} has no relationships"]):::chk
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
T_11(["And {youth}'s relationships read:<br>Related Person: Relationship<br>{coach}: Caregiver"]):::chk
T_12{{"When I log in as the admin"}}:::login
T_13[["And I remove the Person #quot;{coach}#quot;"]]:::save
T_14(["Then {youth} has no relationships"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A person can't be related to themselves, or have the same relationship twice

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[("And a new relative of {youth}'s, {sister}")]:::setup
T_2{{"And I am logged in as the program manager"}}:::login
T_3[("When I create a new Program Participant, {youth}")]:::setup
T_4[("And I create a new Program Participant, {sister}")]:::setup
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
T_5(["Then MissionFlow refuses {youth} as {youth}'s #quot;Sibling#quot;, saying #quot;A person cannot be related to themselves#quot;"]):::chk
T_6["When I add {sister} as {youth}'s #quot;Sibling#quot;"]:::clicks
T_7(["Then MissionFlow refuses {sister} as {youth}'s #quot;Sibling#quot;, saying #quot;These two people already have this relationship#quot;"]):::chk
T_8(["And MissionFlow refuses {youth} as {sister}'s #quot;Sibling#quot;, saying #quot;These two people already have this relationship#quot;"]):::chk
T_9(["And MissionFlow refuses {sister} as {youth}'s #quot;Friend#quot;, saying #quot;End date cannot be before the start date#quot;:<br>Start Date: today<br>End Date: 3 days ago"]):::chk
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

### Match support can read relationships but not add them

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new person, {youth}")]:::setup
T_1[("And a new relative of {youth}'s, {guardian}")]:::setup
T_2{{"And I am logged in as the program manager"}}:::login
T_3[("When I create a new Program Participant, {youth}")]:::setup
T_4[("And I create a new Supporter, {guardian}")]:::setup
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
T_5["And I add {guardian} as {youth}'s #quot;Guardian#quot;"]:::clicks
T_6{{"And I log in as Jamal Reed"}}:::login
T_7(["Then {youth}'s relationships read:<br>Related Person: Relationship<br>{guardian}: Guardian"]):::chk
T_8(["And I can't start a relationship from {youth}'s page"]):::chk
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

### A roll-up counts a person's guardians while they last

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1[("And a new person, {youth}")]:::setup
T_2[("And a new relative of {youth}'s, {mother}")]:::setup
T_3[("And a new relative of {youth}'s, {father}")]:::setup
T_4{{"And I am logged in as the admin"}}:::login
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
T_5["When I add a roll-up #quot;Guardians#quot; to Person, counting their active #quot;guardian#quot; relationships"]:::clicks
T_6[("And I create a new Program Participant, {youth}")]:::setup
T_7[("And I create a new Supporter, {mother}")]:::setup
T_8[("And I create a new Supporter, {father}")]:::setup
T_9["And I add {mother} as {youth}'s #quot;Guardian#quot;"]:::clicks
T_10["And I add {father} as {youth}'s #quot;Guardian#quot;"]:::clicks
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
T_11(["Then the Person #quot;{youth}#quot; shows:<br>Guardians: 2"]):::chk
T_12(["And the Person #quot;{mother}#quot; shows:<br>Guardians: 0"]):::chk
T_13["When I edit {youth}'s relationship to {father}:<br>End Date: today"]:::clicks
T_14(["Then the Person #quot;{youth}#quot; shows:<br>Guardians: 1"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### An administrator adds a relationship type, which needs its reverse

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1[("And a new person, {youth}")]:::setup
T_2[("And a new person, {sponsor}")]:::setup
T_3{{"And I am logged in as the admin"}}:::login
T_4(["Then MissionFlow refuses the relationship #quot;Pen Pal {n}#quot; with no reverse, saying #quot;needs a reverse#quot;"]):::chk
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
T_5["When I add the relationship #quot;Godparent {n}#quot;, whose reverse is #quot;Godchild {n}#quot;, and save"]:::clicks
T_6[("And I create a new Program Participant, {youth}")]:::setup
T_7[("And I create a new Supporter, {sponsor}")]:::setup
T_8["And I add {sponsor} as {youth}'s #quot;Godparent {n}#quot;"]:::clicks
T_9(["Then {sponsor}'s relationships read:<br>Related Person: Relationship<br>{youth}: Godchild {n}"]):::chk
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

### An import with both halves of a pair makes one pair

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow just for this test")]:::setup
T_1[("And a new person with a surname no one else has, {youth}")]:::setup
T_2[("And a new person with a surname no one else has, {guardian}")]:::setup
T_3{{"And I am logged in as the admin"}}:::login
T_4[("When I create a new Program Participant, {youth}")]:::setup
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
T_5[("And I create a new Supporter, {guardian}")]:::setup
T_6[/"And I choose the file #quot;relationships-{n}.csv#quot; to i…"/]:::form
T_7["And I click #quot;Import#quot;"]:::clicks
T_8(["Then the import says #quot;1 created#quot; and #quot;1 updated#quot;"]):::chk
T_9(["And {youth}'s relationships read:<br>Related Person: Relationship: Start Date<br>{guardian}: Guardian: 300 days ago"]):::chk
T_10(["And {guardian}'s relationships read:<br>Related Person: Relationship: Start Date<br>{youth}: Ward: 300 days ago"]):::chk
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
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## Setting up the mentoring program

### An administrator builds the mentoring program, and staff enter its first day

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
subgraph T_1["↻ for every object in the model"]
direction LR
T_1_0[("When I create a new object for every object in the model")]:::setup
T_1_0 -->|"next"| T_1_0
end
subgraph T_2["↻ for every profile in the model"]
direction LR
T_2_0[("And I create a new profile for every profile in the model")]:::setup
T_2_0 -->|"next"| T_2_0
end
subgraph T_3["↻ for every person on staff"]
direction LR
T_3_0[("And I create a new user for every person on staff")]:::setup
T_3_0 -->|"next"| T_3_0
end
subgraph T_4["↻ for every group in the model"]
direction LR
T_4_0[("And I create a new user group for every group in the model")]:::setup
T_4_0 -->|"next"| T_4_0
end
T_turn0(("↴")):::turn
T_s --> T_0
T_0 --> T_1_0
T_1_0 --> T_2_0
T_2_0 --> T_3_0
T_3_0 --> T_4_0
T_4_0 --> T_turn0
end
subgraph T_r1[" "]
direction LR
subgraph T_5["↻ for every rule in the model"]
direction LR
T_5_0["And I add an access rule for every rule in the model"]:::clicks
T_5_0 -->|"next"| T_5_0
end
subgraph T_6["↻ for every account in the model"]
direction LR
T_6_0[("And I create a new email account for every account in the model")]:::setup
T_6_0 -->|"next"| T_6_0
end
subgraph T_7["↻ for every view in the model"]
direction LR
T_7_0[("And I create a new view for every view in the model")]:::setup
T_7_0 -->|"next"| T_7_0
end
subgraph T_8["↻ for every dashboard in the model"]
direction LR
T_8_0[("And I create a new dashboard for every dashboard in the model")]:::setup
T_8_0 -->|"next"| T_8_0
end
subgraph T_9["↻ for every public form in the model"]
direction LR
T_9_0[("And I create a new form for every public form in the model")]:::setup
T_9_0 -->|"next"| T_9_0
end
subgraph T_10["↻ for every home page in the model"]
direction LR
T_10_0[("And I create a new home page for every home page in the model")]:::setup
T_10_0 -->|"next"| T_10_0
end
T_turn1(("↴")):::turn
T_5_0 --> T_6_0
T_6_0 --> T_7_0
T_7_0 --> T_8_0
T_8_0 --> T_9_0
T_9_0 --> T_10_0
T_10_0 --> T_turn1
end
subgraph T_r2[" "]
direction LR
subgraph T_11["↻ for every sidebar in the model"]
direction LR
T_11_0[("And I create a new sidebar for every sidebar in the model")]:::setup
T_11_0 -->|"next"| T_11_0
end
T_12[/"And I enter the partner schools"/]:::form
T_13{{"When I log in as the recruitment coordinator"}}:::login
T_14[/"And I enter the mentors cleared before MissionFlow"/]:::form
T_15{{"When I log in as the program manager"}}:::login
T_16[/"And I enter the waiting youth and the two matches…"/]:::form
T_turn2(("↴")):::turn
T_11_0 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17{{"When I log in as the admin"}}:::login
T_18["And I hand the running matches to their specialists"]:::clicks
subgraph T_19["↻ for every person on staff signs in to their own home page and sidebar"]
direction LR
T_19_0(["Then every person on staff signs in to their own home page and sidebar"]):::chk
T_19_0 -->|"next"| T_19_0
end
T_20[["When I save this as the starting point for the other tests"]]:::save
T_e((Pass)):::ends
T_17 --> T_18
T_18 --> T_19_0
T_19_0 --> T_20
T_20 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3
end
style T_1 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_2 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_3 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_4 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_5 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_6 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_8 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_9 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_10 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_11 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_19 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## A password someone else gives you is only for a while

### A new user is told their password is temporary, and replaces it

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1(["Then I'm not told my password is temporary"]):::chk
T_2[/"When I fill in a new user, #quot;Sam Ortiz {n}#quot;, with a…"/]:::form
T_3["And I click #quot;Create user#quot;"]:::clicks
T_4(["Then the Users page lists the new user, with no error"]):::chk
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
T_5["When I log out"]:::clicks
T_6["And I sign in as the new user with the password I was given"]:::clicks
subgraph T_7["↻ for each screen I open"]
direction LR
T_7_0(["Then I'm told my password is temporary, on each screen I open"]):::chk
T_7_0 -->|"next"| T_7_0
end
T_8["When I change my password to the one I was given"]:::clicks
T_9(["Then I'm told #quot;Choose a password that's different from the temporary one#quot;"]):::chk
subgraph T_10["↻ for each screen I open"]
direction LR
T_10_0(["And I'm told my password is temporary, on each screen I open"]):::chk
T_10_0 -->|"next"| T_10_0
end
T_turn1(("↴")):::turn
T_5 --> T_6
T_6 --> T_7_0
T_7_0 --> T_8
T_8 --> T_9
T_9 --> T_10_0
T_10_0 --> T_turn1
end
subgraph T_r2[" "]
direction LR
T_11["When I change my password to one of my own"]:::clicks
T_12(["Then I'm not told my password is temporary"]):::chk
T_13["When I log out"]:::clicks
T_14["And I sign in as the new user with the password of my own"]:::clicks
T_15(["Then I'm not told my password is temporary"]):::chk
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_7 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_10 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### A password an administrator resets is temporary too

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0{{"Given I am logged in as the admin"}}:::login
T_1[/"When I fill in a new user, #quot;Lee Park {n}#quot;, with a…"/]:::form
T_2["And I click #quot;Create user#quot;"]:::clicks
T_3(["Then the Users page lists the new user, with no error"]):::chk
T_4["When I log out"]:::clicks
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
T_5["And I sign in as the new user with the password I was given"]:::clicks
T_6["And I change my password to one of my own"]:::clicks
T_7(["Then I'm not told my password is temporary"]):::chk
T_8["When I log out"]:::clicks
T_9{{"And I log in as the admin"}}:::login
T_10["And I reset the new user's password to one of 24 characters"]:::clicks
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
T_11["And I log out"]:::clicks
T_12["And I sign in as the new user with the reset password of 24 characters"]:::clicks
subgraph T_13["↻ for each screen I open"]
direction LR
T_13_0(["Then I'm told my password is temporary, on each screen I open"]):::chk
T_13_0 -->|"next"| T_13_0
end
T_e((Pass)):::ends
T_11 --> T_12
T_12 --> T_13_0
T_13_0 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2
end
style T_13 fill:#FFF8E6,stroke:#BA7517,stroke-dasharray:5 4,color:#633806
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

## An administrator updates a plugin whose new release clashes with their field

### The plugin's own fields are locked, and the administrator's can be renamed and deleted

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow whose plugins are released on this machine")]:::setup
T_1[("And a new release of the plugin Grant Tracking, #quot;v1.0.0#quot;, whose grants also have:<br>API name: Label: Type<br>application: Application: number<br>fax: Fax: text")]:::setup
T_2{{"And I am logged in as the admin"}}:::login
T_3>"When I open the address #quot;/admin/plugins#quot;"]:::go
T_4[/"And I search for plugin releases at #quot;example.org/g…"/]:::form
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
T_5["And I click #quot;Check what it adds#quot;"]:::clicks
T_6(["Then the preview names the plugin #quot;Grant Tracking#quot;"]):::chk
T_7["When I click #quot;Install#quot;"]:::clicks
T_8(["Then the plugin #quot;Grant Tracking#quot; is at #quot;v1.0.0#quot;"]):::chk
T_9["When I add these fields to the object #quot;Grant#quot;:<br>Label: Type<br>Stage: text<br>Contact: text"]:::clicks
T_10[("And I create a new Grant:<br>Name: After-school grant<br>Amount: 5000<br>Application: {n}<br>Fax: 555-0100<br>Stage: Waiting on budget<br>Contact: Robin")]:::setup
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
T_11>"When I open the address #quot;/admin/objects/grants__grant#quot;"]:::go
T_12(["Then the object is locked, as part of the plugin #quot;Grant Tracking#quot;"]):::chk
T_13(["And the field #quot;amount#quot; is locked, as part of the plugin #quot;Grant Tracking#quot;"]):::chk
T_14["When I click #quot;Rename#quot; for the field #quot;contact#quot;"]:::clicks
T_15[/"And I enter the new API name #quot;funderContact#quot;"/]:::form
T_16["And I click #quot;Rename field#quot;"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17(["Then I see #quot;Renamed contact to funderContact#quot;"]):::chk
T_18(["And the field #quot;funderContact#quot; can be edited"]):::chk
T_19[["When I remove the field #quot;stage#quot;, and confirm that #quot;Stage#quot; loses its values"]]:::save
T_20>"And I open the Grant #quot;After-school grant#quot;"]:::go
T_21(["Then the record shows:<br>Contact: Robin"]):::chk
T_22(["And I don't see #quot;Waiting on budget#quot;"]):::chk
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### Their field is renamed out of the way, and keeps its values through the update

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow whose plugins are released on this machine")]:::setup
T_1[("And a new release of the plugin Grant Tracking, #quot;v1.0.0#quot;, whose grants also have:<br>API name: Label: Type<br>application: Application: number<br>fax: Fax: text")]:::setup
T_2{{"And I am logged in as the admin"}}:::login
T_3>"When I open the address #quot;/admin/plugins#quot;"]:::go
T_4[/"And I search for plugin releases at #quot;example.org/g…"/]:::form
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
T_5["And I click #quot;Check what it adds#quot;"]:::clicks
T_6(["Then the preview names the plugin #quot;Grant Tracking#quot;"]):::chk
T_7["When I click #quot;Install#quot;"]:::clicks
T_8(["Then the plugin #quot;Grant Tracking#quot; is at #quot;v1.0.0#quot;"]):::chk
T_9["When I add these fields to the object #quot;Grant#quot;:<br>Label: Type<br>Stage: text<br>Contact: text"]:::clicks
T_10[("And I create a new Grant:<br>Name: After-school grant<br>Amount: 5000<br>Application: {n}<br>Fax: 555-0100<br>Stage: Waiting on budget<br>Contact: Robin")]:::setup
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
T_11[("When a new release of the plugin Grant Tracking, #quot;v2.0.0#quot;, whose grants also have:<br>API name: Label: Type<br>application: Application: text<br>stage: Review stage: text")]:::setup
T_12>"And I open the address #quot;/admin/plugins#quot;"]:::go
T_13["And I click #quot;Check for updates#quot;"]:::clicks
T_14(["Then the plugin #quot;Grant Tracking#quot; is at #quot;v2.0.0 is available#quot;"]):::chk
T_15(["And it can't be updated yet: #quot;The update adds a field named stage to Grants, and your field Stage already has that name.#quot;"]):::chk
T_16["When I click #quot;Rename your field#quot;"]:::clicks
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17[/"And I enter the new API name #quot;ourStage#quot;"/]:::form
T_18["And I click #quot;Rename field#quot;"]:::clicks
T_19(["Then nothing is in the way of the update"]):::chk
T_20["When I click #quot;Update#quot; for the plugin #quot;Grant Tracking#quot;"]:::clicks
T_21(["Then the update says what it changes:<br>Adds the field Review stage to Grants<br>Changes Application on Grants from Number to Text, converting its values<br>Deletes the field Fax from Grants, and its values in every record, for good"]):::chk
T_22["When I click #quot;Update to v2.0.0#quot;"]:::clicks
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then I see #quot;Updated Grant Tracking to v2.0.0#quot;"]):::chk
T_24(["And the plugin #quot;Grant Tracking#quot; is at #quot;v2.0.0#quot;"]):::chk
T_25(["And the plugin #quot;Grant Tracking#quot; is #quot;On#quot;"]):::chk
T_26>"When I open the Grant #quot;After-school grant#quot;"]:::go
T_27(["Then the record shows:<br>Application: {n}<br>Stage: Waiting on budget<br>Contact: Robin"]):::chk
T_28(["And I don't see #quot;555-0100#quot;"]):::chk
T_turn4(("↴")):::turn
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_28
T_28 --> T_turn4
end
subgraph T_r5[" "]
direction LR
T_29>"When I open the address #quot;/admin/objects/grants__grant#quot;"]:::go
T_30(["Then the field #quot;stage#quot; is locked, as part of the plugin #quot;Grant Tracking#quot;"]):::chk
T_31(["And the field #quot;ourStage#quot; can be edited"]):::chk
T_e((Pass)):::ends
T_29 --> T_30
T_30 --> T_31
T_31 --> T_e
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4 ~~~ T_r5
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T_r5 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```

### Their field is deleted to make way, and the rest of the grant is kept

```mermaid
%%{init: {"theme": "default"}}%%
flowchart TB
classDef login fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A
classDef setup fill:#FAEEDA,stroke:#854F0B,color:#633806
classDef go fill:#E6F1FB,stroke:#185FA5,color:#0C447C
classDef clicks fill:#EEEDFE,stroke:#534AB7,color:#3C3489
classDef form fill:#FBEAF0,stroke:#993556,color:#72243E
classDef save fill:#FCEBEB,stroke:#A32D2D,color:#791F1F
classDef chk fill:#E1F5EE,stroke:#0F6E56,color:#085041
classDef ends fill:#FFFFFF,stroke:#534AB7,color:#333333
classDef turn fill:#FFFFFF,stroke:#C8C8C8,font-size:30px,font-weight:bold,color:#333333,-webkit-text-stroke:1.5px #333333
subgraph T[" "]
direction TB
subgraph T_r0[" "]
direction LR
T_s((Start)):::ends
T_0[("Given a new copy of MissionFlow whose plugins are released on this machine")]:::setup
T_1[("And a new release of the plugin Grant Tracking, #quot;v1.0.0#quot;, whose grants also have:<br>API name: Label: Type<br>application: Application: number<br>fax: Fax: text")]:::setup
T_2{{"And I am logged in as the admin"}}:::login
T_3>"When I open the address #quot;/admin/plugins#quot;"]:::go
T_4[/"And I search for plugin releases at #quot;example.org/g…"/]:::form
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
T_5["And I click #quot;Check what it adds#quot;"]:::clicks
T_6(["Then the preview names the plugin #quot;Grant Tracking#quot;"]):::chk
T_7["When I click #quot;Install#quot;"]:::clicks
T_8(["Then the plugin #quot;Grant Tracking#quot; is at #quot;v1.0.0#quot;"]):::chk
T_9["When I add these fields to the object #quot;Grant#quot;:<br>Label: Type<br>Stage: text<br>Contact: text"]:::clicks
T_10[("And I create a new Grant:<br>Name: After-school grant<br>Amount: 5000<br>Application: {n}<br>Fax: 555-0100<br>Stage: Waiting on budget<br>Contact: Robin")]:::setup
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
T_11[("When a new release of the plugin Grant Tracking, #quot;v2.0.0#quot;, whose grants also have:<br>API name: Label: Type<br>application: Application: text<br>stage: Review stage: text")]:::setup
T_12>"And I open the address #quot;/admin/plugins#quot;"]:::go
T_13["And I click #quot;Check for updates#quot;"]:::clicks
T_14(["Then the plugin #quot;Grant Tracking#quot; is at #quot;v2.0.0 is available#quot;"]):::chk
T_15["When I click #quot;Delete your field#quot;"]:::clicks
T_16(["Then I see #quot;Delete Stage and its values from every record in Grants? This can’t be undone, and it could lock the database until it finishes.#quot;"]):::chk
T_turn2(("↴")):::turn
T_11 --> T_12
T_12 --> T_13
T_13 --> T_14
T_14 --> T_15
T_15 --> T_16
T_16 --> T_turn2
end
subgraph T_r3[" "]
direction LR
T_17["When I click #quot;Delete for good#quot;"]:::clicks
T_18(["Then nothing is in the way of the update"]):::chk
T_19["When I click #quot;Update#quot; for the plugin #quot;Grant Tracking#quot;"]:::clicks
T_20["And I click #quot;Update to v2.0.0#quot;"]:::clicks
T_21(["Then I see #quot;Updated Grant Tracking to v2.0.0#quot;"]):::chk
T_22>"When I open the Grant #quot;After-school grant#quot;"]:::go
T_turn3(("↴")):::turn
T_17 --> T_18
T_18 --> T_19
T_19 --> T_20
T_20 --> T_21
T_21 --> T_22
T_22 --> T_turn3
end
subgraph T_r4[" "]
direction LR
T_23(["Then the record shows:<br>Application: {n}<br>Contact: Robin"]):::chk
T_24(["And I don't see #quot;Waiting on budget#quot;"]):::chk
T_25(["And I don't see #quot;555-0100#quot;"]):::chk
T_26>"When I open the address #quot;/admin/objects/grants__grant#quot;"]:::go
T_27(["Then the field #quot;stage#quot; is locked, as part of the plugin #quot;Grant Tracking#quot;"]):::chk
T_28(["And the field #quot;contact#quot; can be edited"]):::chk
T_turn4(("↴")):::turn
T_23 --> T_24
T_24 --> T_25
T_25 --> T_26
T_26 --> T_27
T_27 --> T_28
T_28 --> T_turn4
end
subgraph T_r5[" "]
direction LR
T_e((Pass)):::ends
end
T_r0 ~~~ T_r1 ~~~ T_r2 ~~~ T_r3 ~~~ T_r4 ~~~ T_r5
end
style T_r0 fill:none,stroke:none
style T_r1 fill:none,stroke:none
style T_r2 fill:none,stroke:none
style T_r3 fill:none,stroke:none
style T_r4 fill:none,stroke:none
style T_r5 fill:none,stroke:none
style T fill:#F1F1EF,stroke:#C8C8C8,color:#333333
linkStyle default stroke:#555555,color:#333333
```
