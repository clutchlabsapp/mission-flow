Feature: Staff reset a forgotten password with a code from their email
  The sign-in page sends a 6-digit code to the person's own address. The
  email holds only the code, and a wrong code changes nothing.

  Scenario: Rosa forgets her password, and resets it with the emailed code
    Given a new copy of MissionFlow that keeps the email it sends
    When Rosa Delgado asks for a code to reset their password
    Then the reset email to Rosa Delgado has a 6-digit code, and no password
    When I type a wrong code
    Then the reset page says "That code isn't right, or no longer works"
    When I type the code from the email, and choose a new password
    Then Rosa Delgado signs in with the new password, and not the old one

  Scenario: Setup's front page says password reset is on once email can be sent
    Given a new copy of MissionFlow that keeps the email it sends
    And I am logged in as the admin
    Then Setup's front page says forgotten passwords can be reset by email
