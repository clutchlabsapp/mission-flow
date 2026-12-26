Feature: The "Public trackers" screen shows what anyone could see, and makes the page
  Task subjects are often written for staff, so an administrator checks the
  list before the page goes on a website.

  Background:
    Given I am logged in as the administrator
    And the plugin is turned on

  Scenario: The list is what the page would show
    When I create a task for every one of these:
      | Subject        | Status      | Due Date   | Notes            |
      | Find a caterer | In Progress | 2027-03-05 | Two quotes so far |
      | Print programs | Open        |            |                  |
      | Old idea       | Cancelled   |            |                  |
    And I create a new Tracker:
      | Title | Gala progress |
    And I open the plugin's screen "pages"
    And I choose "Gala progress" from "Tracker"
    Then I see "This tracker isn't published."
    And I see "Fill in MissionFlow address on the tracker first."
    And the screen lists:
      | Task           | Status    | Due        |
      | Find a caterer | Under way | 2027-03-05 |
      | Print programs | Planned   |            |

  Scenario: With no trackers yet, the screen says what one is
    When I open the plugin's screen "pages"
    Then I see "A tracker is a web page that shows some of your tasks to anyone who opens it."
