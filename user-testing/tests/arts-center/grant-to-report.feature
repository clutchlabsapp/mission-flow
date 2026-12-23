Feature: A grant from application to final report
  The development director tracks each grant through its deadlines, so no
  report is ever late.

  Background:
    Given I am logged in as the development director
    When I create a new Group:
      | Name    | Harbor Arts Fund {n}             |
      | Type    | Foundation                       |
      | Website | https://harborfund{n}.example.org |
    And I create a new Grant:
      | Grant name           | Youth ceramics {n}   |
      | Funder               | Harbor Arts Fund {n} |
      | Stage                | Prospect             |
      | Amount asked         | 24000                |
      | Application deadline | in 20 days           |
    And I edit the Grant "Youth ceramics {n}":
      | Stage | Applied |
    Then the record shows:
      | Stage | Applied |

  Scenario: A declined grant stays in the pipeline, with no report due
    When I edit the Grant "Youth ceramics {n}":
      | Stage | Declined |
    And I open the "Grant pipeline by stage" view
    Then the view lists "Youth ceramics {n}" under "Declined"
    When I open the "Grant reports due in the next 60 days" view
    Then the view doesn't list "Youth ceramics {n}"

  Scenario: A grant is awarded, paid and reported on
    When I edit the Grant "Youth ceramics {n}":
      | Stage          | Awarded    |
      | Amount awarded | 19200      |
      | Report due     | in 50 days |
    Then the record shows:
      | Amount awarded | 19200 |
    When I create a new Transaction:
      | Direction      | Incoming             |
      | Amount         | 19200                |
      | Stage          | Received             |
      | Date           | today                |
      | Method         | Bank Transfer        |
      | Group          | Harbor Arts Fund {n} |
      | Revenue source | Grants               |
      | Restriction    | Unrestricted         |
    # The reminder is due 30 days before the report.
    And I create a new Task:
      | Subject  | Write the report for Youth ceramics {n} |
      | Status   | Open                                    |
      | Priority | High                                    |
      | Due Date | in 20 days                              |
      | Group    | Harbor Arts Fund {n}                    |
    And I open the "Grant reports due in the next 60 days" view
    Then the view lists "Youth ceramics {n}"
    When I open the address "/o/task"
    And I click "Write the report for Youth ceramics {n}" in the list
    And I edit the Task "Write the report for Youth ceramics {n}":
      | Status | Done |
    Then the record shows:
      | Status | Done |

  Scenario: A restricted grant is tied to its program and paid in two parts
    When I create a new Initiative:
      | Name       | Youth ceramics {n} program |
      | Type       | Grant Cycle                |
      | Status     | Active                     |
      | Start Date | today                      |
      | End Date   | in 365 days                |
    And I edit the Grant "Youth ceramics {n}":
      | Stage          | Awarded                    |
      | Amount awarded | 24000                      |
      | Report due     | in 25 days                 |
      | Restriction    | Spend on the program only  |
      | Program        | Youth ceramics {n} program |
    Then the record shows:
      | Amount awarded | 24000                      |
      | Restriction    | Spend on the program only  |
      | Program        | Youth ceramics {n} program |
    When I create a new Transaction:
      | Direction      | Incoming             |
      | Amount         | 12000                |
      | Stage          | Received             |
      | Date           | today                |
      | Method         | Bank Transfer        |
      | Group          | Harbor Arts Fund {n} |
      | Revenue source | Grants               |
      | Restriction    | Program Restricted   |
    And I create a new Transaction:
      | Direction      | Incoming             |
      | Amount         | 12000                |
      | Stage          | Committed            |
      | Date           | in 180 days          |
      | Method         | Bank Transfer        |
      | Group          | Harbor Arts Fund {n} |
      | Revenue source | Grants               |
      | Restriction    | Program Restricted   |
    Then the record shows:
      | Stage       | Committed          |
      | Restriction | Program Restricted |
    When I open the "Grant reports due in the next 60 days" view
    Then the view lists "Youth ceramics {n}"
