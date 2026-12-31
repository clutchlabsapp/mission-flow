Feature: Formatting an email with the editor's buttons
  The buttons above a message box add markdown for someone who doesn't know
  it. Selected words are wrapped and stay selected, so a second button can
  wrap them too, and pressing a button again takes it off. A link takes the
  selected words as its words and puts the cursor where its address goes.

  Scenario: A thank-you note with bold, italic, a link and a list, sent as it looks
    Given a new person, {giver}
    And I am logged in as the development staff
    And I create a new Supporter, {giver}
    And I open the Person "{giver}"
    When I start an email from the open record
    And I type "Thank you for your gift" in the message
    And I select "your gift" in the message and click "Bold"
    Then the message reads "Thank you for **your gift**", with "your gift" selected
    When I click "Italic" above the message
    Then the message reads "Thank you for ***your gift***", with "your gift" selected
    When I click "Italic" above the message
    Then the message reads "Thank you for **your gift**", with "your gift" selected
    When I type " Read our news" at the end of the message
    And I select "our news" in the message and click "Link"
    Then the message reads "Thank you for **your gift** Read [our news]()", with the cursor where the address goes
    When I type "https://example.org/news" where the cursor is
    And I type "\nCans\nRice" at the end of the message
    And I select "Cans\nRice" in the message and click "Bulleted list"
    Then the message reads "Thank you for **your gift** Read [our news](https://example.org/news)\n- Cans\n- Rice", with "- Cans\n- Rice" selected
    And the preview shows "your gift" in bold, "our news" linking to "https://example.org/news", and a list of "Cans" and "Rice"
    When I send the email with the subject "Thank you {n}"
    Then the email "Thank you {n}" is listed on the open record
