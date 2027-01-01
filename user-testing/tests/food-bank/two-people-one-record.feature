Feature: Two people change one record at once
  The intake coordinator and the admin both open the same person. If they
  change different fields, both changes are kept and nobody is asked. If they
  change the same field, whoever saves second is shown the other's value and
  chooses, rather than quietly putting the first change back.

  Scenario: Changes to different fields are both kept, without asking
    Given a new person, {guest}
    And I am logged in as the intake coordinator
    And I create a new Supporter, {guest}
    When the admin opens the Person "{guest}" to edit at the other desk
    And I edit the Person "{guest}":
      | Phone | 555-0142 |
    And the admin changes "Email" to "guest{n}@example.org" at the other desk and saves
    Then the admin's save goes through
    And the Person "{guest}" shows:
      | Phone | 555-0142             |
      | Email | guest{n}@example.org |

  Scenario: A change to the same field is stopped, and can be dropped
    Given a new person, {guest}
    And I am logged in as the intake coordinator
    And I create a new Supporter, {guest}
    When the admin opens the Person "{guest}" to edit at the other desk
    And I edit the Person "{guest}":
      | Phone | 555-0199 |
    And the admin changes "Phone" to "555-0100" at the other desk and saves
    Then the admin is told someone else changed the same fields first:
      | Field | Theirs   | Yours    |
      | Phone | 555-0199 | 555-0100 |
    When the admin drops theirs and takes mine
    Then the admin's form holds "555-0199" in "Phone"
    And the Person "{guest}" shows:
      | Phone | 555-0199 |

  Scenario: Saving over the other change replaces only the field both changed
    Given a new person, {guest}
    And I am logged in as the intake coordinator
    And I create a new Supporter, {guest}
    When the admin opens the Person "{guest}" to edit at the other desk
    And I edit the Person "{guest}":
      | Phone | 555-0199             |
      | Email | guest{n}@example.org |
    And the admin changes "Phone" to "555-0100" at the other desk and saves
    Then the admin is told someone else changed the same fields first:
      | Field | Theirs   | Yours    |
      | Phone | 555-0199 | 555-0100 |
    When the admin saves theirs over mine
    Then the Person "{guest}" shows:
      | Phone | 555-0100             |
      | Email | guest{n}@example.org |
