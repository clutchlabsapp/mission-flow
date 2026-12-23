Feature: An administrator adds a language of their own
  They write one word by hand and the rest in a spreadsheet, and a
  coordinator reads the app in it. Nothing can be typed while words
  are being saved, so none are lost.

  @english-only
  Scenario: Swahili is added, translated and read
    Given a new copy of MissionFlow just for this test
    And I am logged in as the admin
    When I open the languages
    Then English is complete, and can't be switched off
    And "Spanish" isn't offered yet
    When I add the language Arabic, which reads right to left
    Then I'm told it reads "right to left"
    When I remove Arabic, and add Swahili
    Then "Swahili" has 0 words written, of more than 100
    When I go to write the words for "Swahili"
    And I enter "Watu" for "People", and mark it checked
    Then leaving "{title}" out of "Unpin {title}" is pointed out
    When I fill in "Nyumbani" for "Home" in the exported spreadsheet, and read it back in
    Then I'm told 1 word was read and 1 row was skipped
    When I save the words
    And I open the languages and let people choose "Swahili"
    Then "Swahili" has 2 words written, of more than 100
    When I log in as the recruitment coordinator
    And I open the address "/account"
    Then the browser has fetched the words 0 times
    When I choose the language "Swahili" on my account
    Then the menu says "Nyumbani"
    When I open the address "/o/person"
    Then I see the heading "Watu"
    When I open the address "/account"
    Then the menu says "Nyumbani"
    And the browser has fetched the words 1 time
    When I choose the organization's language on my account
    Then the menu says "Home"

  @english-only
  Scenario: Words can't be changed while they are being saved
    Given a new copy of MissionFlow just for this test
    And I am logged in as the admin
    When I open the languages
    And I add the language Swahili
    And I go to write the words for "Swahili"
    And I type "Ondoa {title}" for "Unpin {title}"
    And I save the words, and nothing can be changed until they are saved
    And I type "Bandua {title}" for "Unpin {title}"
    And I save the words
    And I open the translations of "sw" again
    Then "Unpin {title}" is written as "Bandua {title}"
