Feature: A new household gets food on their first visit
  Intake looks for the contact before adding them, so nobody is in
  MissionFlow twice. A pantry volunteer then finds the household and records
  what they took home.

  Scenario: A family registers before they come
    Given a new person, {contact}
    When I fill in the "Household pre-registration" form as a visitor:
      | Your first name          | {contact.first}                                     |
      | Your last name           | {contact.last}                                      |
      | Phone                    | {contact.phone}                                     |
      | Others in your household | Name: Ana, Age: 9; Name: Ben, Age: 12; Name: Rosa, Age: 71 |
      | Zip code                 | 60623                                               |
      | Dietary needs            | Halal, Diabetic                                     |
      | Household income         | Low                                                 |
    And I log in as the intake coordinator
    And I open the "Household pre-registration" entry from {contact}
    Then the entry says "60623"
    And search finds 0 Person called "{contact}"
    When I create a new Program Participant, {contact}
    And I create a new Household:
      | Household name   | {contact} household           |
      | Primary contact  | {contact}                     |
      | Adults           | 1                             |
      | Children         | 2                             |
      | Seniors          | 1                             |
      | Members          | Ana (9), Ben (12), Rosa (71) |
      | Zip code         | 60623                         |
      | Income band      | Low                           |
      | Eligibility date | today                         |
      | Dietary needs    | Halal, Diabetic               |
    And I choose the status "Registered" for the "Household pre-registration" entry from {contact}
    Then search finds 1 Person called "{contact}"
    When I log in as the pantry volunteer
    And I give the "{contact} household" food on every one of these visits:
      | Visit       | Date  | Site        | Pounds | Items |
      | first visit | today | Main pantry | 46     | 14    |
    And I log in as the intake coordinator
    And I open the "New households this month" view
    Then the view lists "{contact} household"

  Scenario: Someone already in MissionFlow walks in, and isn't added again
    Given a new person, {contact}
    And I am logged in as the intake coordinator
    When I create a new Supporter, {contact}
    Then search finds 1 Person called "{contact}"
    When I create a new Household:
      | Household name   | {contact} household |
      | Primary contact  | {contact}           |
      | Adults           | 1                   |
      | Children         | 0                   |
      | Seniors          | 0                   |
      | Zip code         | 60651               |
      | Income band      | Very low            |
      | Eligibility date | today               |
    Then search finds 1 Person called "{contact}"
    When I log in as the pantry volunteer
    And I give the "{contact} household" food on every one of these visits:
      | Visit       | Date  | Site        | Pounds | Items |
      | first visit | today | Main pantry | 30     | 8     |
    And I log in as the intake coordinator
    And I open the "New households this month" view
    Then the view lists "{contact} household"

  Scenario: A couple with no phone or email walks in
    Given a new person with no email or phone, {contact}
    And I am logged in as the intake coordinator
    Then search finds 0 Person called "{contact}"
    # With no way to reach them, they are marked Do Not Contact.
    When I create a new Program Participant, {contact}
    And I create a new Household:
      | Household name   | {contact} household |
      | Primary contact  | {contact}           |
      | Adults           | 0                   |
      | Children         | 0                   |
      | Seniors          | 2                   |
      | Members          | Ruth (78)           |
      | Zip code         | 60612               |
      | Income band      | Moderate            |
      | Eligibility date | today               |
    Then search finds 1 Person called "{contact}"
    When I log in as the pantry volunteer
    And I give the "{contact} household" food on every one of these visits:
      | Visit       | Date  | Site        | Pounds | Items |
      | first visit | today | Main pantry | 38     | 11    |
    And I log in as the intake coordinator
    And I open the "New households this month" view
    Then the view lists "{contact} household"
