Feature: An administrator updates a plugin whose new release clashes with their field
  Staff rely on the Grant Tracking plugin, and the administrator added fields
  of their own to its grants. The next release wants the name of one of them.
  The releases come from this machine, so the test can publish the new one.

  Background:
    Given a new copy of MissionFlow whose plugins are released on this machine
    And a new release of the plugin Grant Tracking, "v1.0.0", whose grants also have:
      | API name    | Label       | Type   |
      | application | Application | number |
      | fax         | Fax         | text   |
    And I am logged in as the admin
    When I open the address "/admin/plugins"
    And I search for plugin releases at "example.org/grants"
    And I click "Check what it adds"
    Then the preview names the plugin "Grant Tracking"
    When I click "Install"
    Then the plugin "Grant Tracking" is at "v1.0.0"
    When I add these fields to the object "Grant":
      | Label   | Type |
      | Stage   | text |
      | Contact | text |
    And I create a new Grant:
      | Name        | After-school grant |
      | Amount      | 5000               |
      | Application | {n}                |
      | Fax         | 555-0100           |
      | Stage       | Waiting on budget  |
      | Contact     | Robin              |

  Scenario: The plugin's own fields are locked, and the administrator's can be renamed and deleted
    When I open the address "/admin/objects/grants__grant"
    Then the object is locked, as part of the plugin "Grant Tracking"
    And the field "amount" is locked, as part of the plugin "Grant Tracking"
    When I click "Rename" for the field "contact"
    And I enter the new API name "funderContact"
    And I click "Rename field"
    Then I see "Renamed contact to funderContact"
    And the field "funderContact" can be edited
    When I remove the field "stage", and confirm that "Stage" loses its values
    And I open the Grant "After-school grant"
    Then the record shows:
      | Contact | Robin |
    And I don't see "Waiting on budget"

  Scenario: Their field is renamed out of the way, and keeps its values through the update
    When a new release of the plugin Grant Tracking, "v2.0.0", whose grants also have:
      | API name    | Label        | Type |
      | application | Application  | text |
      | stage       | Review stage | text |
    And I open the address "/admin/plugins"
    And I click "Check for updates"
    Then the plugin "Grant Tracking" is at "v2.0.0 is available"
    And it can't be updated yet: "The update adds a field named stage to Grants, and your field Stage already has that name."
    When I click "Rename your field"
    And I enter the new API name "ourStage"
    And I click "Rename field"
    Then nothing is in the way of the update
    When I click "Update" for the plugin "Grant Tracking"
    Then the update says what it changes:
      | Adds the field Review stage to Grants                                        |
      | Changes Application on Grants from Number to Text, converting its values     |
      | Deletes the field Fax from Grants, and its values in every record, for good |
    When I click "Update to v2.0.0"
    Then I see "Updated Grant Tracking to v2.0.0"
    And the plugin "Grant Tracking" is at "v2.0.0"
    And the plugin "Grant Tracking" is "On"
    When I open the Grant "After-school grant"
    Then the record shows:
      | Application | {n}               |
      | Stage       | Waiting on budget |
      | Contact     | Robin             |
    And I don't see "555-0100"
    When I open the address "/admin/objects/grants__grant"
    Then the field "stage" is locked, as part of the plugin "Grant Tracking"
    And the field "ourStage" can be edited

  Scenario: Their field is deleted to make way, and the rest of the grant is kept
    When a new release of the plugin Grant Tracking, "v2.0.0", whose grants also have:
      | API name    | Label        | Type |
      | application | Application  | text |
      | stage       | Review stage | text |
    And I open the address "/admin/plugins"
    And I click "Check for updates"
    Then the plugin "Grant Tracking" is at "v2.0.0 is available"
    When I click "Delete your field"
    Then I see "Delete Stage and its values from every record in Grants? This can’t be undone, and it could lock the database until it finishes."
    When I click "Delete for good"
    Then nothing is in the way of the update
    When I click "Update" for the plugin "Grant Tracking"
    And I click "Update to v2.0.0"
    Then I see "Updated Grant Tracking to v2.0.0"
    When I open the Grant "After-school grant"
    Then the record shows:
      | Application | {n}   |
      | Contact     | Robin |
    And I don't see "Waiting on budget"
    And I don't see "555-0100"
    When I open the address "/admin/objects/grants__grant"
    Then the field "stage" is locked, as part of the plugin "Grant Tracking"
    And the field "contact" can be edited
