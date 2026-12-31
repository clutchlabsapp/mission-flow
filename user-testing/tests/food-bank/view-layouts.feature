Feature: Views as boards, calendars and grids
  A view can draw its records as a kanban board, a column for each choice of
  a picklist, a calendar, or a grid of boxes to edit, as well as a table.
  Moving a card or saving a row changes the record, for someone who may
  change it.

  Scenario: Moving a task's card to another column changes its status
    Given I am logged in as the admin
    And there is an open task {chore}
    When I make a kanban view of Task with columns from "Status", shared with "Pantry Staff"
    And I open that board
    Then the {chore} card is in the "Open" column
    When I drag the {chore} card to "Done"
    Then the {chore} card is in the "Done" column
    And {chore} is saved with the status "Done"

  Scenario: Someone who can only read the records can't move their cards
    Given I am logged in as the admin
    When I make a kanban view of Site with columns from "Site type", shared with "Pantry Staff"
    And I am logged in as the intake coordinator
    And I open that board
    Then the board shows the sites, and none of them can be moved

  Scenario: A calendar of shifts shows each on its day
    Given I am logged in as the admin
    And there is a shift {drill} at the main pantry 40 days from now
    When I make a calendar view of Shift on "Shift date"
    And I open that calendar
    Then this week does not show {drill}
    When I show the month of {drill}
    Then {drill} is on its day
    When I open the day of {drill}
    Then the day shows {drill} all day

  Scenario: Saving every changed row of a grid keeps the good ones when one is refused
    Given I am logged in as the admin
    And there is an open task {first}
    And there is an open task {second}
    When I make an editable grid of this run's tasks
    And I open that grid
    And in the grid I set {first}'s "Status" to "Done"
    And in the grid I set {second}'s "Subject" to ""
    And I save all the changes
    Then {second}'s row is highlighted as not saved
    And {first}'s row is saved
    And {first} is saved with the status "Done"

  Scenario: New at the top of a grid adds an empty row there, which saves as a new task
    Given I am logged in as the admin
    And there is an open task {first}
    When I make an editable grid of this run's tasks
    And I open that grid
    Then the grid has New beside Save all at the top only
    And New looks different from Save all
    When I click New at the top of the grid
    Then the grid's first row is new and empty
    When in the new row I set "Subject" to a task {added} and "Status" to "Open"
    And I save all the changes
    Then the new row is saved as {added}
    And {added} is saved with the status "Open"

  Scenario: On a long grid, New at the bottom adds the row at the bottom
    Given I am logged in as the admin
    And there are 9 open tasks
    When I make an editable grid of this run's tasks
    And I open that grid
    Then the grid has New beside Save all at the top and the bottom
    When I click New at the bottom of the grid
    Then the grid's last row is new and empty
    When I click New at the top of the grid
    Then the grid's first row is new and empty
