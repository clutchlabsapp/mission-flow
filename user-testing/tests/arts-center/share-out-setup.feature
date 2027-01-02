Feature: The admin shares out Setup, one part at a time
  A helper's profile can be given parts of Setup without making them an
  administrator. The pages are written out here from the documentation
  (docs/admin/users-and-profiles.md), not read from the app.

  Scenario: Each admin permission opens its own pages and no others
    Given a new copy of MissionFlow just for this test
    And I am logged in as the admin
    When I create a new profile "Setup helper" that opens nothing
    And I create a new user, "Noor Haddad", with the profile "Setup helper"
    # The admin and the helper each work at their own computer.
    Then every admin permission type opens only its own pages for the helper:
      | Type                 | Pages                                                                                              |
      | Look and navigation  | /admin, /admin/home-pages, /admin/sidebars, /admin/branding, /admin/languages, /admin/translations |
      | Profiles             | /admin, /admin/users, /admin/profiles                                                              |
      | Plugins and payments | /admin, /admin/plugins                                                                             |
      | Operations           | /admin, /admin/jobs, /admin/support                                                                |
      | Data model           | /admin, /admin/objects, /admin/import, /admin/recycle-bin                                          |
      | Email                | /admin, /admin/email                                                                               |
      | Forms                | /admin, /admin/forms                                                                               |
      | Users and access     | /admin, /admin/users, /admin/groups, /admin/tokens                                                 |
      | Oversight            | /admin, /admin/email, /admin/plugins, /admin/audit                                                 |
    When I choose only the "Users and access" type for the helper
    Then the helper can't change an administrator, or give out a profile that opens Setup
    When I choose only the "Oversight" type for the helper
    Then the helper can read a plugin's log, but not turn it on or add one
    And the helper sees no records
    When I clear the "Oversight" type for the helper
    Then the helper's Setup is gone

  Scenario: A profile says what it is for, in the list of profiles
    Given a new copy of MissionFlow just for this test
    And I am logged in as the admin
    When I create a new profile "Setup helper" that opens nothing
    And I describe the profile "Setup helper" as "Volunteers who help with Setup {n}"
    Then the list of profiles says "Setup helper" is for "Volunteers who help with Setup {n}"
