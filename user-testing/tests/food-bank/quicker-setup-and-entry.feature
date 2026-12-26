Feature: Setup and data entry take fewer steps
  The intake desk types a new household straight in. The administrator puts a
  picklist's choices and a layout's sections in the order people need them,
  edits a field with the list still in view, and corrects a spreadsheet of
  households by sending it back with each record's ID.

  Scenario: A new household starts in its first box, with Owner after the fields
    Given I am logged in as the admin
    When I start a new Household
    Then the cursor is in the "Household name" box
    And Owner comes after every other box on the form

  Scenario: A link from far down a page opens the next page at its top
    Given I am logged in as the admin
    When I scroll to the bottom of the Objects list in Setup, on a short window
    And I follow the last object's link
    Then the new page is at its top
    When I go back
    Then the Objects list is scrolled down where I left it

  Scenario: Income band choices are put in the order the intake desk needs
    Given I am logged in as the admin
    When I edit the field "Income band" on the "Household" object
    Then the field editor sits beside the list of fields on a wide screen, or under it on a narrow one
    When I move the choice "Above limit" to the top, then apply and save the object
    Then a new Household offers these "Income band" choices, in order:
      | Above limit |
      | Very low    |
      | Low         |
      | Moderate    |

  Scenario: A section moved to the top of the layout opens the form
    # A form leaves out a section with no fields, so the new one gets Members.
    Given I am logged in as the admin
    When I move "Members" into a new section "Visit notes {n}" on the "Household" layout, move the section to the top, and save
    Then a new Household's form starts with the section "Visit notes {n}", holding "Members"
    When I put "Members" back in the first section of the "Household" layout, remove the section "Visit notes {n}", and save
    Then a new Household's form has no section "Visit notes {n}", and still has "Members"

  Scenario: An exported view is corrected in a spreadsheet and imported back onto the same records
    Given a new person with a surname no one else has, {ana}
    And a new person with a surname no one else has, {ben}
    And I am logged in as the admin
    When I choose the file "contacts-{n}.csv" to import as "People":
      | First Name  | Last Name  | Email       |
      | {ana.first} | {ana.last} | {ana.email} |
      | {ben.first} | {ben.last} | {ben.email} |
    And I click "Import"
    Then the import says "Imported: 2 created."
    When I note the ids of {ana} and {ben} from the People list
    And I choose the file "households-{n}.csv" to import as "Households":
      | Household name  | Primary contact | Adults | Zip code | Eligibility date |
      | {ana} household | id of {ana}     | 2      | 60612    | today            |
      | {ben} household | id of {ben}     | 1      | 60623    | today            |
    And I click "Import"
    Then the import says "Imported: 2 created."
    When I export the "New households this month" view
    Then the export starts with the column "Record ID"
    When I keep only the exported rows for "{ana} household" and "{ben} household", with "Zip code" changed to "60699"
    And I import the changed rows as "Households", with "Record ID" mapped to the record's ID
    Then the import says "Imported: 2 updated."
    When I go to the "Households" page from the menu
    And I search the "Households" list for "-{n}"
    Then the list has 2 records
    When I click "{ben} household" in the list
    Then the record shows:
      | Zip code | 60699 |
