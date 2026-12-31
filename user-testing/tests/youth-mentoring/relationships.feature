Feature: Staff record who a young person's family and contacts are
  A relationship is entered once, on one person's page. MissionFlow saves
  the other side on the other person's page, keeps both sides the same when
  either changes, and removes both together.

  Scenario: A guardian added on a young person's page shows on both pages
    Given a new person, {youth}
    And a new relative of {youth}'s, {guardian}
    And I am logged in as the program manager
    When I create a new Program Participant, {youth}
    And I create a new Supporter, {guardian}
    And I add {guardian} as {youth}'s "Guardian":
      | Start Date | 300 days ago            |
      | Notes      | Signs the consent forms |
    Then {youth}'s relationships read:
      | Related Person | Relationship | Active | Start Date   |
      | {guardian}     | Guardian     | Yes    | 300 days ago |
    And {guardian}'s relationships read:
      | Related Person | Relationship | Active | Start Date   |
      | {youth}        | Ward         | Yes    | 300 days ago |
    And {guardian}'s relationship to {youth} leads to its other side, which can't be changed by hand

  Scenario: Ending or changing a relationship on one side changes the other
    Given a new person, {youth}
    And a new relative of {youth}'s, {aunt}
    And I am logged in as the program manager
    When I create a new Program Participant, {youth}
    And I create a new Supporter, {aunt}
    And I add {aunt} as {youth}'s "Emergency contact"
    And I add {aunt} as {youth}'s "Parent's sibling"
    # Two relationships between the same two people are allowed.
    Then {aunt}'s relationships read:
      | Related Person | Relationship          | Active |
      | {youth}        | Emergency contact for | Yes    |
      | {youth}        | Sibling's child       | Yes    |
    When I edit {aunt}'s "Emergency contact for" relationship to {youth}:
      | Relationship | Authorized pickup for |
      | End Date     | today                 |
    Then {youth}'s relationships read:
      | Related Person | Relationship      | Active |
      | {aunt}         | Authorized pickup | No     |
      | {aunt}         | Parent's sibling  | Yes    |

  Scenario: Deleting either side, or a person, removes both sides
    Given a new person, {youth}
    And a new person, {mentor}
    And a new person, {coach}
    And I am logged in as the program manager
    When I create a new Program Participant, {youth}
    And I create a new Volunteer, {mentor}
    And I create a new Volunteer, {coach}
    And I add {mentor} as {youth}'s "Mentor"
    And I add {coach} as {youth}'s "Caregiver"
    And I delete {mentor}'s relationship to {youth}
    Then {mentor} has no relationships
    And {youth}'s relationships read:
      | Related Person | Relationship |
      | {coach}        | Caregiver    |
    # Program staff can't delete people; the administrator can.
    When I log in as the admin
    And I remove the Person "{coach}"
    Then {youth} has no relationships

  Scenario: A person can't be related to themselves, or have the same relationship twice
    Given a new person, {youth}
    And a new relative of {youth}'s, {sister}
    And I am logged in as the program manager
    When I create a new Program Participant, {youth}
    And I create a new Program Participant, {sister}
    Then MissionFlow refuses {youth} as {youth}'s "Sibling", saying "A person cannot be related to themselves"
    When I add {sister} as {youth}'s "Sibling"
    Then MissionFlow refuses {sister} as {youth}'s "Sibling", saying "These two people already have this relationship"
    # The other side already says it, from the sister's page.
    And MissionFlow refuses {youth} as {sister}'s "Sibling", saying "These two people already have this relationship"
    And MissionFlow refuses {sister} as {youth}'s "Friend", saying "End date cannot be before the start date":
      | Start Date | today      |
      | End Date   | 3 days ago |

  Scenario: Match support can read relationships but not add them
    Given a new person, {youth}
    And a new relative of {youth}'s, {guardian}
    And I am logged in as the program manager
    When I create a new Program Participant, {youth}
    And I create a new Supporter, {guardian}
    And I add {guardian} as {youth}'s "Guardian"
    And I log in as Jamal Reed
    Then {youth}'s relationships read:
      | Related Person | Relationship |
      | {guardian}     | Guardian     |
    And I can't start a relationship from {youth}'s page

  Scenario: A roll-up counts a person's guardians while they last
    Given a new copy of MissionFlow just for this test
    And a new person, {youth}
    And a new relative of {youth}'s, {mother}
    And a new relative of {youth}'s, {father}
    And I am logged in as the admin
    When I add a roll-up "Guardians" to Person, counting their active "guardian" relationships
    And I create a new Program Participant, {youth}
    And I create a new Supporter, {mother}
    And I create a new Supporter, {father}
    And I add {mother} as {youth}'s "Guardian"
    And I add {father} as {youth}'s "Guardian"
    Then the Person "{youth}" shows:
      | Guardians | 2 |
    # The other sides are Ward, so the guardians count none.
    And the Person "{mother}" shows:
      | Guardians | 0 |
    When I edit {youth}'s relationship to {father}:
      | End Date | today |
    Then the Person "{youth}" shows:
      | Guardians | 1 |

  Scenario: An administrator adds a relationship type, which needs its reverse
    Given a new copy of MissionFlow just for this test
    And a new person, {youth}
    And a new person, {sponsor}
    And I am logged in as the admin
    Then MissionFlow refuses the relationship "Pen Pal {n}" with no reverse, saying "needs a reverse"
    When I add the relationship "Godparent {n}", whose reverse is "Godchild {n}", and save
    And I create a new Program Participant, {youth}
    And I create a new Supporter, {sponsor}
    And I add {sponsor} as {youth}'s "Godparent {n}"
    Then {sponsor}'s relationships read:
      | Related Person | Relationship  |
      | {youth}        | Godchild {n}  |

  Scenario: An import with both halves of a pair makes one pair
    Given a new copy of MissionFlow just for this test
    And a new person with a surname no one else has, {youth}
    And a new person with a surname no one else has, {guardian}
    And I am logged in as the admin
    When I create a new Program Participant, {youth}
    And I create a new Supporter, {guardian}
    And I choose the file "relationships-{n}.csv" to import as "Relationships":
      | Person           | Related Person   | Relationship | Start Date   | Notes        |
      | id of {youth}    | id of {guardian} | guardian     | 300 days ago |              |
      | id of {guardian} | id of {youth}    | ward         |              | From the file |
    And I click "Import"
    Then the import says "Imported: 1 created, 1 updated."
    And {youth}'s relationships read:
      | Related Person | Relationship | Start Date   |
      | {guardian}     | Guardian     | 300 days ago |
    And {guardian}'s relationships read:
      | Related Person | Relationship | Start Date   |
      | {youth}        | Ward         | 300 days ago |
