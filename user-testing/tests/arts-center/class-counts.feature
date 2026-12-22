Feature: A course keeps its own numbers
  A course counts its students, its waitlist, its fees and its places left.
  The numbers follow each change, without anyone typing them in.

  Background:
    Given a new person, {ana}
    And a new person, {ben}
    And a new person, {cleo}
    And I am logged in as the education director
    When I create a new Course:
      | Course title    | Raku firing {n} |
      | Term            | Spring term     |
      | Teaching artist | Mei Tanaka      |
      | Room            | Ceramics studio |
      | Day and time    | Sun 2–5pm       |
      | Sessions        | 4               |
      | Capacity        | 2               |
      | Fee             | 120             |
      | Age range       | Adults          |
    Then the Course "Raku firing {n}" shows:
      | Enrolled       | 0 |
      | Waitlisted     | 0 |
      | Fees collected | 0 |
      | Places left    | 2 |
    When I log in as the front desk
    And I add every one of these students to the Course "Raku firing {n}":
      | Student | Status   | Discount applied | Paid amount |
      | {ana}   | Enrolled | 10               | 108         |
      | {ben}   | Enrolled | 0                | 120         |
      | {cleo}  | Waitlist |                  |             |
    Then the Course "Raku firing {n}" shows:
      | Enrolled       | 2   |
      | Waitlisted     | 1   |
      | Fees collected | 228 |
      | Places left    | 0   |

  Scenario: A student withdraws, and the first on the waitlist takes the place
    When I edit the Enrollment "{ana} – Raku firing {n}":
      | Status | Withdrawn |
    Then the Course "Raku firing {n}" shows:
      | Enrolled       | 1   |
      | Waitlisted     | 1   |
      | Fees collected | 120 |
      | Places left    | 1   |
    When I edit the Enrollment "{cleo} – Raku firing {n}":
      | Status           | Enrolled |
      | Discount applied | 10       |
      | Paid amount      | 108      |
    Then the Course "Raku firing {n}" shows:
      | Enrolled       | 2   |
      | Waitlisted     | 0   |
      | Fees collected | 228 |
      | Places left    | 0   |
    When I log in as the education director
    And I open the "Course fill" view
    Then the view shows for "Raku firing {n}":
      | Enrolled       | 2   |
      | Waitlisted     | 0   |
      | Fees collected | 228 |
      | Places left    | 0   |

  Scenario: An enrollment is deleted outright, and the course stops counting it
    When I log in as the admin
    And I remove the Enrollment "{ben} – Raku firing {n}"
    And I log in as the front desk
    Then the Course "Raku firing {n}" shows:
      | Enrolled       | 1   |
      | Waitlisted     | 1   |
      | Fees collected | 108 |
      | Places left    | 1   |
    When I edit the Enrollment "{cleo} – Raku firing {n}":
      | Status           | Enrolled |
      | Discount applied | 0        |
      | Paid amount      | 120      |
    Then the Course "Raku firing {n}" shows:
      | Enrolled       | 2   |
      | Waitlisted     | 0   |
      | Fees collected | 228 |
      | Places left    | 0   |
    When I log in as the education director
    And I open the "Course fill" view
    Then the view shows for "Raku firing {n}":
      | Enrolled       | 2   |
      | Waitlisted     | 0   |
      | Fees collected | 228 |
      | Places left    | 0   |
