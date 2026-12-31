Feature: Putting a record's related lists in order
  The related lists at the bottom of a record's page show in the order the
  layout puts them. An admin moves one up or down with its arrows, the same
  way they move a section of fields.

  Scenario: Moving Distributions above Shifts on a site's page
    Given I am logged in as the admin
    When I open the layout of Site
    Then the first related list can't move up, and the last can't move down
    When I move the "Distributions" related list above "Shifts"
    And I save the layout
    And I open the Site "Main pantry"
    Then its related lists show "Distributions" before "Shifts"
    When I open the layout of Site
    And I move the "Shifts" related list above "Distributions"
    And I save the layout
    And I open the Site "Main pantry"
    Then its related lists show "Shifts" before "Distributions"
