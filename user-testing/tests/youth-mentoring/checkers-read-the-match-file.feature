Feature: The recruitment checkers read the match file
  Matches are private. A rule shares them with the match readers, to read and
  edit, and the checkers are a group inside that one. A specialist who hasn't
  been given the match is in neither.

  Scenario: A checker reads a match and puts it on hold, and Jamal never sees it
    Given a new person, {youth}
    And I am logged in as the program manager
    And a new youth who likes "Science", {youth}, waiting for 40 days
    When I create a new Match:
      | Match              | Wei Zhang & {youth}   |
      | Youth              | {youth}               |
      | Mentor application | Wei Zhang application |
      | Mentor             | Wei Zhang             |
      | Start date         | 12 days ago           |
      | Status             | Active                |
    And I edit the Youth Profile "{youth}":
      | Status | Matched |
    And I log in as Jamal Reed
    Then I can't find or open the Match "Wei Zhang & {youth}"
    When I log in as the recruitment coordinator
    Then the Match "Wei Zhang & {youth}" shows:
      | Match      | Wei Zhang & {youth} |
      | Status     | Active              |
      | Start date | 12 days ago         |
    When I edit the Match "Wei Zhang & {youth}":
      | Status | On hold |
    And I log in as the program manager
    Then the Match "Wei Zhang & {youth}" shows:
      | Match  | Wei Zhang & {youth} |
      | Status | On hold             |
    When I log in as Jamal Reed
    Then I can't find or open the Match "Wei Zhang & {youth}"
