Feature: Views filter on choices picked from a list, and group by owner
  A filter on a field with choices offers those choices, so nobody has to
  guess how a value is spelled: a picklist's own choices, and Yes or No for
  a tick box. A view can be summarized by who owns each record.

  Scenario: A view of women who can be contacted, filtered on lists
    Given a new person with a surname no one else has, {ana}
    And a new relative of {ana}'s, {ben}
    And a new relative of {ana}'s, {cleo}
    And I am logged in as the admin
    When I create a new Person for every one of these:
      | First Name   | Last Name   | Email        | Gender | Type      |
      | {ana.first}  | {ana.last}  | {ana.email}  | Woman  | Supporter |
      | {ben.first}  | {ben.last}  | {ben.email}  | Man    | Supporter |
      | {cleo.first} | {cleo.last} | {cleo.email} | Woman  | Volunteer |
    Then a filter on the Person field "Gender" that "equals" offers:
      | Woman             |
      | Man               |
      | Non-binary        |
      | Another gender    |
      | Prefer not to say |
    And a filter on the Person field "Do Not Contact" that "equals" offers:
      | Yes |
      | No  |
    When I make a view of Person called "Women to call {n}", showing "Full Name, Email, Gender, Type", where:
      | Field          | Operator | Value      |
      | Last Name      | contains | {ana.last} |
      | Gender         | equals   | Woman      |
      | Do Not Contact | equals   | No         |
    And I open the "Women to call {n}" view
    # By email: two made-up people can share a name.
    Then the view lists every one of these:
      | {ana.email}  |
      | {cleo.email} |
    And the view lists none of these:
      | {ben.email} |

  # Each task is listed under its owner, not only counted.
  Scenario: Tasks summarized by who owns them
    Given I am logged in as the intake coordinator
    When I create a new Task:
      | Subject | Call the church {n} |
      | Status  | Open                |
    And I log in as the admin
    And I create a new Task:
      | Subject | Order the boxes {n} |
      | Status  | Open                |
    And I make a view of Task called "Tasks by owner {n}", showing "Subject, Status", grouped by "Owner", where:
      | Field   | Operator | Value |
      | Subject | contains | {n}   |
    And I open the "Tasks by owner {n}" view
    Then the view lists "Call the church {n}" under "Grace Kim"
    And the view lists "Order the boxes {n}" under "Administrator"
