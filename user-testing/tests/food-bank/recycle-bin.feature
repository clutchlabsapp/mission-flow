Feature: A deleted food load comes back from the recycle bin
  Only an administrator deletes a load. A mistake can be put back, with its
  numbers, and what is deleted for good is gone.

  Scenario: One of two deleted loads is restored, and the other is deleted for good
    Given a new person, {donor}
    And I am logged in as the warehouse lead
    When I open the "Food in by category" view
    And I log in as the admin
    And I note how many deletes the recycle bin holds
    And I log in as the warehouse lead
    And I create a new Supporter, {donor}
    And I create a new Food Donation for every one of these:
      | Load          | Received | Donor   | Category | Weight (lb) | Estimated value | Source     | Drive          |
      | Apples {n}    | today    | {donor} | Produce  | 120         | 228             | Individual | Grocery rescue |
      | Old yogurt {n} | today    | {donor} | Dairy    | 80          | 152             | Individual | Grocery rescue |
    Then the "Food in by category" view has changed since I first opened it:
      | Group      | Records | Total |
      | Produce    | 1       | 120   |
      | Dairy      | 1       | 80    |
      | Everything | 2       |       |
    When I open the Food Donation "Apples {n}"
    Then I can edit the open record but not delete it
    When I log in as the admin
    And I remove the Food Donation "Apples {n}"
    And I remove the Food Donation "Old yogurt {n}"
    Then the Food Donation "Apples {n}" has no page any more
    And the recycle bin starts with, newest first:
      | Record         | Object        | By            |
      | Old yogurt {n} | Food Donation | Administrator |
      | Apples {n}     | Food Donation | Administrator |
    When I click "Restore" for "Apples {n}" in the recycle bin
    Then I see "1 record restored."
    And the recycle bin has "Old yogurt {n}" but not "Apples {n}"
    And the Food Donation "Apples {n}" shows:
      | Load            | Apples {n} |
      | Weight (lb)     | 120        |
      | Estimated value | 228        |
    When I click "Delete for good" for "Old yogurt {n}" in the recycle bin
    Then I see "1 record deleted for good."
    And the recycle bin holds as many deletes as before
    And the Food Donation "Old yogurt {n}" has no page any more
    When I log in as the warehouse lead
    Then the "Food in by category" view has changed since I first opened it:
      | Group      | Records | Total |
      | Produce    | 1       | 120   |
      | Dairy      | 0       | 0     |
      | Everything | 1       |       |
