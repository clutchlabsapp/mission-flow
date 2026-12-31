Feature: Setup's front page, and the details to send when asking for help
  Setup opens on a summary of the install: its people, records, files and
  plugins, and whether forgotten passwords can be reset by email. Support
  gives a block of details to paste into a request for help, with nothing in
  it that names anyone.

  Scenario: The front page counts what the arts center holds, and says why password reset is off
    # Alone, so no other test's records are counted at the same time.
    Given a new copy of MissionFlow just for this test
    And a new person, {member}
    And I am logged in as the admin
    When I note how many records Setup's front page counts
    And I create a new Supporter, {member}
    Then Setup's front page counts 1 more record
    And Setup's front page counts every user, and its tiles lead to their pages
    # The tests' servers only write email to their log.
    And Setup's front page says forgotten passwords can't be reset by email, because "Email is only written to the log on this server"

  Scenario: The support details name nobody
    Given a new person, {member}
    And I am logged in as the admin
    When I create a new Supporter, {member}
    Then Setup › Support's details give the version and counts, and no one's name or address
