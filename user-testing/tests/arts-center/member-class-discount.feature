Feature: A member signs up for a class at a discount
  The front desk sells a membership and enrolls the member at their plan's
  discount in one visit. The education director sees the course fill up.

  Scenario: A family joins online, then enrolls two children at the member price
    Given a new person, {parent}
    And a new relative of {parent}'s, {sister}
    And a new relative of {parent}'s, {brother}
    When I fill in the "Join or renew" form as a visitor:
      | First name        | {parent.first}                                      |
      | Last name         | {parent.last}                                       |
      | Email             | {parent.email}                                      |
      | Phone             | {parent.phone}                                      |
      | Plan              | Family                                              |
      | Household members | Name: {sister}, Age: 9; Name: {brother}, Age: 15 |
    And I log in as the education director
    And I open the "Enrollments by course" view
    And I log in as the front desk
    And I open the "Join or renew" entry from {parent}
    And I create a new Group:
      | Name | {parent.last} household |
      | Type | Family                  |
    And I create a new Supporter, {parent}, in the group "{parent.last} household"
    And I create a new Program Participant, {sister}, in the group "{parent.last} household"
    And I create a new Program Participant, {brother}, in the group "{parent.last} household"
    And I create a new Member:
      | Member name | {parent.last} family |
      | Person      | {parent}             |
      | Plan        | Family               |
      | Start date  | today                |
      | End date    | in 12 months         |
      | Status      | Active               |
      | Auto-renew  | yes                  |
    # A family pays 120, and 15 more for each person.
    And I create a new Transaction:
      | Direction      | Incoming |
      | Amount         | 150      |
      | Stage          | Received |
      | Date           | today    |
      | Method         | Check    |
      | Person         | {parent} |
      | Revenue source | Dues     |
    Then I see "$150.00"
    When I choose the status "Member created" for the "Join or renew" entry from {parent}
    And I create a new Enrollment:
      | Enrollment       | {sister} – Hip-hop dance |
      | Course           | Hip-hop dance            |
      | Student          | {sister}                 |
      | Member           | {parent.last} family     |
      | Status           | Enrolled                 |
      | Discount applied | 10                       |
      | Paid amount      | 108                      |
    Then the record shows:
      | Paid amount | 108 |
    When I create a new Enrollment:
      | Enrollment       | {brother} – Digital illustration |
      | Course           | Digital illustration             |
      | Student          | {brother}                        |
      | Member           | {parent.last} family             |
      | Status           | Enrolled                         |
      | Discount applied | 10                               |
      | Paid amount      | 180                              |
    Then the record shows:
      | Paid amount | 180 |
    When I create a new Transaction:
      | Direction      | Incoming   |
      | Amount         | 288        |
      | Stage          | Received   |
      | Date           | today      |
      | Method         | Card       |
      | Person         | {parent}   |
      | Revenue source | Class fees |
    And I log in as the education director
    Then the "Enrollments by course" view has changed since I first opened it:
      | Group                | Records |
      | Hip-hop dance        | 1       |
      | Digital illustration | 1       |

  Scenario Outline: An adult joins at the desk on the <plan> plan and takes a class
    Given a new person, {member}
    And I am logged in as the education director
    When I open the "Enrollments by course" view
    And I log in as the front desk
    And I create a new Supporter, {member}
    And I create a new Member:
      | Member name | {member}     |
      | Person      | {member}     |
      | Plan        | <plan>       |
      | Start date  | today        |
      | End date    | in 12 months |
      | Status      | Active       |
      | Auto-renew  | no           |
    And I create a new Transaction:
      | Direction      | Incoming |
      | Amount         | <dues>   |
      | Stage          | Received |
      | Date           | today    |
      | Method         | <method> |
      | Person         | {member} |
      | Revenue source | Dues     |
    And I create a new Enrollment:
      | Enrollment       | {member} – Wheel throwing basics |
      | Course           | Wheel throwing basics            |
      | Student          | {member}                         |
      | Member           | {member}                         |
      | Status           | Enrolled                         |
      | Discount applied | <discount>                       |
      | Paid amount      | <paid>                           |
    Then the record shows:
      | Paid amount | <paid> |
    When I create a new Transaction:
      | Direction      | Incoming   |
      | Amount         | <paid>     |
      | Stage          | Received   |
      | Date           | today      |
      | Method         | Card       |
      | Person         | {member}   |
      | Revenue source | Class fees |
    And I log in as the education director
    Then the "Enrollments by course" view has changed since I first opened it:
      | Group                 | Records |
      | Wheel throwing basics | 1       |

    Examples:
      | plan       | dues | method | discount | paid |
      | Individual | 60   | Cash   | 10       | 198  |
      | Patron     | 250  | Card   | 20       | 176  |

  Scenario: A member waits for a place in a full course, and pays nothing yet
    Given a new person, {member}
    And a new person, {early}
    And I am logged in as the education director
    When I create a new Course:
      | Course title    | Mosaic for two {n} |
      | Term            | Spring term        |
      | Teaching artist | Mei Tanaka         |
      | Room            | Ceramics studio    |
      | Sessions        | 6                  |
      | Capacity        | 1                  |
      | Fee             | 150                |
    And I log in as the front desk
    And I create a new Member for every one of these people:
      | Person   | Plan       |
      | {early}  | Individual |
      | {member} | Individual |
    And I add every one of these students to the Course "Mosaic for two {n}":
      | Student  | Member   | Status   | Discount applied | Paid amount |
      | {early}  | {early}  | Enrolled | 10               | 135         |
      | {member} | {member} | Waitlist |                  |             |
    Then the Course "Mosaic for two {n}" shows:
      | Enrolled       | 1   |
      | Waitlisted     | 1   |
      | Places left    | 0   |
      | Fees collected | 135 |
    When I log in as the education director
    And I open the "Waitlisted students by course" view
    Then the view lists "{member}" under "Mosaic for two {n}"
