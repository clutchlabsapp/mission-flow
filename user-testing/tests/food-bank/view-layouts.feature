Feature: Views as boards, calendars and grids
  A view can draw its records as a kanban board, a column for each choice of
  a picklist, as well as a table. Moving a card changes the record, for
  someone who may change it.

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
