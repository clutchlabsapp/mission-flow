Feature: A match keeps its own history
  Each change to a match is kept with what it was, what it became, and who
  made it.

  Scenario: A match is made, handed over, checked in on and closed
    Given a new person, {youth}
    And I am logged in as the program manager
    And a new youth who likes "Cooking", {youth}, waiting for 30 days
    When I create a new Match:
      | Match              | Rosa Delgado & {youth}   |
      | Youth              | {youth}                  |
      | Mentor application | Rosa Delgado application |
      | Mentor             | Rosa Delgado             |
      | Start date         | today                    |
      | Status             | Active                   |
    And I edit the Youth Profile "{youth}":
      | Status | Matched |
    And I open the Match "Rosa Delgado & {youth}"
    Then its history reads, newest first:
      | What    | From | To                     | By           |
      | Created | —    | Rosa Delgado & {youth} | Nadia Brooks |
    When I log in as the admin
    And I edit the Match "Rosa Delgado & {youth}":
      | Owner | Ana Souza |
    And I log in as Ana Souza
    And I add a check-in to the match "Rosa Delgado & {youth}":
      | Date                | today    |
      | Spoke with          | Guardian |
      | Meetings this month | 4        |
      | Hours               | 9        |
    And I log in as the program manager
    And I edit the Match "Rosa Delgado & {youth}":
      | Status       | Closed     |
      | Close reason | Moved away |
    And I edit the Youth Profile "{youth}":
      | Status | Closed |
    Then the Match "Rosa Delgado & {youth}" shows:
      | Status        | Closed     |
      | Close reason  | Moved away |
      | Last check-in | today      |
    # The match's own numbers moved with the check-in, which nobody typed.
    And its history reads, newest first:
      | What            | From         | To                     | By            |
      | Status          | Active       | Closed                 | Nadia Brooks  |
      | Close reason    | —            | Moved away             | Nadia Brooks  |
      | Last check-in   | —            | today                  | Ana Souza     |
      | Latest check-in | —            | today                  | —             |
      | Hours this year | 0            | 9                      | —             |
      | Check-ins       | 0            | 1                      | —             |
      | Owner changed   | Nadia Brooks | Ana Souza              | Administrator |
      | Created         | —            | Rosa Delgado & {youth} | Nadia Brooks  |
    # The youth's own page has the youth's own changes, not the match's.
    And the Youth Profile "{youth}" shows:
      | Status | Closed |
    And its history reads, newest first:
      | What    | From    | To      | By           |
      | Status  | Matched | Closed  | Nadia Brooks |
      | Status  | Waiting | Matched | Nadia Brooks |
      | Created | —       | {youth} | Nadia Brooks |
