Feature: The browser demo keeps files in its own database
  The demo runs the whole app inside the visitor's browser tab, with no
  plugins, so the database is the only place a file can go.

  Scenario: A visitor attaches a file, gets it back whole, and sees only the database offered
    Given the browser demo is open
    When I go to the "People" page from the menu
    And I click "Amara Okafor" in the list
    And I attach "demo-{n}.txt", saying "Kept in this tab {n}"
    Then "demo-{n}.txt" is listed in the files
    When I go to the "People" page from the menu
    And I click "Amara Okafor" in the list
    Then "demo-{n}.txt" is listed in the files
    And clicking "demo-{n}.txt" saves a file saying "Kept in this tab {n}"
    When I go to the "Overview" page from the menu
    Then Setup offers only the database for files
