Feature: The education director reworks a view and a dashboard
  They count all the courses on a dashboard, then find they only care about
  the large ones. They filter the view, and the tile follows it. Both stay
  private to them, so nobody else's lists change.

  Scenario: A tile follows its view when the view is filtered
    Given I am logged in as the education director
    When I create a new view "Courses by size {n}" of Courses, with the columns "Course title, Capacity, Room"
    And I create a new dashboard "Class sizes {n}" with the big number "Courses" from the view "Courses by size {n}"
    Then the "Courses" tile on the "Class sizes {n}" dashboard counts what the "Courses by size {n}" view does
    When I edit the view "Courses by size {n}" to keep records whose "Capacity" is at least 12
    Then the view kept only the records with a "Capacity" of at least 12
    And the view shows for "Hip-hop dance":
      | Capacity | 15 |
    And the view lists every one of these:
      | Comics and zines       |
      | Watercolor landscapes |
      | Painting for families |
    And the view lists none of these:
      | Wheel throwing basics    |
      | Wheel throwing for teens |
      | Screen printing          |
      | Digital illustration     |
    And the "Courses" tile on the "Class sizes {n}" dashboard counts what the "Courses by size {n}" view does
    When I edit the dashboard "Class sizes {n}":
      | Rename the first tile to | Large classes       |
      | Add a table tile called  | Which ones          |
      | From the view            | Courses by size {n} |
    And I open the "Class sizes {n}" dashboard
    Then its tiles are "Large classes, Which ones"
    And the "Which ones" tile lists every one of these:
      | Hip-hop dance         |
      | Comics and zines      |
      | Watercolor landscapes |
      | Painting for families |
    And the "Large classes" tile on the "Class sizes {n}" dashboard counts what the "Courses by size {n}" view does
