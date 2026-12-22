Feature: The exhibition team reads the season records
  Exhibitions are private. A rule shares the big ones, with at least 100
  visitors, with the leadership group and the exhibition team inside it. The
  front desk may open Exhibitions, but no rule names a group they are in.

  Scenario: A rule shares the big exhibition, and a second one shares the rest
    Given I am logged in as the education director
    When I create a new Exhibition:
      | Title      | Kiln-fired vessels {n} |
      | Opens      | in 10 days             |
      | Attendance | 180                    |
    And I create a new Exhibition:
      | Title      | Steel and driftwood {n} |
      | Opens      | in 10 days              |
      | Attendance | 60                      |
    And I log in as the development director
    Then I can't find or open the Exhibition "Steel and driftwood {n}"
    And the Exhibition "Kiln-fired vessels {n}" shows:
      | Title      | Kiln-fired vessels {n} |
      | Attendance | 180                    |
    When I log in as the front desk
    Then I can't find or open the Exhibition "Kiln-fired vessels {n}"
    And I can't find or open the Exhibition "Steel and driftwood {n}"
    When I log in as the admin
    And I open the access rules of the Exhibition object
    Then the access rule "Leadership reads the season" is listed
    When I add the access rule "The team reads all season records {n}", which lets the group "Exhibition team" read
    And I log in as the development director
    Then the Exhibition "Steel and driftwood {n}" shows:
      | Title      | Steel and driftwood {n} |
      | Attendance | 60                      |
    And the Exhibition "Kiln-fired vessels {n}" shows:
      | Attendance | 180 |
    When I log in as the front desk
    Then I can't find or open the Exhibition "Steel and driftwood {n}"
    And I can't find or open the Exhibition "Kiln-fired vessels {n}"
