Feature: Last year's households are imported
  The administrator brings in last year's spreadsheet. A check finds a
  mistake in it before anything is saved.

  Scenario: A misspelt church stops one household until the file is corrected
    Given a new person with a surname no one else has, {ana}
    And a new person with a surname no one else has, {ben}
    And a new person with a surname no one else has, {cleo}
    And I am logged in as the admin
    When I create a new Group:
      | Name | St. Brigid {n} |
      | Type | Congregation   |
    And I choose the file "contacts-{n}.csv" to import as "People":
      | First Name   | Last Name   | Email        |
      | {ana.first}  | {ana.last}  | {ana.email}  |
      | {ben.first}  | {ben.last}  | {ben.email}  |
      | {cleo.first} | {cleo.last} | {cleo.email} |
    And I click "Import"
    Then the import says "Imported: 3 created."
    # The households file names each contact by their id.
    When I note the ids of {ana}, {ben} and {cleo} from the People list
    And I choose the file "households-{n}.csv" to import as "Households":
      | Household name   | Primary contact | Adults | Children | Seniors | Zip code | Income band | Eligibility date | Referred by     |
      | {ana} household  | id of {ana}     | 2      | 3        | 0       | 60612    | low         | 300 days ago     | St. Brigid {n}  |
      | {ben} household  | id of {ben}     | 1      | 0        | 1       | 60623    | veryLow     | 300 days ago     | St. Bridget {n} |
      | {cleo} household | id of {cleo}    | 0      | 0        | 2       | 60651    | moderate    | 300 days ago     | St. Brigid {n}  |
    And I click "Check"
    Then the import says "2 created, 1 failed"
    And the import stopped only at line 3, on "St. Bridget {n}"
    When I choose the file "households-{n}.csv" to import as "Households":
      | Household name   | Primary contact | Adults | Children | Seniors | Zip code | Income band | Eligibility date | Referred by    |
      | {ana} household  | id of {ana}     | 2      | 3        | 0       | 60612    | low         | 300 days ago     | St. Brigid {n} |
      | {ben} household  | id of {ben}     | 1      | 0        | 1       | 60623    | veryLow     | 300 days ago     | St. Brigid {n} |
      | {cleo} household | id of {cleo}    | 0      | 0        | 2       | 60651    | moderate    | 300 days ago     | St. Brigid {n} |
    And I click "Check"
    Then the import says "nothing was saved: 3 created."
    When I click "Import"
    Then the import says "Imported: 3 created."
    # The checks are not imports, so the audit log has one line.
    When I go to the "Audit Log" page from the menu
    Then the audit log has 1 line with "households-{n}.csv", by the admin
    When I choose to see only sign-ins in the audit log
    Then the audit log has 0 lines with "households-{n}.csv", by the admin
    And the view lists "Signed in"
    When I log in as the intake coordinator
    And I go to the "Households" page from the menu
    Then I land on "/o/household"
    When I search the "Households" list for "-{n}"
    Then the list has 3 records
    And the view lists every one of these:
      | {ana} household  |
      | {ben} household  |
      | {cleo} household |
    When I click "{ben} household" in the list
    Then the record shows:
      | Primary contact  | {ben}          |
      | Referred by      | St. Brigid {n} |
      | Size             | 2              |
      | Eligibility date | 300 days ago   |
