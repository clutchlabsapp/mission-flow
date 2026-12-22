Feature: A password that is too long is refused, with the reason
  A password can be up to 72 bytes. An accented letter takes two of them, so
  37 of those are already too long.

  Scenario: The administrator is told why, and exactly 72 characters works
    Given I am logged in as the admin
    When I fill in a new user, "Robin Vale {n}", with a password of 90 characters
    And I click "Create user"
    Then I'm told "Password must be 72 characters or fewer"
    And the new user's form keeps what I typed, and nobody was added
    When I enter a password of 40 accented letters for the new user
    And I click "Create user"
    Then I'm told "Password must be 72 characters or fewer"
    And the new user's form keeps what I typed, and nobody was added
    When I enter a password of 72 characters for the new user
    And I click "Create user"
    Then the Users page lists the new user, with no error
    When I choose a password of 73 characters when I reset the new user's
    Then I'm told "Password must be 72 characters or fewer"
    When I log out
    Then the new user can sign in with all 72 characters
    When I log in as the admin
    And I click the new user's account off
    Then the new user's account is off
