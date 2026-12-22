Feature: A volunteer shift, from signing up to hours
  Volunteers sign up online, the coordinator fills the gaps by phone, and
  afterwards marks who came. The hours add up for the director.

  Scenario: Three shifts fill up, one volunteer signs up twice, and one doesn't come
    Given a new person, {ada}
    And a new person, {bo}
    And a new person, {cy}
    And a new person, {di}
    And a new person, {em}
    And I am logged in as the executive director
    When I open the "Volunteer hours by status" view
    And I log in as the volunteer coordinator
    And I create a new Shift for every one of these:
      | Shift            | Site          | Shift date | Starts | Ends  | Role         | Slots needed |
      | Sorting {n}      | Main pantry   | in 7 days  | 9:00   | 12:00 | Sorting      | 3            |
      | Distribution {n} | Main pantry   | in 9 days  | 13:00  | 17:00 | Distribution | 2            |
      | Driving {n}      | Mobile pantry | in 8 days  | 8:00   | 14:00 | Driver       | 1            |
    And I fill in the "Volunteer sign-up" form as every one of these visitors:
      | Volunteer | Shift            | First time |
      | {ada}     | Sorting {n}      | yes        |
      | {bo}      | Sorting {n}      | no         |
      | {cy}      | Sorting {n}      | no         |
      | {di}      | Distribution {n} | yes        |
      | {ada}     | Sorting {n}      | no         |
    # The second sign-up from {ada} is spotted on the shift's page, and not added.
    And I take every one of these sign-ups from their entry:
      | Volunteer | Shift            | Result        |
      | {ada}     | Sorting {n}      | added         |
      | {bo}      | Sorting {n}      | added         |
      | {cy}      | Sorting {n}      | added         |
      | {di}      | Distribution {n} | added         |
      | {ada}     | Sorting {n}      | already on it |
    And I open the Shift "Sorting {n}"
    Then its "Shift Signups" list has 1 row with "{ada}"
    When I open the "Unfilled shifts" view
    Then the view doesn't list "Sorting {n}"
    And the view shows for "Distribution {n}":
      | Signed up   | 1 |
      | Places left | 1 |
    And the view shows for "Driving {n}":
      | Signed up   | 0 |
      | Places left | 1 |
    When I create a new Interaction:
      | Subject | Asked to cover Distribution {n}: no |
      | Type    | Call                                |
      | Date    | today                               |
      | Person  | {bo}                                |
    And I open the "Unfilled shifts" view
    Then the view shows for "Distribution {n}":
      | Places left | 1 |
    When I create a new Interaction:
      | Subject | Asked to cover Distribution {n}: yes |
      | Type    | Call                                 |
      | Date    | today                                |
    And I add {em} to the shift "Distribution {n}"
    And I create a new Interaction:
      | Subject | Asked to cover Driving {n}: yes |
      | Type    | Call                            |
      | Date    | today                           |
      | Person  | {ada}                           |
    And I add {ada} to the shift "Driving {n}"
    And I open the "Unfilled shifts" view
    Then the view lists none of these:
      | Sorting {n}      |
      | Distribution {n} |
      | Driving {n}      |
    When I edit the Shift Signup for every one of these:
      | Shift Signup             | Status   | Hours |
      | {ada} – Sorting {n}      | Attended | 3     |
      | {bo} – Sorting {n}       | Attended | 3     |
      | {cy} – Sorting {n}       | No-show  |       |
      | {di} – Distribution {n}  | Attended | 4     |
      | {em} – Distribution {n}  | Attended | 4     |
      | {ada} – Driving {n}      | Attended | 6     |
    And I log in as the executive director
    Then the "Volunteer hours by status" view has changed since I first opened it:
      | Group    | Records | Total |
      | Attended | 5       | 20    |
      | No-show  | 1       |       |
