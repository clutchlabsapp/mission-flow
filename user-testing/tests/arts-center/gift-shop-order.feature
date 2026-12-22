Feature: A gift shop order is paid for online
  The shop keeps count of its stock from its deliveries and orders. Customers
  order on a public page and pay on Square's own checkout.

  Background:
    Given I am logged in as the admin
    When I create a new Shop Item:
      | Item name | Glazed mug {n} |
      | Price     | 12.50          |
    And I create a new order form for the shop, "Gift shop orders {n}"
    And I log in as Rosa Delgado
    And I create a new Stock Delivery:
      | Delivery    | Glazed mug {n}, delivery 1 |
      | Item        | Glazed mug {n}             |
      | Quantity    | 7                          |
      | Received on | today                      |
    And I log in as Sam Okafor
    And I create a new Stock Delivery:
      | Delivery    | Glazed mug {n}, delivery 2 |
      | Item        | Glazed mug {n}             |
      | Quantity    | 5                          |
      | Received on | today                      |

  Scenario: Two deliveries by two people add up
    When I log in as Rosa Delgado
    Then the Shop Item "Glazed mug {n}" shows:
      | Stock received | 12 |
      | In stock       | 12 |

  # Pretend payments through Square's sandbox: needs SQUARE_SANDBOX_TOKEN, and is skipped without it.
  Scenario: A customer pays through Square's sandbox, and gets their money back
    Given a new person, {customer}
    And an access token for Square's sandbox
    When I log in as the admin
    And I connect Square
    And I order 6 of "Glazed mug {n}" on the "Gift shop orders {n}" form as {customer}, and pay 75.00 on Square
    And I log in as Rosa Delgado
    And I open the payment from {customer} on the "Gift shop orders {n}" form
    Then the payment of "75.00 USD" is "Paid"
    When I note the payment's id
    And I create a new Shop Order:
      | Order          | {customer}, Glazed mug {n} |
      | Item           | Glazed mug {n}             |
      | Quantity       | 6                          |
      | Customer email | {customer.email}           |
      | Amount paid    | 75                         |
      | Payment ID     | {payment}                  |
    Then the record shows:
      | Payment ID | {payment} |
    And the Shop Item "Glazed mug {n}" shows:
      | Sold     | 6 |
      | In stock | 6 |
    When I log in as the admin
    And I open the payment from {customer} on the "Gift shop orders {n}" form
    And I click "Refund" and confirm
    Then Square has been asked for the refund
