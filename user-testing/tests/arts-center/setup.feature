@setup
Feature: Setting up the arts center
  An administrator builds the arts center on an empty database, entirely
  through Setup. The result is what every other arts center test starts from.

  Scenario: An administrator builds the arts center, and staff enter its first day
    Given I am logged in as the admin
    When I create a new object for every object in the model
    And I create a new profile for every profile in the model
    And I create a new user for every person on staff
    And I create a new user group for every group in the model
    And I add an access rule for every rule in the model
    And I create a new email account for every account in the model
    And I create a new view for every view in the model
    And I create a new dashboard for every dashboard in the model
    And I create a new form for every public form in the model
    And I create a new home page for every home page in the model
    And I create a new sidebar for every sidebar in the model
    And I enter the membership plans
    When I log in as the education director
    And I enter the spring term, its teaching artists and its courses
    Then every person on staff signs in to their own home page and sidebar
    When I save this as the starting point for the other tests
