Feature: Today follows the organization's time zone
  "Today" is a different date on each side of the world. A view of today's
  food loads follows the time zone the administrator chooses.

  Scenario: A view of today's loads changes with the time zone, and changes back
    Given a new copy of MissionFlow just for this test
    And today has at least 5 minutes left in UTC
    And a new time zone, {place}, where today is {dateThere}
    And I am logged in as the admin
    Then the organization's time zone is "UTC"
    When I create a new Food Donation for every one of these:
      | Load          | Received     | Category | Weight (lb) | Source         |
      | Bread run {n} | today        | Bakery   | 40          | Grocery rescue |
      | Milk run {n}  | {dateThere} | Bakery   | 25          | Grocery rescue |
    And I create a new view "Loads today {n}" of the Food Donations received today with "{n}" in their name
    And I open the "Loads today {n}" view
    Then the view lists only "Bread run {n}"
    When I choose the time zone "{place}"
    And I open the "Loads today {n}" view
    Then the view lists only "Milk run {n}"
    And the organization's time zone is "{place}"
    When I choose the time zone "UTC"
    And I open the "Loads today {n}" view
    Then the view lists only "Bread run {n}"
