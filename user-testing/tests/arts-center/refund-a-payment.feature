Feature: A ticket is refunded
  Two people pay for a workshop and one can't come. The front desk can't
  refund a payment until the admin lets their profile. Square's side is a
  stand-in on this machine, so this needs no account.

  Scenario: The front desk is allowed to refund one ticket, and the other stays paid
    Given a new copy of MissionFlow with a pretend Square
    And a new person, {cancels}
    And a new person, {comes}
    And I am logged in as the admin
    When I connect Square
    Then I see "Connected to Stand-in Arts"
    When I create a new ticket form, "Workshop tickets {n}", at 45.50 a ticket
    And I buy a ticket on the "Workshop tickets {n}" form as {cancels}, for "45.50"
    And I buy a ticket on the "Workshop tickets {n}" form as {comes}, for "45.50"
    And I log in as the front desk
    And I open the payment from {cancels} on the "Workshop tickets {n}" form
    Then the payment of "45.50 USD" is "Paid"
    And there is no "Refund" button
    When I log in as the admin
    And I edit the profile "Front Desk" to allow "Refund payments"
    And I log in as the front desk
    And I open the payment from {cancels} on the "Workshop tickets {n}" form
    And I click "Refund" and think better of it
    Then the payment of "45.50 USD" is "Paid"
    And Square has been asked for no refunds
    When I click "Refund" and confirm "Refund 45.50 USD in full? The payment service gives it back to the payer."
    Then the payment of "45.50 USD" is "Refunded"
    And there is no "Refund" button
    And Square has been asked for one refund of 45.50 USD
    When I open the payment from {cancels} on the "Workshop tickets {n}" form
    Then the payment of "45.50 USD" is "Refunded"
    When I open the payment from {comes} on the "Workshop tickets {n}" form
    Then the payment of "45.50 USD" is "Paid"
