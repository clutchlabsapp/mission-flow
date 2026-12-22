Feature: A household's year at the pantry
  A household's page counts its visits and pounds for this year. A visit
  entered twice shows up there, and comes off when an administrator deletes it.

  Scenario: A visit entered twice is spotted and deleted, and the year adds up
    Given a new person, {contact}
    When I fill in the "Household pre-registration" form as a visitor:
      | Your first name          | {contact.first}    |
      | Your last name           | {contact.last}     |
      | Phone                    | {contact.phone}    |
      | Others in your household | Name: Ana, Age: 9 |
      | Zip code                 | 60624              |
      | Household income         | Very low           |
    And I log in as the intake coordinator
    And I create a new Program Participant, {contact}
    And I create a new Household:
      | Household name   | {contact} household |
      | Primary contact  | {contact}           |
      | Adults           | 1                   |
      | Children         | 1                   |
      | Seniors          | 0                   |
      | Members          | Ana (9)             |
      | Zip code         | 60624               |
      | Income band      | Very low            |
      | Eligibility date | 13 months ago       |
    And I choose the status "Registered" for the "Household pre-registration" entry from {contact}
    And I save the "Household pre-registration" entry from {contact} as a PDF in the files of the Household "{contact} household"
    Then the PDF is in the files of the Household "{contact} household"
    When I log in as the pantry volunteer
    # Last year's visit is left out of this year's numbers.
    And I give the "{contact} household" food on every one of these visits:
      | Visit          | Date                  | Site        | Pounds | Items |
      | December visit | December 12 last year | Main pantry | 40     | 12    |
      | January visit  | January 1             | Main pantry | 44     | 15    |
      | January visit  | January 1             | Main pantry | 44     | 15    |
      | latest visit   | today                 | Main pantry | 37     | 10    |
    And I log in as the intake coordinator
    Then the Household "{contact} household" shows:
      | Visits this year | 3     |
      | Pounds this year | 125   |
      | Last visit       | today |
    When I log in as the admin
    And I open the Household "{contact} household"
    Then its "Distributions" list has 2 rows with "{contact} household, January visit"
    When I remove the first "Distributions" row with "{contact} household, January visit"
    And I log in as the intake coordinator
    Then the Household "{contact} household" shows:
      | Visits this year | 2     |
      | Pounds this year | 81    |
      | Last visit       | today |
    When I open the "Households served this year" view
    Then the view shows for "{contact} household":
      | Visits this year | 2  |
      | Pounds this year | 81 |
