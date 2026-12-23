Feature: User groups share the heavy loads
  Food donations are private to whoever logs them. A rule shares loads of 200
  lb or more with the drive helpers and the weekend crew inside that group.

  Scenario: The helpers read heavy loads only while the rule is on
    Given a new person, {donor}
    And I am logged in as the warehouse lead
    When I create a new Supporter, {donor}
    And I create a new Food Donation for every one of these:
      | Load             | Received   | Donor   | Category | Weight (lb) | Estimated value | Source     | Drive          |
      | Heavy load {n}   | 4 days ago | {donor} | Meat     | 260         | 494             | Individual | Grocery rescue |
      | Light load {n}   | 2 days ago | {donor} | Bakery   | 90          | 171             | Individual | Grocery rescue |
    # The coordinator is in the group, and the pantry volunteer in the group inside it.
    And I log in as the volunteer coordinator
    Then the Food Donation "Heavy load {n}" shows:
      | Load        | Heavy load {n} |
      | Weight (lb) | 260            |
    And I can't find or open the Food Donation "Light load {n}"
    When I log in as the pantry volunteer
    Then I can't find or open the Food Donation "Light load {n}"
    And the Food Donation "Heavy load {n}" shows:
      | Load        | Heavy load {n} |
      | Weight (lb) | 260            |
    # The intake coordinator is in no group the rule names.
    When I log in as the intake coordinator
    Then I can't find or open the Food Donation "Heavy load {n}"
    And I can't find or open the Food Donation "Light load {n}"
    When I log in as the admin
    And I open the access rules of the Food Donation object
    Then the access rule "Heavy loads go to the drive helpers" shares records "at least 200" with "Food drive helpers"
    When I edit the access rule "Heavy loads go to the drive helpers" to turn it off
    And I log in as the volunteer coordinator
    Then I can't find or open the Food Donation "Heavy load {n}"
    When I log in as the pantry volunteer
    Then I can't find or open the Food Donation "Heavy load {n}"
    When I log in as the warehouse lead
    Then the Food Donation "Heavy load {n}" shows:
      | Weight (lb) | 260 |
    When I log in as the admin
    And I open the access rules of the Food Donation object
    And I edit the access rule "Heavy loads go to the drive helpers" to turn it on
    And I log in as the volunteer coordinator
    Then the Food Donation "Heavy load {n}" shows:
      | Weight (lb) | 260 |
