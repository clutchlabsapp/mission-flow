Feature: A mentor's application file
  Recruitment keeps everything about an applicant in one place: their
  application as a PDF, their pronouns, and their background checks.

  Scenario: A check fails, is run again, and the mentor is cleared until the first one expires
    Given a new person, {mentor}
    And I am logged in as the recruitment coordinator
    When I choose "she/they" as my pronouns, and enter how to say my name
    And I fill in the "Mentor application" form as a visitor:
      | First name                   | {mentor.first}                                                    |
      | Last name                    | {mentor.last}                                                     |
      | Email                        | {mentor.email}                                                    |
      | Phone                        | {mentor.phone}                                                    |
      | When are you free?           | Weekday evenings                                                  |
      | Your interests               | Reading                                                           |
      | References                   | Name: Ruth Adler, Phone: 312 555 0101; Name: Omar Diaz, Phone: 312 555 0102 |
      | I agree to background checks | yes                                                               |
    And I log in as the admin
    Then the send log has "Thank you for applying to mentor" to {mentor}
    And the Users page shows "(she/they)" for Tess Lindqvist
    When I log in as the recruitment coordinator
    And I create a new Volunteer, {mentor}
    And I create a new Mentor Application:
      | Application  | {mentor} application |
      | Mentor       | {mentor}             |
      | Applied      | today                |
      | Stage        | Applied              |
      | Interests    | Reading              |
      | Availability | Weekday evenings     |
    And I choose the status "Applied" for the "Mentor application" entry from {mentor}
    And I save the "Mentor application" entry from {mentor} as a PDF in the files of the Mentor Application "{mentor} application"
    Then the PDF is in the files of the Mentor Application "{mentor} application"
    When I edit the Person "{mentor}":
      | Pronouns | they/them |
    Then the record shows:
      | Pronouns | they/them |
    When I edit the Mentor Application "{mentor} application":
      | Stage          | Interviewed |
      | Interviewed on | today       |
    And I create a new Background Check for every one of these:
      | Check                       | Application          | Check type | Requested | Result  |
      | Criminal check – {mentor}   | {mentor} application | Criminal   | today     | Pending |
      | Driving check – {mentor}    | {mentor} application | Driving    | today     | Pending |
      | References check – {mentor} | {mentor} application | References | today     | Pending |
    And I edit the Mentor Application "{mentor} application":
      | Stage | Background check |
    Then the Mentor Application "{mentor} application" shows:
      | Checks cleared | 0 |
    When I edit the Background Check for every one of these:
      | Background Check            | Result | Cleared on | Expires      |
      | Criminal check – {mentor}   | Clear  | today      | in 1095 days |
      | Driving check – {mentor}    | Failed |            |              |
      | References check – {mentor} | Clear  | today      | in 730 days  |
    Then the Mentor Application "{mentor} application" shows:
      | Checks cleared | 2 |
    When I create a new Background Check:
      | Check       | Driving check (again) – {mentor} |
      | Application | {mentor} application             |
      | Check type  | Driving                          |
      | Requested   | today                            |
      | Result      | Pending                          |
    And I edit the Background Check "Driving check (again) – {mentor}":
      | Result     | Clear       |
      | Cleared on | today       |
      | Expires    | in 365 days |
    Then the Mentor Application "{mentor} application" shows:
      | Checks cleared | 3           |
      | Clearance ends | in 365 days |
    When I edit the Mentor Application "{mentor} application":
      | Stage      | Trained |
      | Trained on | today   |
    And I edit the Mentor Application "{mentor} application":
      | Stage         | Approved    |
      | Cleared until | in 365 days |
    Then the record shows:
      | Stage         | Approved    |
      | Cleared until | in 365 days |

  Scenario: A pronoun an administrator adds on Person can be chosen on My account
    Given a new copy of MissionFlow just for this test
    And I am logged in as the admin
    When I add the choice "ze/zir" to the "Pronouns" field on the "Person" object
    And I log in as the recruitment coordinator
    And I choose "ze/zir" as my pronouns, and enter how to say my name
    And I log in as the admin
    Then the Users page shows "(ze/zir)" for the recruitment coordinator
