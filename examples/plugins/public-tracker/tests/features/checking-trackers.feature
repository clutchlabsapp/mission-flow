Feature: Public Tracker checks each tracker before it is saved
  A page can only get its tasks from a full web address, and each status can
  have one column.

  Background:
    Given I am logged in as the administrator
    And the plugin is turned on

  Scenario: An address without https is refused
    Then MissionFlow refuses a new Tracker, saying "Enter an address that starts with https://":
      | Title               | Gala progress           |
      | MissionFlow address | http://flow.example.org |

  Scenario: A status listed twice is refused
    When I start a tracker "Gala progress" with these statuses:
      | Open: Planned |
      | open: To do   |
    Then the field "Statuses to show" says "List each status once"

  Scenario: The next tracker copies the address, without its path
    When I create a new Tracker:
      | Title               | Gala progress                  |
      | MissionFlow address | https://Flow.example.org/login |
    And I create a new Tracker:
      | Title | Roadmap |
    Then the tracker's "MissionFlow address" is "https://flow.example.org"

  Scenario: An initiative can't be deleted while a tracker is limited to it
    When I create the initiative "Spring Gala"
    And I create a new Tracker:
      | Title                | Gala progress |
      | Only this initiative | Spring Gala   |
    And I try to delete the initiative "Spring Gala"
    Then the initiative "Spring Gala" is still there
