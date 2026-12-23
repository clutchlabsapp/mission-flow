Feature: A household keeps its first site and last pounds
  A household's page names the site of its first visit and the pounds from
  its last, going by the date of each visit, not by when it was typed in.

  Scenario: Visits arrive out of order, and one comes from an old paper log
    Given a new person, {contact}
    And a new person, {waiting}
    And I am logged in as the intake coordinator
    When I create a new Program Participant, {contact}
    And I create a new Program Participant, {waiting}
    And I create a new Household for every one of these:
      | Household name      | Primary contact | Adults | Children | Seniors | Zip code | Income band | Eligibility date |
      | {contact} household | {contact}       | 2      | 1        | 0       | 60644    | Low         | 13 months ago    |
      | {waiting} household | {waiting}       | 1      | 0        | 0       | 60612    | Low         | 20 days ago      |
    # A count of nothing is 0. A first or last of nothing is a dash.
    Then the Household "{waiting} household" shows:
      | First site       | — |
      | Last pounds      | — |
      | Visits this year | 0 |
      | Pounds this year | 0 |
    When I log in as the pantry volunteer
    And I give the "{contact} household" food on every one of these visits:
      | Visit        | Date        | Site          | Pounds | Items |
      | second visit | 30 days ago | Mobile pantry | 41     | 12    |
      | first visit  | 60 days ago | Main pantry   | 52     | 16    |
    And I log in as the intake coordinator
    Then the Household "{contact} household" shows:
      | First site  | Main pantry |
      | Last pounds | 41          |
    And the household's "Visits this year" counts the visits I recorded for this year
    When I log in as the pantry volunteer
    And I give the "{contact} household" food on every one of these visits:
      | Visit         | Date  | Site                    | Pounds | Items |
      | today's visit | today | Grace Fellowship pantry | 47     | 11    |
    And I log in as the intake coordinator
    Then the Household "{contact} household" shows:
      | First site  | Main pantry |
      | Last pounds | 47          |
    And the household's "Visits this year" counts the visits I recorded for this year
    When I log in as the pantry volunteer
    And I give the "{contact} household" food on every one of these visits:
      | Visit           | Date        | Site                    | Pounds | Items |
      | paper log visit | 90 days ago | Grace Fellowship pantry | 39     | 9     |
    And I log in as the intake coordinator
    Then the Household "{contact} household" shows:
      | First site  | Grace Fellowship pantry |
      | Last pounds | 47                      |
    And the household's "Visits this year" counts the visits I recorded for this year
    When I log in as the development staff
    Then the Household "{contact} household" shows:
      | First site  | Grace Fellowship pantry |
      | Last pounds | 47                      |
