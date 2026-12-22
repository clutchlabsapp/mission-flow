Feature: Staff read the dashboards shared with them
  Each profile is offered its own dashboards. A tile counts the same records
  as its view, and refuses someone the view isn't shared with.

  Background:
    Given a new person, {member}
    And a new person, {student}
    And I am logged in as the front desk
    When I create a new Supporter, {member}
    And I create a new Program Participant, {student}
    And I create a new Member:
      | Member name | {member}      |
      | Person      | {member}      |
      | Plan        | Family        |
      | Start date  | 12 months ago |
      | End date    | in 14 days    |
      | Status      | Active        |
    Then the record shows:
      | End date | in 14 days |

  Scenario: The front desk sees its own two dashboards, and development sees the money
    When I create a new Enrollment:
      | Enrollment | {student} – Screen printing |
      | Course     | Screen printing             |
      | Student    | {student}                   |
      | Member     | {member}                    |
      | Status     | Waitlist                    |
    Then the record shows:
      | Status | Waitlist |
    And I am offered only the "Classes" and "Membership" dashboards
    When I open the "Membership" dashboard
    Then its tiles are "Members by plan, Ending in 30 days, Revenue by source"
    And the "Ending in 30 days" tile counts at least 1
    And the "Members by plan" tile measures "records"
    And the "Members by plan" tile is a chart, with no figure of its own
    And the "Revenue by source" tile says "This tile's view is gone, or is not shared with you"
    And the "Ending in 30 days" tile on the "Membership" dashboard counts what the "Memberships ending in the next 30 days" view does
    When I open the "Classes" dashboard
    Then the "On a waitlist" tile counts at least 1
    And the "On a waitlist" tile on the "Classes" dashboard counts what the "Waitlisted students by course" view does
    When I open the "Membership" dashboard
    And I note the figure on the "Ending in 30 days" tile
    And I log in as the development director
    Then I am offered only the "Development" and "Membership" dashboards
    When I open the "Membership" dashboard
    Then the "Revenue by source" tile measures "sum of amount"
    And the "Ending in 30 days" tile shows the figure I noted

  Scenario: An enrolled student isn't counted as waiting
    When I open the "Classes" dashboard
    And I note the figure on the "On a waitlist" tile
    And I create a new Enrollment:
      | Enrollment | {student} – Screen printing |
      | Course     | Screen printing             |
      | Student    | {student}                   |
      | Status     | Enrolled                    |
    Then the record shows:
      | Status | Enrolled |
    When I open the "Classes" dashboard
    Then the "On a waitlist" tile shows the figure I noted
