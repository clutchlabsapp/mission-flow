Feature: An administrator rebrands the center
  They change the app's name, colours and logo, and reword a block on the
  front desk's home page. Then the board changes its mind, and it all goes back.

  Scenario: The new look shows to everyone, and can be put back
    Given I am logged in as the admin
    When I go to the "Overview" page from the menu
    Then I see the heading "Setup"
    And the overview counts at least 5 users
    And I see the heading "Recent setup changes"
    When I go to the "Branding" page from the menu
    And I note the name and colours the app has now
    And I fill in the app's name as "Lantern Arts {n}" and choose the "Plum" colours
    And I save the branding
    And I add a logo
    And I edit the title of "Waitlisted students by course" on the "Front desk" home page to "Waiting for a place"
    And I log out
    Then the sign-in page has the name "Lantern Arts {n}" and the new logo
    When I log in as the front desk
    Then I see the heading "Waiting for a place"
    And I don't see the heading "Waitlisted students by course"
    When I log in as the admin
    And I edit the title of "Waitlisted students by course" on the "Front desk" home page to ""
    And I go to the "Branding" page from the menu
    And I remove the logo
    And I fill in the name and colours the app had before
    And I save the branding
    And I log out
    Then the sign-in page has the name and logo it had before
