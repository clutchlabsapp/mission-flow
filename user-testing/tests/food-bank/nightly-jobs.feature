Feature: An administrator checks the nightly jobs
  They look over the jobs that run by themselves, run one early, change when
  it runs, and put it back.

  Background:
    Given I am logged in as the admin
    When I go to the "Scheduled jobs" page from the menu
    Then the job "Clean up" runs "Every hour"

  Scenario: The clean-up runs now, is paused, and goes again
    Then the jobs include every one of these, and none has failed:
      | Send email              |
      | Recount roll-ups        |
      | Nightly roll-up recount |
      | Clean up                |
    And the jobs follow a time zone
    When I click "Run now" for the job "Clean up"
    Then the jobs page says "Clean up will run in a moment."
    And the job "Clean up" finishes, and says how long it took
    When I click "Pause" for the job "Clean up"
    Then the jobs page says "Clean up is paused."
    And the job "Clean up" is paused
    When I click "Resume" for the job "Clean up"
    Then the jobs page says "is running on its schedule again"
    And the job "Clean up" is not paused

  Scenario Outline: The clean-up moves to <schedule>, then back to its own schedule
    When I choose every <how often> starting at "<start>" for the job "Clean up"
    Then the jobs page says "Clean up's schedule is saved."
    And the job "Clean up" runs "<schedule>"
    And the job "Clean up" runs "Changed from every hour"
    When I click "Schedule" for the job "Clean up"
    And I click "Use its own schedule"
    Then the jobs page says "is back on its own schedule"
    And the job "Clean up" runs only "Every hour"

    Examples:
      | how often  | start            | schedule                    |
      | 1 days     | 2026-12-01T04:20 | Daily at 04:20              |
      | 7 days     | 2026-12-02T02:45 | Wednesdays at 02:45         |
      | 3 days     | 2026-12-01T02:45 | Every 3 days at 02:45       |
      | 15 minutes | 2026-12-01T09:05 | Every 15 minutes, from 09:05 |
