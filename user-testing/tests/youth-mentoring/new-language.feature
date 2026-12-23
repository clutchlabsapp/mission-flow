Feature: An administrator adds a language of their own
  They write one word by hand and the rest in a spreadsheet, and a
  coordinator reads the app in it. Words typed while others are being saved
  are not lost.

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
  Scenario: Words typed during a slow save are kept
    Given a new copy of MissionFlow just for this test
    And I am logged in as the admin
    When I open the languages
    And I add the language Swahili
    And I go to write the words for "Swahili"
    And I enter "Watu" for "People", and mark it checked
    And I type "Ondoa {title}" for "nav.unpin", and "Nyumbani" for "nav.page.home"
    And I change "nav.unpin" to "Bandua {title}" and "org.object.person.labelPlural" to "Wote" while the words are being saved
    Then "nav.unpin" still says "Bandua {title}", and "org.object.person.labelPlural" says "Wote"
    And I'm warned that leaving would lose them
    When I save the words
    And I open the translations of "sw" again
    Then "nav.unpin" still says "Bandua {title}", and "org.object.person.labelPlural" says "Wote"
    And "nav.page.home" says "Nyumbani"
    When I type "Ondoa {title}" for "nav.unpin", and "Nyumba" for "nav.page.home"
    And I change "nav.unpin" to "Bandua {title}" and "nav.page.home" to "Nyumbani" while the words are being saved
    Then "nav.unpin" still says "Bandua {title}", and "nav.page.home" says "Nyumbani"
    When I save the words
    And I open the translations of "sw" again
    Then "nav.unpin" still says "Bandua {title}", and "nav.page.home" says "Nyumbani"
