Feature: An administrator installs a plugin from the catalog
  The catalog is a list of plugins on the internet, so this test needs the
  internet too.

  Scenario: A plugin is checked, installed and taken away again
    Given a new copy of MissionFlow that can reach the plugin catalog
    And I am logged in as the admin
    When I open the plugin catalog
    Then a category shows only its own plugins, and all of them come back after
    And searching for a plugin by name shows it, and clearing the search shows them all
    When I choose a plugin from the catalog and check what it adds
    Then the preview names that plugin, and warns to trust who made it
    When I click "Install"
    Then the plugin is installed and on, and the catalog no longer offers it
    When I open the address "/admin/plugins"
    Then the installed plugin is "On"
    When I remove the installed plugin
    Then the installed plugin is "Removed"
    And the catalog offers it again
