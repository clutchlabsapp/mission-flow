Feature: The front desk records how a person likes to be known
  A supporter's record holds the names they go by, their pronouns and how to
  say their name, their birthday, the demographics funders ask about, and a
  second email address.

  Scenario: Everything a person tells the front desk about themselves is kept
    Given a new person, {member}
    And I am logged in as the front desk
    When I create a new Person:
      | First Name           | {member.first}             |
      | Last Name            | {member.last}              |
      | Preferred First Name | Sunny                      |
      | Pronouns             | she/they                   |
      | Name Pronunciation   | SUN-ee                     |
      | Birthday             | 9000 days ago              |
      | Gender               | Non-binary                 |
      | Race / Ethnicity     | Asian, White               |
      | Email                | {member.email}             |
      | Alternate Email      | sunny-{n}@example.net      |
      | Type                 | Supporter                  |
    Then the record shows:
      | Preferred First Name | Sunny                 |
      | Pronouns             | she/they              |
      | Name Pronunciation   | SUN-ee                |
      | Birthday             | 9000 days ago         |
      | Gender               | Non-binary            |
      | Race / Ethnicity     | Asian, White          |
      | Alternate Email      | sunny-{n}@example.net |
    # Edit checks every box starts with what the record shows.
    When I edit the Person "{member}":
      | Gender           | Prefer not to say |
      | Race / Ethnicity | Prefer not to say |
    Then the record shows:
      | Gender           | Prefer not to say               |
      | Race / Ethnicity | Asian, White, Prefer not to say |

  Scenario: The demographic choices are the standard ones, in their order
    Given I am logged in as the front desk
    Then a new Person offers these "Gender" choices, in order:
      | Woman             |
      | Man               |
      | Non-binary        |
      | Another gender    |
      | Prefer not to say |
    And a new Person offers these "Race / Ethnicity" ticks, in order:
      | American Indian or Alaska Native    |
      | Asian                               |
      | Black or African American           |
      | Hispanic or Latino                  |
      | Middle Eastern or North African     |
      | Native Hawaiian or Pacific Islander |
      | White                               |
      | Prefer not to say                   |

  Scenario: A birthday in the future is refused, and today is not
    Given a new person, {member}
    And I am logged in as the front desk
    Then MissionFlow refuses a new Person, saying "Birthday cannot be in the future":
      | First Name | {member.first} |
      | Last Name  | {member.last}  |
      | Email      | {member.email} |
      | Birthday   | in 3 days      |
    When I create a new Person:
      | First Name | {member.first} |
      | Last Name  | {member.last}  |
      | Email      | {member.email} |
      | Birthday   | today          |
    Then the record shows:
      | Birthday | today |
