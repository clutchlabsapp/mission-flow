Feature: Staff comment on a person and attach files
  A comment can mention someone else, and shows on their page too. People who
  may only read a person can answer, but can't change the files.

  Scenario: A comment and two files are added, read by a specialist, and removed
    Given a new person with a surname no one else has, {volunteer}
    And a new person with a surname no one else has, {reference}
    And I am logged in as the program manager
    When I create a new Supporter, {reference}
    And I create a new Volunteer, {volunteer}
    Then I see "No comments yet."
    When I enter the comment "Spoke today, very keen. Knows" and mention {reference}
    Then the comment "Spoke today, very keen" is by "Nadia Brooks" and links to {reference}
    When I add a photo, "badge-{n}.png", and a note, "call-notes-{n}.txt", to the files
    Then the files list "badge-{n}.png" and "call-notes-{n}.txt", by "Nadia Brooks"
    And the photo "badge-{n}.png" opens in the viewer and downloads
    When I click the mention of {reference} in the comment "Spoke today, very keen"
    Then I see the heading "{reference}"
    And the comment "Spoke today, very keen" says it "mentioned this on" the page of {volunteer}
    When I log in as Jamal Reed
    And I open the Person "{volunteer}"
    Then I see "Spoke today, very keen"
    And I can't delete the comment "Spoke today, very keen"
    And the files list "badge-{n}.png" but can't be added to or removed
    When I enter the comment "Thanks, I will follow up ({n})"
    Then I can delete the comment "Thanks, I will follow up ({n})"
    When I log in as the program manager
    And I open the Person "{volunteer}"
    And I remove the comment "Spoke today, very keen"
    And I remove the file "badge-{n}.png"
    And I remove the file "call-notes-{n}.txt"
    And I open the Person "{volunteer}"
    Then I see "Thanks, I will follow up ({n})"
    And I don't see "Spoke today, very keen"
    And there are no files
