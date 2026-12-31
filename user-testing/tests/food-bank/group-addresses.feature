Feature: A partner's address is entered with its country's own regions
  Country lists every country by name in the reader's language. For the
  countries MissionFlow knows the states of, State / Region becomes a list
  of them, so "IL" and "Ill." stop turning up beside Illinois.

  Scenario: The warehouse lead enters a donor company in Illinois, then a supplier in Ontario
    Given I am logged in as the warehouse lead
    When I start a new Group "Prairie Foods {n}", a "Company", in the country "US"
    Then the countries are listed in the order of their names
    And State / Region is a list that offers "Illinois" and not "Ontario"
    When I fill in the address:
      | Street         | 400 W Lake St |
      | City           | Chicago       |
      | State / Region | Illinois      |
      | Postal Code    | 60606         |
    And I save the group
    Then the group shows the country "US", and:
      | State / Region | Illinois |
      | City           | Chicago  |
    When I start a new Group "Maple Grains {n}", a "Company", in the country "US"
    And I change the country to "CA"
    Then State / Region is a list that offers "Ontario" and not "Illinois"
    When I fill in the address:
      | City           | Toronto |
      | State / Region | Ontario |
    And I save the group
    Then the group shows the country "CA", and:
      | State / Region | Ontario |

  Scenario: A country with no list of regions keeps a box to type in
    Given I am logged in as the warehouse lead
    When I start a new Group "Les Halles {n}", a "Company", in the country "FR"
    Then State / Region is a box to type in
    When I fill in the address:
      | City           | Paris         |
      | State / Region | Île-de-France |
    And I save the group
    Then the group shows the country "FR", and:
      | State / Region | Île-de-France |
