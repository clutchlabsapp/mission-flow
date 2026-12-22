Feature: Building and filling a term
  The education director sets up next term's courses. The public registers
  online, the front desk turns each registration into an enrollment, and the
  director moves a waiting student in when someone cancels.

  Scenario: Two courses overfill, a place opens in each, and an empty course is cancelled
    Given a new person, {ana}
    And a new person, {ben}
    And a new person, {cleo}
    And a new person, {dev}
    And a new person, {eli}
    And I am logged in as the education director
    When I create a new Initiative:
      | Name       | Summer {n} term |
      | Type       | Other           |
      | Status     | Planned         |
      | Start Date | in 60 days      |
      | End Date   | in 150 days     |
    And I create a new Course for every one of these:
      | Course title       | Term            | Teaching artist | Room            | Day and time | Sessions | Capacity | Fee | Age range |
      | Letterpress {n}    | Summer {n} term | Jordan O'Neill  | Print shop      | Wed 6–9pm    | 6        | 2        | 190 | Adults    |
      | Glazing {n}        | Summer {n} term | Mei Tanaka      | Ceramics studio | Tue 6–8pm    | 8        | 1        | 220 | Adults    |
      | Basket weaving {n} | Summer {n} term | Adaeze Okonkwo  | Painting studio | Thu 10–12    | 4        | 3        | 60  | All ages  |
    And I fill in the "Class registration" form as every one of these visitors:
      | Student | Age | Class           | Member |
      | {ana}   | 34  | Letterpress {n} | yes    |
      | {ben}   | 61  | Letterpress {n} | no     |
      | {cleo}  | 22  | Letterpress {n} | no     |
      | {dev}   | 45  | Glazing {n}     | no     |
      | {eli}   | 19  | Glazing {n}     | yes    |
    And I log in as Sam Okafor
    And I open the "Class registration" entry from {ana}
    Then the entry says "{ana.email}"
    # An enrolled student pays the fee, less 10% for members. A waiting one pays nothing.
    When I enroll every one of these students from their entry:
      | Student | Class           | Member | Fee | Status   |
      | {ana}   | Letterpress {n} | yes    | 190 | Enrolled |
      | {ben}   | Letterpress {n} | no     | 190 | Enrolled |
      | {cleo}  | Letterpress {n} | no     | 190 | Waitlist |
      | {dev}   | Glazing {n}     | no     | 220 | Enrolled |
      | {eli}   | Glazing {n}     | yes    | 220 | Waitlist |
    Then the Course "Letterpress {n}" shows:
      | Enrolled       | 2   |
      | Waitlisted     | 1   |
      | Fees collected | 361 |
    When I edit the Enrollment "{ben} – Letterpress {n}":
      | Status | Withdrawn |
    Then the record shows:
      | Status | Withdrawn |
    When I edit the Enrollment "{dev} – Glazing {n}":
      | Status | Withdrawn |
    Then the record shows:
      | Status | Withdrawn |
    When I log in as the education director
    And I edit the Enrollment "{cleo} – Letterpress {n}":
      | Status | Enrolled |
    And I open the Person "{cleo}"
    And I email {cleo} from the open record, with the subject "A place opened in Letterpress {n}"
    And I edit the Enrollment "{eli} – Glazing {n}":
      | Status | Enrolled |
    And I open the Person "{eli}"
    And I email {eli} from the open record, with the subject "A place opened in Glazing {n}"
    Then the Course "Letterpress {n}" shows:
      | Enrolled   | 2 |
      | Waitlisted | 0 |
    And the Course "Glazing {n}" shows:
      | Enrolled   | 1 |
      | Waitlisted | 0 |
    When I remove the Course "Basket weaving {n}"
    Then search finds 0 Course called "Basket weaving {n}"
