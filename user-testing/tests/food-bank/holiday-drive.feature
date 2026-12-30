Feature: A holiday food drive
  The director sets a goal, the warehouse logs what comes in, and development
  thanks the people who gave the most.

  Scenario: A load logged under the wrong program is moved, and the drive adds up
    Given a new person, {giver}
    And a new person, {neighbor}
    And I am logged in as the executive director
    When I open the "Food in by drive" view
    And I create a new Initiative:
      | Name       | Holiday food drive {n} |
      | Type       | Event                  |
      | Status     | Active                 |
      | Start Date | 21 days ago            |
      | Goal (lb)  | 2000                   |
    And I log in as the warehouse lead
    And I create a new Supporter, {giver}
    And I create a new Supporter, {neighbor}
    And I create a new Group for every one of these:
      | Name                  | Type    |
      | Harbor Market {n}     | Company |
      | Mill Street High {n} | School  |
    And I create a new Food Donation for every one of these:
      | Load                       | Received    | Donor      | Donor organization    | Category     | Weight (lb) | Estimated value | Source     | Drive                  |
      | {giver} pickup             | 12 days ago | {giver}    |                       | Canned goods | 240         | 456             | Individual | Holiday food drive {n} |
      | {neighbor} bag             | 9 days ago  | {neighbor} |                       | Dry goods    | 35          | 67              | Individual | Holiday food drive {n} |
      | Harbor Market {n} pallet   | 5 days ago  |            | Harbor Market {n}     | Produce      | 410         | 779             | Food drive | Grocery rescue         |
      | Mill Street High {n} boxes | today       |            | Mill Street High {n} | Mixed        | 180         | 342             | Food drive | Holiday food drive {n} |
    # The pallet went under grocery rescue, so the drive is short by 410 lb.
    Then the Initiative "Holiday food drive {n}" shows:
      | Pounds collected | 455 |
    When I edit the Food Donation "Harbor Market {n} pallet":
      | Drive | Holiday food drive {n} |
    Then the record shows:
      | Drive | Holiday food drive {n} |
    And the Initiative "Holiday food drive {n}" shows:
      | Pounds collected | 865 |
    # Development writes to people who gave 200 lb or more, copying in the
    # neighbor who brought them to the drive, found by name.
    When I log in as the development staff
    And I open the Person "{giver}"
    And I email {giver} from the open record, with the subject "Thank you for giving to the Holiday food drive {n}", copying {neighbor}
    Then the email "Thank you for giving to the Holiday food drive {n}" on the open record was copied to {neighbor}
    Then search finds 1 Interaction called "Thank you for giving to the Holiday food drive {n}"
    When I log in as the executive director
    Then the Initiative "Holiday food drive {n}" shows:
      | Goal (lb)        | 2000 |
      | Pounds collected | 865  |
    And the "Food in by drive" view has changed since I first opened it:
      | Group                  | Records | Total |
      | Holiday food drive {n} | 4       | 865   |
