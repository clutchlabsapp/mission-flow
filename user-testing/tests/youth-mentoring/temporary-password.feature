Feature: A password someone else gives you is only for a while
  A password an administrator chooses for someone works for 48 hours. Until
  it is replaced, every screen says so and links to My account, and it can't
  be chosen again as the lasting one. A password people choose themselves
  isn't temporary.

  Scenario: A new user is told their password is temporary, and replaces it
    Given I am logged in as the admin
    Then I'm not told my password is temporary
    When I fill in a new user, "Sam Ortiz {n}", with a password of 20 characters
    And I click "Create user"
    Then the Users page lists the new user, with no error
    When I log out
    And I sign in as the new user with the password I was given
    Then I'm told my password is temporary, on each screen I open
    When I change my password to the one I was given
    Then I'm told "Choose a password that's different from the temporary one"
    And I'm told my password is temporary, on each screen I open
    When I change my password to one of my own
    Then I'm not told my password is temporary
    When I log out
    And I sign in as the new user with the password of my own
    Then I'm not told my password is temporary

  Scenario: A password an administrator resets is temporary too
    Given I am logged in as the admin
    When I fill in a new user, "Lee Park {n}", with a password of 20 characters
    And I click "Create user"
    Then the Users page lists the new user, with no error
    When I log out
    And I sign in as the new user with the password I was given
    And I change my password to one of my own
    Then I'm not told my password is temporary
    When I log out
    And I log in as the admin
    And I reset the new user's password to one of 24 characters
    And I log out
    And I sign in as the new user with the reset password of 24 characters
    Then I'm told my password is temporary, on each screen I open
