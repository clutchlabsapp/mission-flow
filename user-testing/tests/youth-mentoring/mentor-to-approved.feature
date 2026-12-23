Feature: A mentor goes from applying to approved
  Recruitment interviews each applicant and asks for three background checks.
  Nobody is approved until all three are clear.

  Background:
    Given a new person, {mentor}
    When I fill in the "Mentor application" form as a visitor:
      | First name                   | {mentor.first}                                                    |
      | Last name                    | {mentor.last}                                                     |
      | Email                        | {mentor.email}                                                    |
      | Phone                        | {mentor.phone}                                                    |
      | When are you free?           | Saturday mornings                                                 |
      | Your interests               | Art, Music                                                        |
      | References                   | Name: Ruth Adler, Phone: 312 555 0101; Name: Omar Diaz, Phone: 312 555 0102 |
      | I agree to background checks | yes                                                               |
    And I log in as the recruitment coordinator
    And I create a new Volunteer, {mentor}
    And I create a new Mentor Application:
      | Application  | {mentor} application |
      | Mentor       | {mentor}             |
      | Applied      | today                |
      | Stage        | Applied              |
      | Interests    | Art, Music           |
      | Availability | Saturday mornings    |
    Then the record shows:
      | Stage | Applied |
    When I choose the status "Applied" for the "Mentor application" entry from {mentor}
    And I edit the Mentor Application "{mentor} application":
      | Stage          | Interviewed |
      | Interviewed on | today       |
    And I create a new Background Check for every one of these:
      | Check                       | Application          | Check type | Requested | Result  |
      | Criminal check – {mentor}   | {mentor} application | Criminal   | today     | Pending |
      | Driving check – {mentor}    | {mentor} application | Driving    | today     | Pending |
      | References check – {mentor} | {mentor} application | References | today     | Pending |
    And I edit the Mentor Application "{mentor} application":
      | Stage | Background check |

  Scenario: All three checks come back clear, and the mentor is approved
    When I edit the Background Check for every one of these:
      | Background Check            | Result | Cleared on | Expires     |
      | References check – {mentor} | Clear  | today      | in 700 days |
      | Criminal check – {mentor}   | Clear  | today      | in 550 days |
      | Driving check – {mentor}    | Clear  | today      | in 730 days |
    And I edit the Mentor Application "{mentor} application":
      | Stage      | Trained  |
      | Trained on | tomorrow |
    # Cleared until the first check expires.
    And I edit the Mentor Application "{mentor} application":
      | Stage         | Approved    |
      | Cleared until | in 550 days |
    Then the record shows:
      | Stage | Approved |
    When I log in as the program manager
    And I open the "Mentor pipeline by stage" view
    Then the view lists "{mentor} application" under "Approved"

  Scenario: An old reference check has expired, and is done again
    When I edit the Background Check for every one of these:
      | Background Check            | Result | Cleared on   | Expires     |
      | Driving check – {mentor}    | Clear  | today        | in 600 days |
      | References check – {mentor} | Clear  | 740 days ago | 10 days ago |
      | Criminal check – {mentor}   | Clear  | today        | in 730 days |
    And I create a new Background Check:
      | Check       | References check (renewed) – {mentor} |
      | Application | {mentor} application                  |
      | Check type  | References                            |
      | Requested   | today                                 |
      | Result      | Pending                               |
    And I edit the Background Check "References check (renewed) – {mentor}":
      | Result     | Clear       |
      | Cleared on | today       |
      | Expires    | in 730 days |
    And I edit the Mentor Application "{mentor} application":
      | Stage      | Trained  |
      | Trained on | tomorrow |
    And I edit the Mentor Application "{mentor} application":
      | Stage         | Approved    |
      | Cleared until | in 600 days |
    Then the record shows:
      | Stage | Approved |
    When I log in as the program manager
    And I open the "Mentor pipeline by stage" view
    Then the view lists "{mentor} application" under "Approved"

  Scenario Outline: A failed <check> check declines the application
    When I edit the Background Check "<check> check – {mentor}":
      | Result | Failed |
    And I edit the Mentor Application "{mentor} application":
      | Stage | Declined |
    And I log in as the program manager
    And I open the "Mentor pipeline by stage" view
    Then the view lists "{mentor} application" under "Declined"

    Examples:
      | check      |
      | Criminal   |
      | Driving    |
      | References |

  Scenario: An applicant stops answering, and is declined
    When I edit the Mentor Application "{mentor} application":
      | Stage | Declined |
    And I log in as the program manager
    And I open the "Mentor pipeline by stage" view
    Then the view lists "{mentor} application" under "Declined"
