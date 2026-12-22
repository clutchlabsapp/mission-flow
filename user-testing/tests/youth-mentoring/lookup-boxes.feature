Feature: Text typed in a lookup box isn't mistaken for a record
  A lookup holds a record picked from its list. Text that was only typed
  names no record, so MissionFlow says so rather than saving without it.

  Scenario: A misspelt school is pointed out, and then cleared, picked and emptied
    Given a new person, {youth}
    And I am logged in as the program manager
    And a new youth who likes "Art", {youth}, waiting for 20 days
    When I open the Youth Profile "{youth}" to edit
    And I clear the "School" box
    And I click "Save"
    Then the record shows:
      | School | — |
    When I open the Youth Profile "{youth}" to edit
    And I enter "Rosevelt Hihg" in the "School" box without picking a record
    Then the "School" box says "Nothing is picked yet"
    When I click "Save"
    Then the "School" box says "Nothing is picked yet"
    And the record isn't saved
    When I choose "Roosevelt High School" in the "School" box
    And I click "Save"
    Then the record shows:
      | School | Roosevelt High School |
    # The school picked before must not be kept without saying so.
    When I open the Youth Profile "{youth}" to edit
    And I enter "Lincon" in the "School" box without picking a record
    And I click "Save"
    Then the "School" box says "Nothing is picked yet"
    And the record isn't saved
    When I clear the "School" box
    And I click "Save"
    Then the record shows:
      | School | — |

  Scenario: A visitor to the referral form can't send a school they only typed
    Given a new person, {youth}
    When I fill in the "Youth referral" form as a visitor, with "Rosevelt Hihg" typed in the "School" box:
      | Young person's first name   | {youth.first}     |
      | Young person's last name    | {youth.last}      |
      | Grade                       | 9                 |
      | Guardian's first name       | Ada               |
      | Guardian's last name        | {youth.last}      |
      | Guardian's phone            | (312) 555-0143    |
      | Why are you referring them? | They'd like this. |
    Then the visitor's "School" box says "Nothing is picked yet", and nothing is sent
    When I clear the visitor's "School" box, and send the form
    Then the visitor is thanked
    When I log in as the program manager
    And I open the "Youth referral" entry from {youth}
    Then the entry says "They'd like this."

  Scenario: An administrator can't set a default school they only typed
    Given I am logged in as the admin
    When I edit the field "School" of the object "Youth Profile"
    And I enter "Rosevelt Hihg" in the "Default value" box without picking a record
    And I click "Apply"
    Then the "Default value" box says "Nothing is picked yet"
    And the field isn't applied
    When I clear the "Default value" box
    And I click "Apply"
    Then the field is applied
    When I give the question "School" of the "Youth referral" form a default value
    And I enter "Rosevelt Hihg" in the "Default value" box without picking a record
    And I click "Save"
    Then the "Default value" box says "Nothing is picked yet"
    And the form isn't saved
    When I clear the "Default value" box
    And I click "Save"
    Then the form is saved
