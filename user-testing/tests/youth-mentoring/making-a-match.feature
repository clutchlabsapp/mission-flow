Feature: The youth who has waited longest is matched
  The program manager pairs them with a free mentor who shares their
  interests. The admin hands the match to one specialist, and only that
  specialist sees it.

  Background:
    Given a new person, {youth}
    And I am logged in as the program manager
    And a new youth who likes "Gaming, Science", {youth}, waiting for 500 days
    When I open the "Youth waiting to be matched" view
    Then the view starts with "{youth}"

  # Wei Zhang likes gaming and science too.
  Scenario: A match is made and handed to Jamal, and Ana can't see it
    When I create a new Match:
      | Match              | Wei Zhang & {youth}   |
      | Youth              | {youth}               |
      | Mentor application | Wei Zhang application |
      | Mentor             | Wei Zhang             |
      | Start date         | today                 |
      | Status             | Active                |
    And I edit the Youth Profile "{youth}":
      | Status | Matched |
    And I log in as the admin
    And I edit the Match "Wei Zhang & {youth}":
      | Owner | Jamal Reed |
    And I create a new Task:
      | Owner    | Jamal Reed                          |
      | Subject  | First check-in: Wei Zhang & {youth} |
      | Status   | Open                                |
      | Due Date | in 7 days                           |
    And I log in as Jamal Reed
    Then I see "Wei Zhang & {youth}"
    And search finds 1 Task called "First check-in: Wei Zhang & {youth}"
    When I log in as Ana Souza
    Then I don't see "Wei Zhang & {youth}"
    And search finds 0 Match called "Wei Zhang & {youth}"

  Scenario: A mentor whose checks have expired is refused, so another is chosen
    Then MissionFlow refuses a new Match, saying "background checks are current":
      | Match              | Kai Nakamura & {youth}   |
      | Youth              | {youth}                  |
      | Mentor application | Kai Nakamura application |
      | Mentor             | Kai Nakamura             |
      | Start date         | today                    |
      | Status             | Active                   |
    When I create a new Match:
      | Match              | Wei Zhang & {youth}   |
      | Youth              | {youth}               |
      | Mentor application | Wei Zhang application |
      | Mentor             | Wei Zhang             |
      | Start date         | today                 |
      | Status             | Active                |
    And I edit the Youth Profile "{youth}":
      | Status | Matched |
    And I log in as the admin
    And I edit the Match "Wei Zhang & {youth}":
      | Owner | Ana Souza |
    And I log in as Ana Souza
    Then I see "Wei Zhang & {youth}"
    When I log in as Jamal Reed
    Then search finds 0 Match called "Wei Zhang & {youth}"
