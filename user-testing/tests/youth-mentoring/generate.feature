@generator
Feature: A month at the mentoring program
  Staff and the public play out weeks of work side by side, each in their own
  browser. The result is saved for demos. RUN_SIZE=full plays out a year.

  Scenario: The reports add up to everything people entered
    When I play out every week at the mentoring program
    And I log in as the admin
    Then every view in the model has records
    And every total matches what was entered
    When I save this as a demo
