Feature: Rough edges smoothed over
  Small things that got in the way: a help bubble that stayed open on a
  phone, a Copy button that did nothing without https, a person turned off
  by one slip, a Save button far above the end of a long editor, puzzling
  words on the first group, no way to My account on a phone, a change in
  Setup › Objects that looked saved but wasn't, a slow list that sat blank,
  and a sign-in code box Bitwarden couldn't fill.

  Scenario: A help bubble closes when you tap away from it
    Given I am logged in as the admin
    When I open the help for views on the Household list
    And I tap the page's heading
    Then no help bubble is open

  Scenario: Copy works on a page served without https
    Given I am logged in as the admin
    When I start a new Office 365 email account on a page without clipboard access
    And I copy the redirect address
    Then the screen says it copied the redirect address, and the clipboard holds it

  Scenario: Turning someone off asks first
    Given I am logged in as the admin
    And there is a user {temp}
    When I untick Active for {temp} and cancel
    Then {temp} is still active
    When I untick Active for {temp} and confirm
    Then {temp} is turned off

  Scenario: Every editor can be saved from its foot as well as its top
    Given I am logged in as the admin
    Then each of these editors has its Save button at the top and at the bottom:
      | Profiles     |
      | Objects      |
      | Layouts      |
      | Views        |
      | Dashboards   |
      | Forms        |
      | Home pages   |
      | Sidebars     |
      | Groups       |
      | Branding     |
      | Languages    |
      | Translations |
      | Record edit  |
    When I save a profile with the Save button at its foot
    Then the foot of the profile says it saved

  Scenario: The first group says why nothing can go inside it yet
    Given I am logged in as the admin
    When I start the first group, before there are any others
    Then it says there are no other groups yet, rather than that none can go inside

  Scenario: My account can be reached on any screen size
    Given I am logged in as the admin
    When I open My account
    Then I am on My account

  Scenario: A change in Setup › Objects says it still needs saving
    Given I am logged in as the admin
    When I change the label of "Household name" on the "Household" object and apply it
    Then a bar stays in view saying the object's changes aren't saved yet
    When I discard the changes from that bar
    Then the bar is gone and "Household name" has its old label

  Scenario: A slow list says it is loading
    Given I am logged in as the admin
    When the Household list is slow to load
    Then it says Loading until the list arrives

  Scenario: The sign-in code box can be filled by a password manager
    When I reach the step that asks for the code from my authenticator
    Then the code box is one a password manager such as Bitwarden can fill
