Feature: Staff sign in with the organization's identity provider
  The admin sets up single sign-on, and its button sits beside the password
  form. Someone whose groups match no profile rule is turned away, and the
  password form keeps working. The identity provider is a stand-in on this
  machine, so this needs no account with one.

  Scenario: The sign-in page offers the identity provider beside the password
    Given a new copy of MissionFlow with a pretend identity provider
    And I am logged in as the admin
    When I add the identity provider "Example IdP", giving "program-staff" the profile "Front Desk"
    And I log out
    Then the sign-in page offers "Sign in with Example IdP" beside the email and password

  Scenario: Someone whose groups match no rule is turned away
    Given a new copy of MissionFlow with a pretend identity provider
    And I am logged in as the admin
    When I add the identity provider "Example IdP", giving "program-staff" the profile "Front Desk"
    And I log out
    And I click "Sign in with Example IdP" as "volunteer@example.org", in the group "volunteers"
    Then I'm told "Your account isn’t set up for MissionFlow yet. Ask your administrator."
    And no one is signed in
    When I log in as the admin
    Then the audit log has a failed sign-in for "volunteer@example.org"
