Feature: The first sign-in on a new install
  Someone opens the desktop app for the first time. They make their account,
  save the key to their data and choose where backups go.

  @english-only
  Scenario: A mistyped password is caught, and the data is kept safe
    Given a new install of the desktop app
    And a new person, {founder}
    When I open the desktop app
    Then I land on "/welcome"
    When I fill in my name as {founder}, and a password that I mistype the second time
    And I click "Create my account"
    Then I'm told "The passwords don't match"
    When I enter the password again without the mistake
    And I click "Create my account"
    Then I see the heading "Keep your data safe"
    When I click "Save key…"
    Then the key is saved on the computer
    When I click "Choose a folder…"
    Then the first backup is in the backup folder
    When I click "Open MissionFlow"
    Then I see the heading "Welcome, {founder}"
    When I go to the "This computer" page from the menu
    Then this computer backs up every day, and lists 1 backup
    When I click "Back up now"
    Then I see "Backed up."
    And the backups listed are all in the backup folder
    When I log out
    And I log in to the desktop app as {founder}
    Then I see the heading "Welcome, {founder}"
    # Closing the app signs everyone out.
    When I close the desktop app and open it again
    Then I land on "/login"
    When I log in to the desktop app as {founder}
    Then I see the heading "Welcome, {founder}"
