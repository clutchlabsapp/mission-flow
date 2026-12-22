Feature: A new member's paperwork
  Visitors join online and get a confirmation email. The front desk signs a
  family up, keeps the PDF of their Join entry in the member's files, and
  prints the day's other joins as one PDF for the paper folder.

  Scenario: A family's paperwork is filed, and the day's other joins are printed
    Given a new person, {parent}
    And a new relative of {parent}'s, {sister}
    And a new relative of {parent}'s, {brother}
    And a new person, {neighbor}
    And a new person, {patron}
    When I fill in the "Join or renew" form as a visitor:
      | First name                    | {parent.first}                                      |
      | Last name                     | {parent.last}                                       |
      | Email                         | {parent.email}                                      |
      | Phone                         | {parent.phone}                                      |
      | Plan                          | Family                                              |
      | Household members             | Name: {sister}, Age: 8; Name: {brother}, Age: 13 |
      | Renew automatically each year | yes                                                 |
    And I fill in the "Join or renew" form as a visitor:
      | First name | {neighbor.first} |
      | Last name  | {neighbor.last}  |
      | Email      | {neighbor.email} |
      | Plan       | Individual       |
    And I fill in the "Join or renew" form as a visitor:
      | First name | {patron.first} |
      | Last name  | {patron.last}  |
      | Email      | {patron.email} |
      | Plan       | Patron         |
    And I log in as the admin
    Then the send log has "Welcome to Riverside Arts Center" to {parent}
    And the send log has "Welcome to Riverside Arts Center" to {neighbor}
    And the send log has "Welcome to Riverside Arts Center" to {patron}
    When I log in as Sam Okafor
    And I create a new Family membership from the "Join or renew" entry from {parent}, with {sister} and {brother}
    And I save the "Join or renew" entry from {parent} as a PDF in the files of the Member "{parent.last} family"
    Then the PDF is in the files of the Member "{parent.last} family"
    When I save the "Join or renew" entries from {neighbor} and {patron} as one PDF
    Then the PDF has 2 pages
