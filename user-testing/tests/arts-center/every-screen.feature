Feature: The app reads well in English and in a second language
  The list of screens comes from the app itself, so a new screen fails this
  test until it is added to tests/steps/every-screen.ts.

  @english-only
  Scenario: All the app's screens open in both languages, with no English left over
    Given a new copy of MissionFlow just for this test
    And a new person, {someone}
    And a new person, {relative}
    And I am logged in as the admin
    When I open the languages and let people choose the run's second language
    And I create a new Supporter, {someone}
    And I create a new Supporter, {relative}
    And I add {relative} as {someone}'s "Sibling"
    Then every screen opens in English with no errors, its tab naming it
    When I choose the second language on my account
    Then every screen opens in the second language with none of the app's words in English
