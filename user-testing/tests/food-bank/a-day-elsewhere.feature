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

  Scenario: A pickup time reads the same on a computer anywhere in the world
    Given a new copy of MissionFlow just for this test
    And I am logged in as the admin
    When I choose the time zone "America/Chicago"
    And I add these fields to the object "Food Donation":
      | Label  | Type     |
      | Pickup | datetime |
    And I use a computer set to the time zone "Asia/Tokyo"
    And I create a new Food Donation:
      | Load        | Bread run {n}    |
      | Received    | today            |
      | Category    | Bakery           |
      | Weight (lb) | 40               |
      | Source      | Grocery rescue   |
      | Pickup      | 2027-05-01T18:00 |
    Then the record shows:
      | Pickup | 5/1/2027, 6:00:00 PM |
    When I open the Food Donation "Bread run {n}" to edit
    Then the "Pickup" box holds "2027-05-01T18:00", in the time zone "America/Chicago"
    When I edit the Food Donation "Bread run {n}":
      | Weight (lb) | 55 |
    And I use a computer set to the time zone "America/Los_Angeles"
    Then the Food Donation "Bread run {n}" shows:
      | Pickup      | 5/1/2027, 6:00:00 PM |
      | Weight (lb) | 55                   |
