Feature: A match's numbers keep themselves
  A match counts its check-ins, its latest one and this year's hours. A
  mentor whose background checks have run out can't have one logged.

  Scenario: Check-ins logged out of order are counted right
    Given a new person, {youth}
    And a new match of {youth} with "Rosa Delgado", run by Jamal Reed for 500 days
    And I am logged in as Jamal Reed
    When I add a check-in to the match "{match}":
      | Date                | January 1 |
      | Spoke with          | Youth     |
      | Meetings this month | 2         |
      | Hours               | 6         |
    And I add a check-in to the match "{match}":
      | Date                | today    |
      | Spoke with          | Guardian |
      | Meetings this month | 1        |
      | Hours               | 3        |
    And I add a check-in to the match "{match}":
      | Date                | December 12 last year |
      | Spoke with          | Mentor                |
      | Meetings this month | 4                     |
      | Hours               | 8                     |
    # Last year's 8 hours are left out of this year's.
    Then the Match "{match}" shows:
      | Check-ins       | 3     |
      | Latest check-in | today |
      | Hours this year | 9     |

  Scenario: A mentor's clearance lapses, and no check-in goes in until it is renewed
    Given a new person, {mentor}
    And a new person, {youth}
    And a new mentor, {mentor}, cleared for 45 more days
    And a new match of {youth} with "{mentor}", run by Ana Souza for 25 days
    When I log in as the recruitment coordinator
    And I edit the Mentor Application "{mentor} application":
      | Cleared until | 1 day ago |
    And I log in as Ana Souza
    Then MissionFlow refuses a new Match Check-in, saying "whose background checks are current":
      | Check-in            | {match}, refused |
      | Match               | {match}          |
      | Date                | today            |
      | Spoke with          | Mentor           |
      | Meetings this month | 2                |
      | Hours               | 4                |
    When I log in as the recruitment coordinator
    And I edit the Mentor Application "{mentor} application":
      | Cleared until | in 365 days |
    And I log in as Ana Souza
    And I add a check-in to the match "{match}":
      | Date                | today  |
      | Spoke with          | Mentor |
      | Meetings this month | 2      |
      | Hours               | 4      |
    Then the Match "{match}" shows:
      | Check-ins       | 1     |
      | Latest check-in | today |
