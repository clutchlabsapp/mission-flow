Feature: An administrator turns on a plugin, and staff use its screen
  The Grant Tracking plugin brings its own records and a screen. Only
  profiles the administrator chooses can open it.

  Scenario: Program staff use the plugin's screen, and it goes when the plugin does
    Given a new copy of MissionFlow with the Grant Tracking plugin turned off
    And I am logged in as the admin
    When I open the address "/admin/plugins"
    Then the plugin "Grant Tracking" is "Off"
    # A plugin's address must be on the public internet.
    When I search for plugin releases at "https://127.0.0.1/grants"
    Then I'm told "not on the public internet"
    When I open the address "/admin/plugins"
    And I click "Turn on" for the plugin "Grant Tracking"
    Then the plugin "Grant Tracking" is "On"
    When I choose "Program Staff" to see the screen of the plugin "Grant Tracking"
    And I edit the profile "Program Staff" to read and see all "Funders" and "Grants"
    And I create a new Funder for every one of these:
      | Name                    |
      | Harbor Foundation {n}   |
      | Another Fund {n}        |
    And I create a new Grant for every one of these:
      | Name              | Funder                | Amount | Status   | Report deadline |
      | Mentoring grant 1 | Harbor Foundation {n} | 12000  | Awarded  | in 60 days      |
      | Mentoring grant 2 | Harbor Foundation {n} | 4500   | Applied  | in 60 days      |
      | Mentoring grant 3 | Harbor Foundation {n} | 8000   | Declined | in 60 days      |
      | Unrelated grant   | Another Fund {n}      | 100    | Awarded  |                 |
    And I open the address "/p/grants/overview"
    Then I see the heading "Grants by funder"
    And the plugin's screen counts "4" Grants and "$12,100" Awarded
    When I choose the funder "Harbor Foundation {n}" on the plugin's screen
    Then the plugin's screen counts "3" Grants and "$12,000" Awarded
    And the plugin's screen lists 3 grants
    When I click "Clear"
    Then the plugin's screen counts "4" Grants and "$12,100" Awarded
    When I log in as the program manager
    And I open the address "/p/grants/overview"
    Then I see the heading "Grants by funder"
    And the plugin's screen counts "4" Grants and "$12,100" Awarded
    When I log in as Jamal Reed
    Then the address "/p/grants/overview" refuses me, without the heading "Grants by funder"
    When I log in as the admin
    And I open the address "/admin/plugins"
    And I click "Turn off" for the plugin "Grant Tracking"
    Then the plugin "Grant Tracking" is "Off"
    And the address "/p/grants/overview" refuses me, without the heading "Grants by funder"

  Scenario: A plugin's screen shows its grants as a board, a calendar and a grid
    Given a new copy of MissionFlow with the Grant Tracking plugin turned off
    And I am logged in as the admin
    When I open the address "/admin/plugins"
    And I click "Turn on" for the plugin "Grant Tracking"
    And I create a new Grant for every one of these:
      | Name             | Amount | Status  | Report deadline |
      | Pipeline grant A | 1000   | Applied | today           |
      | Pipeline grant B | 2000   | Applied |                 |
    And I open the address "/p/grants/pipeline"
    Then the card "Pipeline grant A" is in the "Applied" column
    And the calendar shows "Pipeline grant A" today
    When I drag the card "Pipeline grant A" to "Awarded"
    Then the card "Pipeline grant A" is in the "Awarded" column
    When in the grid I set the "Amount" of "Pipeline grant A" to "-5"
    And in the grid I set the "Amount" of "Pipeline grant B" to "2500"
    And I save all the changes on the screen
    Then the grid row "Pipeline grant A" is highlighted with "An amount can't be below zero"
    And the grid row "Pipeline grant B" is saved
