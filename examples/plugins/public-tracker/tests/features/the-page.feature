Feature: A tracker's page shows the community the work under way
  An administrator makes the page and puts it on another website. Anyone can
  open it there, with no account, and see the tasks as they are now.

  Background:
    Given I am logged in as the administrator
    And the plugin is turned on
    And the plugin's endpoint "Tasks for the tracker pages" is turned on
    When I create the initiative "Spring Gala"
    And I create a task for every one of these:
      | Subject           | Status      | Priority | Due Date   | Initiative  | Notes                |
      | Book the hall     | Done        | High     | 2027-02-10 | Spring Gala | Ask for the discount |
      | Find a caterer    | In Progress | High     | 2027-03-05 | Spring Gala |                      |
      | Print programs    | Open        | Low      | 2027-03-20 | Spring Gala |                      |
      | Plan the thanks   | Open        | Normal   |            | Spring Gala |                      |
      | Hire a magician   | Cancelled   | Low      | 2027-03-01 | Spring Gala |                      |
      | Call about a gift | Open        | High     | 2027-03-02 |             |                      |
    And I create a new Tracker:
      | Title                | Gala progress        |
      | Introduction         | Want to help? Call us. |
      | Only this initiative | Spring Gala          |
    And I give the tracker this MissionFlow's address

  Scenario: A board has a column for each status, and only what the tracker shows
    When I select "Published" on the tracker
    And I put the tracker's page on another website
    And a visitor opens the page
    Then the visitor sees "Want to help? Call us."
    And the visitor's page shows:
      | Planned         | Under way      | On hold | Done          |
      | Print programs  | Find a caterer |         | Book the hall |
      | Plan the thanks |                |         |               |
    And the visitor's card "Find a caterer" says "Due: Mar 5, 2027"
    And the visitor's browser was never sent "Hire a magician"
    And the visitor's browser was never sent "Call about a gift"
    And the visitor's browser was never sent "Ask for the discount"
    And the visitor's browser was never sent "High"

  Scenario: A roadmap lists tasks by the month they're due
    When I choose the layout "Roadmap" on the tracker
    And I select "Show priorities" on the tracker
    And I select "Published" on the tracker
    And I put the tracker's page on another website
    And a visitor opens the page
    Then the visitor's page shows:
      | February 2027 | March 2027     | No date yet     |
      | Book the hall | Find a caterer | Plan the thanks |
      |               | Print programs |                 |
    And the visitor's card "Find a caterer" says "Status: Under way"
    And the visitor's card "Find a caterer" says "Priority: High"

  Scenario: The same page follows the tracker, until it's no longer published
    When I put the tracker's page on another website
    And a visitor opens the page
    Then the visitor sees "This page isn't available right now."
    And the visitor's browser was never sent "Book the hall"
    When I select "Published" on the tracker
    And I select "Show notes" on the tracker
    And a visitor opens the page
    Then the visitor's card "Book the hall" says "Ask for the discount"
    When I deselect "Published" on the tracker
    And a visitor opens the page
    Then the visitor sees "This page isn't available right now."
    And the visitor's browser was never sent "Book the hall"

  Scenario: Two trackers make two pages
    When I select "Published" on the tracker
    And I put the tracker's page on another website
    And I create a new Tracker:
      | Title            | Everything finished |
      | Statuses to show | Done: Finished      |
    And I select "Published" on the tracker
    And I put the tracker's page on another website
    And a visitor opens the page "everything-finished.html"
    Then the visitor's page shows:
      | Finished      |
      | Book the hall |
    When a visitor opens the page "gala-progress.html"
    Then the visitor's page shows:
      | Planned         | Under way      | On hold | Done          |
      | Print programs  | Find a caterer |         | Book the hall |
      | Plan the thanks |                |         |               |
