Feature: A month of check-ins, with a safety concern
  Specialists hear from their matches every month, by phone or in the
  mentor's online report. The program manager acts on a safety concern
  straight away.

  Scenario: The mentor reports online, and the guardian raises a concern on a call
    Given a new person, {youth}
    And a new match of {youth} with "Rosa Delgado", run by Jamal Reed for 200 days
    When I fill in the "Monthly mentor report" form as a visitor:
      | Your match          | {match} |
      | Meetings this month | 3       |
      | Hours together      | 7       |
      | Any concerns?       | No      |
    And I log in as Jamal Reed
    And I open the "Matches with no check-in this month" view
    Then the view lists "{match}"
    When I open the "Active matches" view
    Then the view lists "{match}"
    When I add a check-in to the match "{match}":
      | Date                | today  |
      | Spoke with          | Mentor |
      | Meetings this month | 3      |
      | Hours               | 7      |
    And I choose the status "Logged" for the "Monthly mentor report" entry with "{match}"
    And I open the "Matches with no check-in this month" view
    Then the view doesn't list "{match}"
    When I add a check-in to the match "{match}":
      | Date                | today                                            |
      | Spoke with          | Guardian                                         |
      | Meetings this month | 0                                                |
      | Hours               | 0                                                |
      | Safety concern      | The mentor has been texting late at night ({n}) |
    And I log in as the program manager
    Then I see "The mentor has been texting late at night ({n})"
    When I open the "Check-ins flagged with a safety concern" view
    Then the view lists "The mentor has been texting late at night ({n})"
    When I edit the Match "{match}":
      | Status | On hold |
    And I create a new Task:
      | Subject  | Safety follow-up: {match}                        |
      | Status   | Open                                             |
      | Priority | High                                             |
      | Due Date | in 2 days                                        |
      | Notes    | The mentor has been texting late at night ({n}) |
    Then the Match "{match}" shows:
      | Status | On hold |

  Scenario: The concern comes in the online report, and another specialist's match stays closed to Ana
    Given a new person, {youth}
    And a new person, {neighbor}
    And a new match of {neighbor} with "Wei Zhang", run by Jamal Reed for 60 days
    And I note that match as {theirs}
    And a new match of {youth} with "Rosa Delgado", run by Ana Souza for 10 days
    When I fill in the "Monthly mentor report" form as a visitor:
      | Your match          | {match}                                         |
      | Meetings this month | 2                                               |
      | Hours together      | 5                                               |
      | Any concerns?       | Yes                                             |
      | Tell us about it    | They were left alone at home for days ({n})    |
    And I log in as Ana Souza
    # Not due yet: the match started less than 30 days ago.
    And I open the "Matches with no check-in this month" view
    Then the view doesn't list "{match}"
    When I add a check-in to the match "{match}":
      | Date                | today                                        |
      | Spoke with          | Mentor                                       |
      | Meetings this month | 2                                            |
      | Hours               | 5                                            |
      | Safety concern      | They were left alone at home for days ({n}) |
    And I choose the status "Logged" for the "Monthly mentor report" entry with "{match}"
    Then I can't find or open the Match "{theirs}"
    When I log in as the program manager
    Then I see "They were left alone at home for days ({n})"
    When I open the "Check-ins flagged with a safety concern" view
    Then the view lists "They were left alone at home for days ({n})"
    When I edit the Match "{match}":
      | Status | On hold |
    And I create a new Task:
      | Subject  | Safety follow-up: {match}                    |
      | Status   | Open                                         |
      | Priority | High                                         |
      | Due Date | in 2 days                                    |
      | Notes    | They were left alone at home for days ({n}) |
    Then the Match "{match}" shows:
      | Status | On hold |
