Feature: Records' files are kept in a store outside the database
  An admin saves a storage plugin's keys, turns it on, and picks it as the
  place records' files go. There is a fake storage plugin for each kind of
  connection, and the store is a pretend one on this machine, so this needs
  no account anywhere. The pretend store checks keys as a real one would.

  Scenario Outline: The <kind> file store keeps a file, gives it back whole, and lets it go
    Given a new copy of MissionFlow with pretend file stores
    And a new person with a surname no one else has, {volunteer}
    And I am logged in as the admin
    When I connect the <kind> file store
    And I keep files in the <kind> file store
    And I create a new Volunteer, {volunteer}
    And I attach "notes-{n}.txt", saying "Met at the library on {n}."
    Then "notes-{n}.txt" is listed in the files
    And the <kind> file store holds 1 file
    And "notes-{n}.txt" downloads, saying "Met at the library on {n}."
    And the <kind> file store took every request with the right keys
    And no key is in the server's log or the plugin's log for the <kind> file store
    When I open the Person "{volunteer}"
    And I remove the file "notes-{n}.txt"
    Then the <kind> file store holds 0 files

    Examples:
      | kind   |
      | bearer |
      | header |
      | basic  |
      | oauth2 |
      | jwt    |
      | sigv4  |

  Scenario: Encrypted files reach the store unreadable and come back whole
    Given a new copy of MissionFlow with pretend file stores
    And a new person with a surname no one else has, {volunteer}
    And I am logged in as the admin
    When I connect the sigv4 file store
    And I keep files in the sigv4 file store, encrypted
    And I create a new Volunteer, {volunteer}
    And I attach "secret-{n}.txt", saying "Private notes {n}"
    Then "secret-{n}.txt" is listed in the files
    And the sigv4 file store holds only files it can't read, not "Private notes {n}"
    And "secret-{n}.txt" downloads, saying "Private notes {n}"

  Scenario: Wrong keys are refused when they are saved
    Given a new copy of MissionFlow with pretend file stores
    And I am logged in as the admin
    When I try to connect the bearer file store with the wrong keys
    Then Setup said "401"
    When I try to connect the jwt file store with the wrong keys
    Then Setup said "private key"
    And the bearer file store can't be picked yet

  Scenario: A store that stops working blocks uploads and warns the admins, until it works again
    Given a new copy of MissionFlow with pretend file stores
    And a new person with a surname no one else has, {volunteer}
    And I am logged in as the admin
    When I connect the basic file store
    And I keep files in the basic file store
    And I create a new Volunteer, {volunteer}
    And I attach "first-{n}.txt", saying "First {n}"
    Then "first-{n}.txt" is listed in the files
    When the pretend file store starts to down
    And I try to attach "second-{n}.txt", saying "Second {n}"
    Then I see "Files can't be saved right now"
    And "first-{n}.txt" doesn't download, because "the file store isn't working"
    And the Setup overview warns the file store isn't working
    When the pretend file store works again
    And I open the Person "{volunteer}"
    Then "first-{n}.txt" downloads, saying "First {n}"

  Scenario: A missing, changed or stuck file is never given out
    Given a new copy of MissionFlow with pretend file stores
    And a new person with a surname no one else has, {volunteer}
    And I am logged in as the admin
    When I connect the header file store
    And I keep files in the header file store
    And I create a new Volunteer, {volunteer}
    And I attach "kept-{n}.txt", saying "Kept {n}"
    Then "kept-{n}.txt" is listed in the files
    When the pretend file store starts to missing
    Then "kept-{n}.txt" doesn't download, because "can't be found in the file store"
    When the pretend file store starts to damaged
    Then "kept-{n}.txt" doesn't download, because "came back damaged"
    When the pretend file store starts to slow
    Then "kept-{n}.txt" doesn't download, because "took too long"
    When the pretend file store starts to broken
    Then "kept-{n}.txt" doesn't download, because "the fake plugin broke on purpose"
    When the pretend file store starts to deleteFails
    And I open the Person "{volunteer}"
    And I try to remove the file "kept-{n}.txt"
    Then I see "nothing was deleted"
    And "kept-{n}.txt" is listed in the files
    When the pretend file store works again
    Then "kept-{n}.txt" downloads, saying "Kept {n}"

  Scenario: Signing in again when a token runs out, and a sign-in address that fails
    Given a new copy of MissionFlow with pretend file stores
    And a new person with a surname no one else has, {volunteer}
    And I am logged in as the admin
    When I connect the oauth2 file store
    And I keep files in the oauth2 file store
    And the pretend file store starts to expire
    And I create a new Volunteer, {volunteer}
    And I attach "one-{n}.txt", saying "One {n}"
    Then "one-{n}.txt" is listed in the files
    And "one-{n}.txt" downloads, saying "One {n}"
    When the pretend file store starts to tokenFails
    And I open the Person "{volunteer}"
    And I try to attach "two-{n}.txt", saying "Two {n}"
    Then I see "Files can't be saved right now"

  Scenario: The plugin that holds files can't be turned off
    Given a new copy of MissionFlow with pretend file stores
    And a new person with a surname no one else has, {volunteer}
    And I am logged in as the admin
    When I connect the bearer file store
    And I keep files in the bearer file store
    And I create a new Volunteer, {volunteer}
    And I attach "moved-{n}.txt", saying "Moved {n}"
    Then "moved-{n}.txt" is listed in the files
    When I try to turn off the bearer file store's plugin
    Then Setup said "This plugin keeps files"

  Scenario: A server clock that is wrong is named plainly
    Given a new copy of MissionFlow with pretend file stores
    And a new person with a surname no one else has, {volunteer}
    And I am logged in as the admin
    When I connect the sigv4 file store
    And I keep files in the sigv4 file store
    And the pretend file store starts to clock
    And I create a new Volunteer, {volunteer}
    And I try to attach "late-{n}.txt", saying "Late {n}"
    Then I see "this server's clock is wrong"
    And the Setup overview warns the file store isn't working, saying "this server's clock is wrong"
