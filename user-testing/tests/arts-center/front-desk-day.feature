Feature: The front desk starts the day
  The front desk works from their own home page: they sell a membership from
  the form on it, find the member again, and look something up in the help.

  Scenario: A membership is sold from the home page and found in the Members list
    Given a new person, {member}
    And I am logged in as the front desk
    Then I see the heading "Front desk"
    And I see the heading "Waitlisted students by course"
    And I see the heading "Memberships ending in the next 30 days"
    When I create a new Supporter, {member}
    And I go to the "Home" page from the menu
    And I fill in the form on the home page:
      | Member name | {member}    |
      | Person      | {member}    |
      | Plan        | Individual  |
      | Start date  | today       |
      | End date    | in 200 days |
      | Status      | Active      |
    And I save the form on the home page
    Then the home page says "Saved {member}"
    When I go to the "Members" page from the menu
    Then I land on "/o/member"
    When I search the "Members" list for "{member}"
    Then the list has 1 record
    When I click "{member}" in the list
    Then the record shows:
      | Plan     | Individual  |
      | End date | in 200 days |

  Scenario: An old bookmark to the reports still lands on Views
    Given I am logged in as the front desk
    When I open the address "/reports"
    Then I land on "/views"
    And I see "Memberships ending in the next 30 days"

  Scenario Outline: The front desk looks up "<question>" in the help
    Given I am logged in as the front desk
    When I open the address "/help"
    Then I see the heading "Help"
    And the help has no page about "Audit log"
    When I search the help for "<question>"
    And I click the first help page found
    Then the help shows that page

    Examples:
      | question   |
      | dashboard  |
      | membership |
      | files      |
