Feature: An administrator changes the referral form
  They add a question, a counselor answers it, and later they take it off.

  Scenario: A new question is asked, answered and taken off again
    Given a new person, {youth}
    And a new relative of {youth}'s, {guardian}
    And I am logged in as the admin
    When I add the question "How soon do they need a mentor?" to the "Youth referral" form, with the choices "This week, This month, No hurry"
    And I fill in the "Youth referral" form as a visitor:
      | Young person's first name       | {youth.first}                              |
      | Young person's last name        | {youth.last}                               |
      | Grade                           | 7                                          |
      | Guardian's first name           | {guardian.first}                           |
      | Guardian's last name            | {guardian.last}                            |
      | Guardian's phone                | (312) 555-0142                             |
      | Why are you referring them?     | Would enjoy time with an adult they trust. |
      | How soon do they need a mentor? | This month                                 |
    And I log in as the program manager
    And I open the "Youth referral" entry from {youth}
    Then the entry answers "How soon do they need a mentor?" with "This month"
    When I log in as the admin
    And I remove the last question from the "Youth referral" form
    Then the "Youth referral" form asks "Why are you referring them?"
    And the "Youth referral" form doesn't ask "How soon do they need a mentor?"
