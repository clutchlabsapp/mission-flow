Feature: Another tool gets an API token
  A token lets another tool read what one person may read, and nothing more,
  until it expires, is paused or is taken away.

  Scenario: A token acts as the program manager, and stops when it is paused or revoked
    Given I am logged in as the admin
    When I create a new API token, "Funder report {n}", that acts as the program manager until in 90 days
    Then the token is shown once, and never again
    And the tool can read youth profiles, such as "Johnson"
    And the tool gets the answer 200 from "/api/events?after=0&limit=10"
    And the tool gets the answer 403 from "/api/admin/users"
    And a tool with the wrong token gets the answer 401 from "/api/records/youthProfile"
    When I clear the tick that makes the token active
    Then the tool gets the answer 401 from "/api/records/youthProfile"
    When I add the tick that makes the token active
    Then the tool gets the answer 200 from "/api/records/youthProfile"
    When I remove the token with "Revoke"
    Then the tool gets the answer 401 from "/api/records/youthProfile"
