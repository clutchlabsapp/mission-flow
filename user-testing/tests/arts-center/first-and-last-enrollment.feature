Feature: A course keeps its first and last enrollment
  A course's page names the first student to enroll and shows what the most
  recent one paid, going by the date on each enrollment, not by the order
  they were typed in.

  Scenario: Enrollments arrive out of order, undated and on the same day
    Given a new person, {middle}
    And a new person, {newest}
    And a new person, {oldest}
    And a new person, {undated}
    And a new person, {tiedOldest}
    And a new person, {tiedNewest}
    And I am logged in as the education director
    When I create a new Course:
      | Course title    | Glass blowing {n} |
      | Term            | Spring term       |
      | Teaching artist | Adaeze Okonkwo    |
      | Room            | Painting studio   |
      | Day and time    | Fri 3:30pm        |
      | Sessions        | 4                 |
      | Capacity        | 8                 |
      | Fee             | 95                |
      | Age range       | Adults            |
    # A count of nothing is 0. A first or last of nothing is a dash.
    Then the Course "Glass blowing {n}" shows:
      | First enrollment     | — |
      | Last enrollment paid | — |
      | Enrolled             | 0 |
      | Fees collected       | 0 |
    When I add every one of these students to the Course "Glass blowing {n}":
      | Student  | Status   | Enrolled on | Paid amount |
      | {middle} | Enrolled | 21 days ago | 95          |
      | {newest} | Enrolled | today       | 106         |
      | {oldest} | Enrolled | 42 days ago | 118         |
    Then the Course "Glass blowing {n}" shows:
      | First enrollment     | {oldest} |
      | Last enrollment paid | 106      |
      | Enrolled             | 3        |
    # An enrollment with no date is passed over.
    When I add every one of these students to the Course "Glass blowing {n}":
      | Student   | Status   | Paid amount |
      | {undated} | Enrolled | 132         |
    Then the Course "Glass blowing {n}" shows:
      | First enrollment     | {oldest} |
      | Last enrollment paid | 106      |
      | Enrolled             | 4        |
    # Two share the oldest date: the one made first stays first.
    When I add every one of these students to the Course "Glass blowing {n}":
      | Student            | Status   | Enrolled on | Paid amount |
      | {tiedOldest} | Enrolled | 42 days ago | 136         |
    Then the Course "Glass blowing {n}" shows:
      | First enrollment     | {oldest} |
      | Last enrollment paid | 106      |
      | Enrolled             | 5        |
    # Two share the newest date: the one made last becomes last.
    When I add every one of these students to the Course "Glass blowing {n}":
      | Student            | Status   | Enrolled on | Paid amount |
      | {tiedNewest} | Enrolled | today       | 148         |
    Then the Course "Glass blowing {n}" shows:
      | First enrollment     | {oldest} |
      | Last enrollment paid | 148      |
      | Enrolled             | 6        |
    When I log in as the front desk
    Then the Course "Glass blowing {n}" shows:
      | First enrollment     | {oldest} |
      | Last enrollment paid | 148      |
