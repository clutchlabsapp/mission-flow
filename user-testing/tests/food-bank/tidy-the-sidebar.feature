Feature: An administrator tidies the warehouse's sidebar
  They add a link to a guide on another website, under a heading of its own.
  Only the warehouse gets it. Later the guide moves, and they take it off.

  Scenario: A link to a guide is added for the warehouse, then taken off
    Given I am logged in as the admin
    When I add a group "Guides" to the "Warehouse" sidebar, with the link "Cold storage rules {n}" to "https://example.org/food-safety"
    And I log in as the warehouse lead
    Then my menu has the "Warehouse" sidebar's usual links, then "Cold storage rules {n}" under "Guides"
    And the menu link "Cold storage rules {n}" leads to "https://example.org/food-safety" in a new tab
    When I log in as the intake coordinator
    Then my menu doesn't have "Cold storage rules {n}"
    When I log in as the admin
    And I remove the newest group from the "Warehouse" sidebar
    And I log in as the warehouse lead
    Then my menu has only the "Warehouse" sidebar's usual links
