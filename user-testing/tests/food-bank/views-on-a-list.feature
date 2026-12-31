Feature: Choosing the view a list opens on
  A list opens on the view someone used last. Pinning a view makes the list
  open on it every time, until it is unpinned, and the pin is kept on the
  person's account, not in one browser. Edit view and New view sit beside
  the view picker, so everything about views is in one place.

  Scenario: A pinned view is the one the list opens on, until it is unpinned
    Given I am logged in as the admin
    When I make a table view of Task called {early}
    And I make a table view of Task called {late}
    And I open the Task list
    Then Edit view and New view sit beside the view picker
    When I choose the view {early}
    And I pin the view
    And I choose the view {late}
    And I open the Task list again
    Then the list shows the view {early}, pinned
    When I unpin the view
    And I choose the view {late}
    And I open the Task list again
    Then the list shows the view {late}, not pinned

  Scenario: A pinned view follows me to a new browser
    Given I am logged in as the admin
    When I make a table view of Task called {mine}
    And I open the Task list
    And I choose the view {mine}
    And I pin the view
    And I sign in again on a new browser as the admin
    And I open the Task list
    Then the list shows the view {mine}, pinned
