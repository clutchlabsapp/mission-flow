Feature: A form on a partner's website
  The admin copies the code for a form, and a partner pastes it into their
  own site. Visitors fill it in there, and the front desk gets their entries.

  @english-only
  Scenario: Visitors send the form from the partner's site, in both of its looks
    Given a new person, {first}
    And a new person, {second}
    And I am logged in as the admin
    When I create a new form for studio visits, "Studio visits {n}"
    And I add its code to the partner's page "/ours", in "MissionFlow's look"
    And I add its code to the partner's page "/theirs", in "The site's own look"
    And I open the languages and let people choose "Spanish"
    Then the form on the partner's page "/ours" keeps its own colours
    And the form on the partner's page "/theirs" takes the partner's colours
    And the form on the partner's page "/ours" points out missing answers, and sends nothing
    And the form on the partner's page "/theirs" points out missing answers, and sends nothing
    When I fill in the form on the partner's page "/ours":
      | Your name        | {first}  |
      | Which studio?    | Ceramics |
      | How many of you? | 2        |
    And I fill in the form on the partner's page "/theirs":
      | Your name        | {second} |
      | Which studio?    | Dance    |
      | How many of you? | 5        |
    Then a visitor who reads Spanish is told what they missed in Spanish on the partner's page "/ours"
    When I log in as the front desk
    And I open the "Studio visits {n}" entries
    Then there are 2 entries
    And there is 1 entry with "{first}" and "Ceramics"
    And there is 1 entry with "{second}" and "Dance"
