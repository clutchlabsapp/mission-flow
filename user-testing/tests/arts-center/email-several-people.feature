Feature: Staff email several people at once, from the right address
  An email from a record can go to several people, with copies and blind
  copies. Who it can be from is set in Setup › Email: shared From addresses
  for some profiles, and sending as oneself.

  Scenario: The development director thanks a donor from the giving address, copying the board
    Given a new copy of MissionFlow that keeps the email it sends
    And a new person with a surname no one else has, {donor}
    And a new person with a surname no one else has, {spouse}
    And a new person with a surname no one else has, {board}
    And I am logged in as the admin
    When I add the From address "giving@arts.example.org", named "Riverside Giving", sent through "Arts center", for the "Development" profile
    And I create a new Supporter, {donor}
    And I create a new Supporter, {spouse}
    And I create a new Supporter, {board}
    # The front desk can't use the giving address.
    And I log in as the front desk
    And I open the Person "{donor}"
    And I start an email from the open record
    Then I can send it from:
      | Riverside Arts Center <hello@arts.example.org> |
    When I log in as the development director
    And I open the Person "{donor}"
    And I start an email from the open record
    Then I can send it from:
      | Riverside Arts Center <hello@arts.example.org>  |
      | Riverside Giving <giving@arts.example.org>      |
    When I send it from "giving@arts.example.org"
    And I add {spouse} to To, found by their surname
    And I type "family-{n}@example.net" in To
    And I take "family-{n}@example.net" out of To
    And I add {board} to Cc, found by their surname
    And I type "treasurer-{n}@example.org" in Bcc
    And I write the subject "Thank you, {donor.first} {n}" and a short message
    And I send it
    Then the open record's email "Thank you, {donor.first} {n}" shows:
      | From | giving@arts.example.org            |
      | To   | {donor.email}, {spouse.email}      |
      | Cc   | {board.email}                      |
      | Bcc  | treasurer-{n}@example.org          |
    And the email "Thank you, {donor.first} {n}" went out as:
      | From | giving@arts.example.org       |
      | To   | {donor.email}, {spouse.email} |
      | Cc   | {board.email}                 |
      | Bcc  | treasurer-{n}@example.org     |

  Scenario: The education director sends as herself once the account allows it
    Given a new copy of MissionFlow that keeps the email it sends
    And a new person, {parent}
    And I am logged in as the admin
    When I let the "Education" profile send as themselves through "Arts center"
    And I create a new Supporter, {parent}
    And I log in as the education director
    And I open the Person "{parent}"
    And I start an email from the open record
    Then I can send it from:
      | Riverside Arts Center <hello@arts.example.org> |
      | Priya Nair <priya@arts.example.org>            |
    When I send it from "priya@arts.example.org"
    And I write the subject "About the spring class {n}" and a short message
    And I send it
    Then the email "About the spring class {n}" went out as:
      | From | priya@arts.example.org |
      | To   | {parent.email}         |

  Scenario: A person's second address is offered, and an email to it is kept on their record
    Given a new copy of MissionFlow that keeps the email it sends
    And a new person with a surname no one else has, {member}
    And I am logged in as the front desk
    When I create a new Person:
      | First Name      | {member.first}         |
      | Last Name       | {member.last}          |
      | Email           | {member.email}         |
      | Alternate Email | work-{n}@example.org   |
      | Type            | Supporter              |
    And I start an email from the open record
    Then typing "{member.last}" in To offers "work-{n}@example.org", as their "Alternate Email"
    When I take "{member.email}" out of To
    Then Send is off, as To has nobody in it
    When I add "work-{n}@example.org" to To, found by typing "work-{n}"
    And I write the subject "Your membership card {n}" and a short message
    And I send it
    Then the email "Your membership card {n}" went out as:
      | From | hello@arts.example.org |
      | To   | work-{n}@example.org   |
    And search finds 1 Interaction called "Your membership card {n}"
