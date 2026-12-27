Feature: A plugin's public pages
  The Grant Tracking plugin offers public web pages. Each stays off until an
  administrator turns it on at an address, and one can be the front page that
  visitors who aren't signed in see.

  Scenario: An administrator puts a plugin's page on the web, makes it the front page, and takes it down
    Given a new copy of MissionFlow with the Grant Tracking plugin turned off
    And I am logged in as the admin
    When I open the address "/admin/plugins"
    And I click "Turn on" for the plugin "Grant Tracking"
    And I create a new Funder for every one of these:
      | Name                  |
      | Harbor Foundation {n} |
    And I turn on the page "Our funders" of the plugin "Grant Tracking" at "/thank-you"
    And I log out
    And I visit the public page "/thank-you"
    Then the public page shows "Thank you to our funders" and "Harbor Foundation {n}"
    # With no front page, someone who isn't signed in is asked to sign in.
    When I visit the address "/"
    Then I land on "/login"
    When I log in as the admin
    And I make the page "Our funders" of the plugin "Grant Tracking" the front page
    And I log out
    And I visit the public page "/"
    Then the public page shows "Thank you to our funders" and "Harbor Foundation {n}"
    When I follow the public page's link "Sign in"
    Then I land on "/login"
    # Signed in, / is MissionFlow's home as always.
    When I log in as the admin
    And I turn off the page "Our funders" of the plugin "Grant Tracking"
    And I log out
    And I visit the address "/thank-you"
    Then I land on "/login"
    When I visit the address "/"
    Then I land on "/login"

  Scenario: A plugin page's script can't read MissionFlow as the person who opens it
    Given a new copy of MissionFlow with the Grant Tracking plugin turned off
    And I am logged in as the admin
    When I open the address "/admin/plugins"
    And I click "Turn on" for the plugin "Grant Tracking"
    And I turn on the page "Grant news" of the plugin "Grant Tracking" at "/grant-news"
    And I visit the public page "/grant-news"
    Then the public page shows "The script ran." and "The app's data stayed out of reach."
