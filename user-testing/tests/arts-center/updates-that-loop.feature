Feature: Records that update each other can't go round for ever
  An administrator makes crews and stages that look each other up, and keep
  totals from each other. A crew then updates its stages, which update their
  crews, which update their stages. Left alone, that would never end, and
  nobody else could save.

  Background:
    Given a new copy of MissionFlow just for this test
    And I am logged in as the admin
    When I create a new object, "Crew", with a name and nothing else
    And I create a new object, "Stage", with a name and nothing else
    And I add these lookups to the object "Crew":
      | Lookup       | Looks up |
      | Main stage   | Stage    |
      | Second stage | Stage    |
    And I add these lookups to the object "Stage":
      | Lookup      | Looks up |
      | Main crew   | Crew     |
      | Second crew | Crew     |

  Scenario: Crews and stages that keep the one changed last from each other settle, and saving goes on
    When I add these roll-ups to the object "Crew":
      | Roll-up             | Of     | Through     | Takes | Field | Latest by    |
      | Latest main stage   | Stages | Main crew   | Last  | Name  | Last changed |
      | Latest second stage | Stages | Second crew | Last  | Name  | Last changed |
    And I add these roll-ups to the object "Stage":
      | Roll-up            | Of    | Through      | Takes | Field | Latest by    |
      | Latest main crew   | Crews | Main stage   | Last  | Name  | Last changed |
      | Latest second crew | Crews | Second stage | Last  | Name  | Last changed |
    And I create a new Crew for every one of these:
      | Name       |
      | Light crew |
      | Sound crew |
    And I create a new Stage for every one of these:
      | Name          | Main crew  | Second crew |
      | Garden stage  | Light crew | Sound crew  |
      | Theater stage | Light crew | Sound crew  |
    # Now they look each other up, and one save sets the next one off.
    And I edit the Crew for every one of these:
      | Crew       | Main stage   | Second stage  |
      | Light crew | Garden stage | Theater stage |
      | Sound crew | Garden stage | Theater stage |
    # One save counts as one moment, so of those it changed, the newest is last.
    Then the Crew "Light crew" shows:
      | Latest main stage | Theater stage |
    And the Crew "Sound crew" shows:
      | Latest second stage | Theater stage |
    And the Stage "Garden stage" shows:
      | Latest main crew | Sound crew |
    And the Stage "Theater stage" shows:
      | Latest second crew | Sound crew |
    # A save that never ends would keep everyone else waiting to save.
    When I edit the Stage "Garden stage":
      | Name | Meadow stage |
    And I create a new Crew:
      | Name | Rigging crew |
    Then the record shows:
      | Name | Rigging crew |

  Scenario: Totals that add each other up are refused in Setup
    When I add these roll-ups to the object "Stage":
      | Roll-up     | Of    | Through    | Takes | Field | Latest by |
      | Crew points | Crews | Main stage | Count |       |           |
    And I add these roll-ups to the object "Crew":
      | Roll-up      | Of     | Through   | Takes | Field       | Latest by |
      | Stage points | Stages | Main crew | Sum   | Crew points |           |
    Then MissionFlow refuses to change a roll-up on the object "Stage", saying "Roll-ups can't work on themselves":
      | Roll-up     | Of    | Through    | Takes | Field        | Latest by |
      | Crew points | Crews | Main stage | Sum   | Stage points |           |
