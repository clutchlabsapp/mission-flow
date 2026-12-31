// Model 3 in the plan, built first: a community arts center funded by
// members, class fees and grants. About 1,800 members, three terms a year
// of 40 classes, 6 exhibitions, 12 staff and 30 teaching artists.
import { type ModelSpec, worksEntries } from '../../lib/spec.ts'

export const PASSWORD = 'Arts-center-staff-1!'

// The groups that work through each form's entries: a form shares its
// entries by access rules on user groups, not by profile.
export const FRONT_DESK_GROUP = 'Front desk team'

// The attendance bar an access rule on Exhibitions filters on, and the two
// user groups that rule shares the season records with.
export const ATTENDANCE_BAR = 100
export const TEAM_GROUP = 'Exhibition team'
export const LEADERSHIP_GROUP = 'Arts leadership'
export const SEASON_RULE = 'Leadership reads the season'

export const artsCenter: ModelSpec = {
  name: 'Arts center',

  objects: [
    {
      apiName: 'membershipPlan', label: 'Membership Plan', plural: 'Membership Plans',
      name: { label: 'Plan name' },
      fields: [
        { apiName: 'price', label: 'Price', type: 'currency', required: true },
        { apiName: 'lengthMonths', label: 'Length (months)', type: 'number', required: true },
        { apiName: 'classDiscount', label: 'Class discount', type: 'percent', helpText: 'Taken off every class fee for members on this plan.' },
      ],
    },
    {
      apiName: 'member', label: 'Member', plural: 'Members',
      name: { label: 'Member name' },
      fields: [
        { apiName: 'person', label: 'Person', type: 'reference', referenceTo: 'person', required: true },
        { apiName: 'plan', label: 'Plan', type: 'reference', referenceTo: 'membershipPlan', required: true },
        { apiName: 'startDate', label: 'Start date', type: 'date', required: true },
        { apiName: 'endDate', label: 'End date', type: 'date' },
        { apiName: 'status', label: 'Status', type: 'picklist', options: ['Active', 'Lapsed', 'Cancelled'], required: true },
        { apiName: 'autoRenew', label: 'Auto-renew', type: 'checkbox' },
        { apiName: 'renewalCount', label: 'Renewals', type: 'number' },
        { apiName: 'daysToEnd', label: 'Days to end', type: 'formula', formula: 'DAYSBETWEEN(TODAY(), endDate)' },
      ],
    },
    {
      apiName: 'course', label: 'Course', plural: 'Courses',
      name: { label: 'Course title' },
      fields: [
        { apiName: 'term', label: 'Term', type: 'reference', referenceTo: 'initiative', required: true },
        { apiName: 'teachingArtist', label: 'Teaching artist', type: 'reference', referenceTo: 'person' },
        { apiName: 'room', label: 'Room', type: 'picklist', options: ['Ceramics studio', 'Print shop', 'Painting studio', 'Dance studio', 'Digital lab'] },
        { apiName: 'dayAndTime', label: 'Day and time', type: 'text' },
        { apiName: 'sessions', label: 'Sessions', type: 'number' },
        { apiName: 'capacity', label: 'Capacity', type: 'number', required: true },
        { apiName: 'fee', label: 'Fee', type: 'currency', required: true },
        { apiName: 'ageRange', label: 'Age range', type: 'picklist', options: ['Kids 6-12', 'Teens 13-17', 'Adults', 'All ages'] },
      ],
    },
    {
      apiName: 'enrollment', label: 'Enrollment', plural: 'Enrollments',
      name: { label: 'Enrollment' },
      fields: [
        { apiName: 'course', label: 'Course', type: 'reference', referenceTo: 'course', required: true },
        { apiName: 'student', label: 'Student', type: 'reference', referenceTo: 'person', required: true },
        { apiName: 'member', label: 'Member', type: 'reference', referenceTo: 'member', helpText: 'The membership whose discount applies, if any.' },
        { apiName: 'status', label: 'Status', type: 'picklist', options: ['Enrolled', 'Waitlist', 'Withdrawn'], required: true },
        { apiName: 'discountApplied', label: 'Discount applied', type: 'percent' },
        { apiName: 'paidAmount', label: 'Paid amount', type: 'currency' },
        { apiName: 'attendanceCount', label: 'Classes attended', type: 'number' },
        // When the enrollment was made. Optional, so the first/last roll-ups above
        // pass over enrollments that have no date here.
        { apiName: 'enrolledOn', label: 'Enrolled on', type: 'date' },
      ],
    },
    {
      apiName: 'exhibition', label: 'Exhibition', plural: 'Exhibitions', sharing: 'private',
      name: { label: 'Title' },
      fields: [
        { apiName: 'openDate', label: 'Opens', type: 'date', required: true },
        { apiName: 'closeDate', label: 'Closes', type: 'date' },
        { apiName: 'curator', label: 'Curator', type: 'reference', referenceTo: 'person' },
        { apiName: 'artists', label: 'Artists', type: 'textarea' },
        { apiName: 'attendance', label: 'Attendance', type: 'number' },
        { apiName: 'initiative', label: 'Season', type: 'reference', referenceTo: 'initiative' },
      ],
      // Exhibitions are private, so a record shows to its owner and to the groups
      // these rules share it with. Education owns them; the rule below shares with
      // the outer group only, so Tomás Ruiz, who is in the group inside it, reads
      // the ones that pass the filter through that nesting.
      accessRules: [
        {
          label: SEASON_RULE,
          groups: [LEADERSHIP_GROUP],
          access: 'Read only',
          filters: [{ field: 'Attendance', op: 'at least', value: String(ATTENDANCE_BAR) }],
        },
      ],
    },
    {
      apiName: 'grant', label: 'Grant', plural: 'Grants',
      name: { label: 'Grant name' },
      fields: [
        { apiName: 'funder', label: 'Funder', type: 'reference', referenceTo: 'group', required: true },
        { apiName: 'stage', label: 'Stage', type: 'picklist', options: ['Prospect', 'Applied', 'Awarded', 'Declined'], required: true },
        { apiName: 'amountAsked', label: 'Amount asked', type: 'currency' },
        { apiName: 'amountAwarded', label: 'Amount awarded', type: 'currency' },
        { apiName: 'deadline', label: 'Application deadline', type: 'date' },
        { apiName: 'reportDue', label: 'Report due', type: 'date' },
        { apiName: 'restriction', label: 'Restriction', type: 'text' },
        { apiName: 'program', label: 'Program', type: 'reference', referenceTo: 'initiative' },
        { apiName: 'daysToReport', label: 'Days to report', type: 'formula', formula: 'DAYSBETWEEN(TODAY(), reportDue)' },
      ],
    },
    {
      // Dues, class fees, tickets and grants all arrive as Transactions.
      apiName: 'transaction', label: 'Transaction', plural: 'Transactions', existing: true,
      fields: [
        { apiName: 'revenueSource', label: 'Revenue source', type: 'picklist', options: ['Dues', 'Class fees', 'Tickets', 'Grants', 'Gifts'] },
      ],
    },
    // The gift shop: what it sells, the stock that comes in, and the orders
    // paid for on the public order page. An item's stock is a roll-up of
    // both, so nobody types it in.
    {
      apiName: 'shopItem', label: 'Shop Item', plural: 'Shop Items',
      name: { label: 'Item name' },
      fields: [{ apiName: 'price', label: 'Price', type: 'currency', required: true }],
    },
    {
      apiName: 'stockDelivery', label: 'Stock Delivery', plural: 'Stock Deliveries',
      name: { label: 'Delivery' },
      fields: [
        { apiName: 'item', label: 'Item', type: 'reference', referenceTo: 'shopItem', required: true },
        { apiName: 'quantity', label: 'Quantity', type: 'number', required: true },
        { apiName: 'receivedOn', label: 'Received on', type: 'date' },
      ],
    },
    {
      apiName: 'shopOrder', label: 'Shop Order', plural: 'Shop Orders',
      name: { label: 'Order' },
      fields: [
        { apiName: 'item', label: 'Item', type: 'reference', referenceTo: 'shopItem', required: true },
        { apiName: 'quantity', label: 'Quantity', type: 'number', required: true },
        { apiName: 'customerEmail', label: 'Customer email', type: 'email' },
        { apiName: 'amountPaid', label: 'Amount paid', type: 'currency' },
        { apiName: 'paymentId', label: 'Payment ID', type: 'text', helpText: "The payment service's id for the payment." },
      ],
    },
  ],

  // Each course keeps its own numbers: who is in it, who is waiting, what
  // they paid, and the places left.
  rollups: [{
    object: 'shopItem',
    fields: [
      { apiName: 'stockReceived', label: 'Stock received', type: 'rollup', rollup: { of: 'Stock Deliveries', fn: 'Sum', field: 'Quantity' } },
      { apiName: 'sold', label: 'Sold', type: 'rollup', rollup: { of: 'Shop Orders', fn: 'Sum', field: 'Quantity' } },
      { apiName: 'inStock', label: 'In stock', type: 'formula', formula: 'BLANKVALUE(stockReceived, 0) - BLANKVALUE(sold, 0)' },
    ],
  }, {
    object: 'course',
    fields: [
      {
        apiName: 'enrolled', label: 'Enrolled', type: 'rollup',
        rollup: { of: 'Enrollments', fn: 'Count', filters: [{ field: 'Status', op: 'equals', value: 'enrolled' }] },
      },
      {
        apiName: 'waitlisted', label: 'Waitlisted', type: 'rollup',
        rollup: { of: 'Enrollments', fn: 'Count', filters: [{ field: 'Status', op: 'equals', value: 'waitlist' }] },
      },
      {
        apiName: 'feesCollected', label: 'Fees collected', type: 'rollup',
        rollup: { of: 'Enrollments', fn: 'Sum', field: 'Paid amount', filters: [{ field: 'Status', op: 'equals', value: 'enrolled' }] },
      },
      // The first and last roll-ups read the class list like a front desk does: who signed up
      // first, and how much the most recent enrollment paid. `by` is the date the roll-up
      // sorts on; an enrollment with no date there is passed over.
      {
        apiName: 'firstEnrolled', label: 'First enrollment', type: 'rollup',
        rollup: { of: 'Enrollments', fn: 'First', field: 'Student', by: 'Enrolled on' },
      },
      {
        apiName: 'lastPaid', label: 'Last enrollment paid', type: 'rollup',
        rollup: { of: 'Enrollments', fn: 'Last', field: 'Paid amount', by: 'Enrolled on' },
      },
      { apiName: 'placesLeft', label: 'Places left', type: 'formula', formula: 'capacity - enrolled' },
    ],
  }],

  /** Fields added to objects that already have a page layout. */
  layouts: [{ object: 'transaction', fields: ['revenueSource'] }],

  profiles: [
    {
      name: 'Front Desk',
      objects: {
        People: 'cre', Relationships: 'cre', Groups: 'cre', Memberships: 'cre', Transactions: 'cre', Interactions: 'cre', Tasks: 'cre',
        'Membership Plans': 'r', Members: 'cre', Courses: 'r', Enrollments: 'cre',
        'Shop Items': 'r', 'Stock Deliveries': 'cre', 'Shop Orders': 'cre',
        // Reading the season records is what an access rule shares, so the front
        // desk can open Exhibitions but still sees only the records a rule
        // reaches them for - which is none, as no rule there names their group.
        Exhibitions: 'r',
      },
    },
    {
      name: 'Education',
      objects: {
        People: 'cre', Relationships: 'cre', Initiatives: 'cre', Interactions: 'cre', Tasks: 'cre',
        'Membership Plans': 'r', Members: 'r', Courses: 'cred', Enrollments: 'creVM', Exhibitions: 'cre',
      },
    },
    {
      name: 'Development',
      objects: {
        People: 'creV', Relationships: 'cre', Groups: 'creV', Initiatives: 'cre', Transactions: 'creV', Interactions: 'cre', Tasks: 'cre',
        'Membership Plans': 'r', Members: 'rV', Grants: 'cred', Exhibitions: 'r',
      },
    },
  ],

  users: [
    { role: 'Front desk', name: 'Rosa Delgado', email: 'rosa@arts.example.org', profile: 'Front Desk' },
    { role: 'Front desk', name: 'Sam Okafor', email: 'sam@arts.example.org', profile: 'Front Desk' },
    { role: 'Education director', name: 'Priya Nair', email: 'priya@arts.example.org', profile: 'Education' },
    { role: 'Development director', name: 'Tomás Ruiz', email: 'tomas@arts.example.org', profile: 'Development' },
  ],

  // User groups, in Setup › User groups. A group holds people and other
  // groups: the exhibition team goes inside the leadership group, so Tomás
  // is in both, and an access rule that shares with the outer group reaches
  // him as well as Priya. The inner group is set up first, so the outer
  // one's list of groups to go inside it offers it.
  userGroups: [
    { name: FRONT_DESK_GROUP, description: 'Works through the join and class forms', members: ['Rosa Delgado', 'Sam Okafor'] },
    { name: 'Exhibition team', description: 'Reads the season records', members: ['Tomás Ruiz'] },
    {
      name: 'Arts leadership', description: 'Everyone who leads a program',
      members: ['Priya Nair'], groups: ['Exhibition team'],
    },
  ],

  views: [
    {
      name: 'Members by plan and status', object: 'member',
      columns: ['Member name', 'Plan', 'Status', 'End date'],
      groupBy: ['Plan', 'Status'],
      sharedWith: ['Front Desk', 'Development'],
    },
    {
      name: 'Memberships ending in the next 30 days', object: 'member',
      columns: ['Member name', 'Person', 'Plan', 'End date', 'Auto-renew'],
      filters: [
        { field: 'Status', op: 'equals', value: 'active' },
        { field: 'Days to end', op: 'at least', value: '0' },
        { field: 'Days to end', op: 'at most', value: '30' },
      ],
      sort: { field: 'End date', direction: 'asc' },
      sharedWith: ['Front Desk', 'Development'],
    },
    {
      name: 'Lapsed members not renewed in 90 days', object: 'member',
      columns: ['Member name', 'Person', 'Plan', 'End date'],
      filters: [
        { field: 'Status', op: 'equals', value: 'lapsed' },
        { field: 'Days to end', op: 'at most', value: '-90' },
      ],
      sort: { field: 'End date', direction: 'desc' },
      sharedWith: ['Development'],
    },
    {
      name: 'Enrollments by course', object: 'enrollment',
      columns: ['Enrollment', 'Course', 'Student', 'Paid amount'],
      filters: [{ field: 'Status', op: 'equals', value: 'enrolled' }],
      groupBy: ['Course'],
      totals: [{ fn: 'sum', field: 'Paid amount' }],
      sharedWith: ['Education', 'Front Desk'],
    },
    {
      name: 'Waitlisted students by course', object: 'enrollment',
      columns: ['Enrollment', 'Course', 'Student'],
      filters: [{ field: 'Status', op: 'equals', value: 'waitlist' }],
      groupBy: ['Course'],
      sharedWith: ['Front Desk', 'Education'],
    },
    {
      name: 'Course fill', object: 'course',
      columns: ['Course title', 'Capacity', 'Enrolled', 'Places left', 'Waitlisted', 'Fees collected'],
      sort: { field: 'Enrolled', direction: 'desc' },
      sharedWith: ['Education', 'Front Desk'],
    },
    {
      name: 'Revenue by source', object: 'transaction',
      columns: ['Transaction Number', 'Date', 'Amount', 'Revenue source', 'Person'],
      filters: [{ field: 'Direction', op: 'equals', value: 'incoming' }],
      groupBy: ['Revenue source'],
      totals: [{ fn: 'sum', field: 'Amount' }],
      sharedWith: ['Development'],
    },
    {
      name: 'Grant pipeline by stage', object: 'grant',
      columns: ['Grant name', 'Funder', 'Stage', 'Amount asked', 'Amount awarded'],
      groupBy: ['Stage'],
      totals: [{ fn: 'sum', field: 'Amount asked' }],
      sharedWith: ['Development'],
    },
    {
      name: 'Grant reports due in the next 60 days', object: 'grant',
      columns: ['Grant name', 'Funder', 'Amount awarded', 'Report due'],
      filters: [
        { field: 'Stage', op: 'equals', value: 'awarded' },
        { field: 'Days to report', op: 'at least', value: '0' },
        { field: 'Days to report', op: 'at most', value: '60' },
      ],
      sort: { field: 'Report due', direction: 'asc' },
      sharedWith: ['Development'],
    },
  ],

  dashboards: [
    {
      name: 'Membership',
      tiles: [
        { view: 'Members by plan and status', drawAs: 'Column chart', title: 'Members by plan' },
        { view: 'Memberships ending in the next 30 days', drawAs: 'Big number', title: 'Ending in 30 days' },
        { view: 'Revenue by source', drawAs: 'Bar chart', figure: 'sum:amount', title: 'Revenue by source' },
      ],
      sharedWith: ['Front Desk', 'Development'],
    },
    {
      name: 'Classes',
      tiles: [
        { view: 'Enrollments by course', drawAs: 'Bar chart', title: 'Students per course' },
        { view: 'Waitlisted students by course', drawAs: 'Big number', title: 'On a waitlist' },
      ],
      sharedWith: ['Education', 'Front Desk'],
    },
    {
      name: 'Development',
      tiles: [
        { view: 'Grant pipeline by stage', drawAs: 'Bar chart', figure: 'sum:amountAsked', title: 'Grant pipeline' },
        { view: 'Grant reports due in the next 60 days', drawAs: 'The view’s own table', title: 'Reports due' },
        { view: 'Revenue by source', drawAs: 'Pie chart', figure: 'sum:amount', title: 'Where money comes from' },
      ],
      sharedWith: ['Development'],
    },
  ],

  forms: [
    {
      name: 'Join or renew', slug: 'join', title: 'Join the arts center',
      questions: [
        { label: 'First name', type: 'text', required: true },
        { label: 'Last name', type: 'text', required: true },
        { label: 'Email', type: 'email', required: true },
        { label: 'Phone', type: 'phone' },
        { label: 'Plan', type: 'picklist', options: ['Individual', 'Family', 'Patron'], required: true },
        {
          label: 'Household members', name: 'household', type: 'repeat', shownWhen: 'plan = "Family"',
          rows: [{ label: 'Name', type: 'text', required: true }, { label: 'Age', type: 'number' }],
        },
        { label: 'Renew automatically each year', name: 'autoRenew', type: 'checkbox' },
        {
          label: 'Amount', type: 'formula', shownAs: 'Amount of money',
          formula: 'IF(plan = "Patron", 250, IF(plan = "Family", 120 + 15 * COUNT(household.name), 60))',
        },
      ],
      statuses: ['New', 'Member created', 'Done'],
      entryAccess: [worksEntries(FRONT_DESK_GROUP)],
      confirmation: {
        account: 'Arts center', to: 'Email', subject: 'Welcome to Riverside Arts Center',
        message: 'Thank you for joining. A copy of what you sent us is attached; the front desk will be in touch about payment.',
        attachPdf: true,
      },
    },
    {
      name: 'Class registration', slug: 'classes', title: 'Sign up for a class',
      questions: [
        { label: "Student's first name", name: 'firstName', type: 'text', required: true },
        { label: "Student's last name", name: 'lastName', type: 'text', required: true },
        { label: "Student's age", name: 'age', type: 'number', required: true },
        { label: 'Email for updates', name: 'email', type: 'email', required: true },
        {
          label: 'Class', name: 'course', type: 'reference', lookupOf: 'course', required: true,
          lookupShows: ['Course title', 'Day and time', 'Age range'], lookupReads: ['Fee'],
        },
        { label: 'I am a member', name: 'member', type: 'checkbox' },
        { label: 'Fee', type: 'formula', shownAs: 'Amount of money', formula: 'course.fee * IF(member, 0.9, 1)' },
      ],
      statuses: ['New', 'Enrolled', 'Waitlisted', 'Done'],
      entryAccess: [worksEntries(FRONT_DESK_GROUP)],
    },
  ],

  homePages: [
    {
      name: 'Front desk', layout: 'Two columns', profiles: ['Front Desk'],
      columns: [
        [{ view: 'Waitlisted students by course' }, { view: 'Memberships ending in the next 30 days' }],
        [{ newRecord: 'Member' }],
      ],
    },
    {
      name: 'Education', layout: 'Right third', profiles: ['Education'],
      columns: [[{ dashboard: 'Classes' }], [{ view: 'Waitlisted students by course' }]],
    },
    {
      name: 'Development', layout: 'Left third', profiles: ['Development'],
      columns: [[{ view: 'Grant reports due in the next 60 days' }], [{ dashboard: 'Development' }]],
    },
  ],

  // No Form entries link: the sidebar builder offers only what a profile
  // can open, and form entries are shared with groups, not profiles. Staff
  // reach their entries at /entries.
  sidebars: [
    {
      name: 'Front desk', profiles: ['Front Desk'],
      groups: [
        {
          title: 'Today',
          items: [
            { type: 'App page', title: 'Home' },
            { type: 'Object', title: 'People' }, { type: 'Object', title: 'Members' }, { type: 'Object', title: 'Enrollments' },
          ],
        },
        {
          title: 'Look up',
          items: [
            { type: 'Object', title: 'Courses' }, { type: 'Object', title: 'Membership Plans' },
            { type: 'View', title: 'Waitlisted students by course' },
          ],
        },
      ],
    },
    {
      name: 'Education', profiles: ['Education'],
      groups: [
        {
          title: 'Teaching',
          items: [
            { type: 'App page', title: 'Home' }, { type: 'Object', title: 'Courses' }, { type: 'Object', title: 'Enrollments' },
            { type: 'Object', title: 'Initiatives' }, { type: 'Object', title: 'Exhibitions' },
          ],
        },
        { title: 'Reports', items: [{ type: 'App page', title: 'Views' }, { type: 'App page', title: 'Dashboards' }] },
      ],
    },
    {
      name: 'Development', profiles: ['Development'],
      groups: [
        {
          title: 'Fundraising',
          items: [
            { type: 'App page', title: 'Home' }, { type: 'Object', title: 'Grants' }, { type: 'Object', title: 'People' },
            { type: 'Object', title: 'Groups' }, { type: 'Object', title: 'Transactions' }, { type: 'Object', title: 'Members' },
          ],
        },
        { title: 'Reports', items: [{ type: 'App page', title: 'Views' }, { type: 'App page', title: 'Dashboards' }] },
      ],
    },
  ],
  emailAccounts: [
    {
      name: 'Arts center', fromAddress: 'hello@arts.example.org', fromName: 'Riverside Arts Center',
      server: 'mail.arts.example.org', profiles: ['Front Desk', 'Education', 'Development'],
    },
  ],
}
