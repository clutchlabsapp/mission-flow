// Model 1: a community food bank. Food comes in from donors and drives,
// goes out to households at its pantry and partner sites, and the work is
// done by volunteers on shifts.
import { type ModelSpec, worksEntries } from '../../lib/spec.ts'

/** Every staff member's password in test runs. */
export const PASSWORD = 'Food-bank-staff-1!'

// The groups that work through each form's entries: a form shares its
// entries by access rules on user groups, not by profile.
export const VOLUNTEER_MANAGERS = 'Volunteer managers'
export const PANTRY_GROUP = 'Pantry intake'

/** A load this heavy in pounds counts as "heavy" for the access rule below. */
export const HEAVY_LOAD = 200
/** The user groups and the access rule on Food Donations, in Setup. The
 *  weekend crew goes inside the drive helpers, so a rule that shares with
 *  the outer group reaches the volunteer in the inner one as well. */
export const OUTER_GROUP = 'Food drive helpers'
export const INNER_GROUP = 'Weekend shift crew'
export const HEAVY_RULE = 'Heavy loads go to the drive helpers'

export const foodBank: ModelSpec = {
  name: 'Food bank',

  objects: [
    {
      apiName: 'site', label: 'Site', plural: 'Sites',
      name: { label: 'Site name' },
      fields: [
        { apiName: 'siteType', label: 'Site type', type: 'picklist', options: ['Pantry', 'Mobile', 'Agency'], required: true },
        { apiName: 'address', label: 'Address', type: 'text' },
        { apiName: 'openDays', label: 'Open days', type: 'text' },
        { apiName: 'agency', label: 'Run by', type: 'reference', referenceTo: 'group', helpText: 'The partner agency that runs it, if not us.' },
      ],
    },
    {
      apiName: 'household', label: 'Household', plural: 'Households',
      name: { label: 'Household name' },
      fields: [
        { apiName: 'primaryContact', label: 'Primary contact', type: 'reference', referenceTo: 'person', required: true },
        { apiName: 'adults', label: 'Adults', type: 'number', required: true },
        { apiName: 'children', label: 'Children', type: 'number' },
        { apiName: 'seniors', label: 'Seniors', type: 'number' },
        { apiName: 'size', label: 'Size', type: 'formula', formula: 'adults + children + seniors' },
        { apiName: 'members', label: 'Members', type: 'textarea', helpText: 'Everyone else in the household, with their ages.' },
        { apiName: 'zipCode', label: 'Zip code', type: 'text', required: true },
        { apiName: 'incomeBand', label: 'Income band', type: 'picklist', options: ['Very low', 'Low', 'Moderate', 'Above limit'] },
        { apiName: 'eligibilityDate', label: 'Eligibility date', type: 'date', required: true },
        { apiName: 'dietaryNeeds', label: 'Dietary needs', type: 'multipicklist', options: ['Vegetarian', 'Halal', 'Kosher', 'Diabetic', 'Gluten-free', 'No pork'] },
        { apiName: 'referredBy', label: 'Referred by', type: 'reference', referenceTo: 'group' },
        { apiName: 'daysSinceEligible', label: 'Days since eligible', type: 'formula', formula: 'DAYSBETWEEN(eligibilityDate, TODAY())' },
      ],
    },
    {
      apiName: 'foodDonation', label: 'Food Donation', plural: 'Food Donations', sharing: 'private',
      name: { label: 'Load' },
      fields: [
        { apiName: 'received', label: 'Received', type: 'date', required: true },
        { apiName: 'donorPerson', label: 'Donor', type: 'reference', referenceTo: 'person' },
        { apiName: 'donorGroup', label: 'Donor organization', type: 'reference', referenceTo: 'group' },
        { apiName: 'category', label: 'Category', type: 'picklist', options: ['Produce', 'Canned goods', 'Dairy', 'Meat', 'Bakery', 'Dry goods', 'Mixed'], required: true },
        { apiName: 'weight', label: 'Weight (lb)', type: 'number', required: true },
        { apiName: 'estimatedValue', label: 'Estimated value', type: 'currency' },
        { apiName: 'source', label: 'Source', type: 'picklist', options: ['Food drive', 'Grocery rescue', 'Purchase', 'Individual'], required: true },
        { apiName: 'drive', label: 'Drive', type: 'reference', referenceTo: 'initiative' },
      ],
      // Loads are private, so a load shows to whoever logged it and to the groups
      // these rules share it with. The warehouse lead logs them, so they always
      // see their own; the rule below is what lets the drive helpers read the
      // heavy loads they did not log themselves.
      accessRules: [
        {
          label: HEAVY_RULE,
          groups: [OUTER_GROUP],
          access: 'Read only',
          filters: [{ field: 'Weight (lb)', op: 'at least', value: String(HEAVY_LOAD) }],
        },
      ],
    },
    {
      apiName: 'distribution', label: 'Distribution', plural: 'Distributions',
      name: { label: 'Visit' },
      fields: [
        { apiName: 'visitDate', label: 'Visit date', type: 'date', required: true },
        { apiName: 'household', label: 'Household', type: 'reference', referenceTo: 'household', required: true },
        { apiName: 'site', label: 'Site', type: 'reference', referenceTo: 'site', required: true },
        { apiName: 'pounds', label: 'Pounds', type: 'number', required: true },
        { apiName: 'items', label: 'Items', type: 'number' },
      ],
    },
    {
      apiName: 'shift', label: 'Shift', plural: 'Shifts',
      name: { label: 'Shift' },
      fields: [
        { apiName: 'site', label: 'Site', type: 'reference', referenceTo: 'site', required: true },
        { apiName: 'shiftDate', label: 'Shift date', type: 'date', required: true },
        { apiName: 'startTime', label: 'Starts', type: 'text' },
        { apiName: 'endTime', label: 'Ends', type: 'text' },
        { apiName: 'role', label: 'Role', type: 'picklist', options: ['Sorting', 'Distribution', 'Driver', 'Intake'], required: true },
        { apiName: 'slotsNeeded', label: 'Slots needed', type: 'number', required: true },
        { apiName: 'daysUntil', label: 'Days until', type: 'formula', formula: 'DAYSBETWEEN(TODAY(), shiftDate)' },
      ],
    },
    {
      apiName: 'shiftSignup', label: 'Shift Signup', plural: 'Shift Signups',
      name: { label: 'Signup' },
      fields: [
        { apiName: 'shift', label: 'Shift', type: 'reference', referenceTo: 'shift', required: true },
        { apiName: 'volunteer', label: 'Volunteer', type: 'reference', referenceTo: 'person', required: true },
        { apiName: 'status', label: 'Status', type: 'picklist', options: ['Signed up', 'Attended', 'No-show'], required: true },
        { apiName: 'hours', label: 'Hours', type: 'number' },
      ],
    },
    {
      apiName: 'initiative', label: 'Initiative', plural: 'Initiatives', existing: true,
      fields: [{ apiName: 'goalPounds', label: 'Goal (lb)', type: 'number', helpText: 'For a food drive: the pounds it aims to bring in.' }],
    },
  ],

  // Numbers each record keeps for itself from its related records: a
  // household's visits this year, a shift's places still open, a drive's
  // pounds in.
  rollups: [
    {
      object: 'household',
      fields: [
        {
          apiName: 'visitsThisYear', label: 'Visits this year', type: 'rollup',
          rollup: { of: 'Distributions', fn: 'Count', filters: [{ field: 'Visit date', op: 'is this year' }] },
        },
        {
          apiName: 'poundsThisYear', label: 'Pounds this year', type: 'rollup',
          rollup: { of: 'Distributions', fn: 'Sum', field: 'Pounds', filters: [{ field: 'Visit date', op: 'is this year' }] },
        },
        { apiName: 'lastVisit', label: 'Last visit', type: 'rollup', rollup: { of: 'Distributions', fn: 'Largest', field: 'Visit date' } },
        // First and last pick one of the visits by its date, instead of
        // comparing the dates themselves: the first visit says which site it
        // was at, the last one says how many pounds went out that day.
        {
          apiName: 'firstSite', label: 'First site', type: 'rollup',
          rollup: { of: 'Distributions', fn: 'First', field: 'Site', by: 'Visit date' },
        },
        {
          apiName: 'lastPounds', label: 'Last pounds', type: 'rollup',
          rollup: { of: 'Distributions', fn: 'Last', field: 'Pounds', by: 'Visit date' },
        },
      ],
    },
    {
      object: 'shift',
      fields: [
        {
          apiName: 'signedUp', label: 'Signed up', type: 'rollup',
          rollup: { of: 'Shift Signups', fn: 'Count', filters: [{ field: 'Status', op: 'not equal to', value: 'noShow' }] },
        },
        { apiName: 'placesLeft', label: 'Places left', type: 'formula', formula: 'slotsNeeded - signedUp' },
      ],
    },
    {
      object: 'initiative',
      fields: [{ apiName: 'poundsCollected', label: 'Pounds collected', type: 'rollup', rollup: { of: 'Food Donations', fn: 'Sum', field: 'Weight (lb)' } }],
    },
  ],

  layouts: [{ object: 'initiative', fields: ['Goal (lb)', 'Pounds collected'] }],

  relatedLists: {
    site: [{ child: 'Shifts', columns: ['Shift date', 'Role'] }, { child: 'Distributions', columns: ['Visit date', 'Pounds'] }],
    household: [{ child: 'Distributions', columns: ['Visit date', 'Site', 'Pounds'] }],
    shift: [{ child: 'Shift Signups', columns: ['Volunteer', 'Status', 'Hours'] }],
    person: [{ child: 'Shift Signups', via: 'Volunteer', columns: ['Shift', 'Status', 'Hours'] }],
    initiative: [{ child: 'Food Donations', via: 'Drive', columns: ['Received', 'Weight (lb)'] }],
  },

  profiles: [
    {
      name: 'Pantry Staff',
      objects: { People: 'creV', Relationships: 'cre', Groups: 'rV', Sites: 'r', Households: 'creV', Distributions: 'creV', Interactions: 'cre', Tasks: 'cre', 'Food Donations': 'r' },
    },
    {
      name: 'Volunteer',
      objects: { People: 'rV', Relationships: 'r', Sites: 'r', Households: 'rV', Distributions: 'cr', 'Food Donations': 'r' },
    },
    {
      name: 'Volunteer Manager',
      objects: { People: 'creV', Relationships: 'cre', Sites: 'r', Shifts: 'credV', 'Shift Signups': 'creVM', Interactions: 'cre', Tasks: 'cre', 'Food Donations': 'r' },
    },
    {
      name: 'Warehouse',
      objects: { People: 'creV', Groups: 'creV', Initiatives: 'rV', Sites: 'r', 'Food Donations': 'creVM' },
    },
    {
      name: 'Leadership',
      objects: {
        People: 'creV', Relationships: 'r', Groups: 'creV', Initiatives: 'creV', Interactions: 'cre', Tasks: 'cre', Sites: 'r',
        Households: 'rV', 'Food Donations': 'reVM', Distributions: 'rV', Shifts: 'rV', 'Shift Signups': 'rV',
      },
    },
  ],

  users: [
    { role: 'Intake coordinator', name: 'Grace Kim', email: 'grace@food.example.org', profile: 'Pantry Staff' },
    { role: 'Pantry volunteer', name: 'Luis Ortega', email: 'luis@food.example.org', profile: 'Volunteer' },
    { role: 'Volunteer coordinator', name: 'Dana Whitfield', email: 'dana@food.example.org', profile: 'Volunteer Manager' },
    { role: 'Warehouse lead', name: 'Marcus Bell', email: 'marcus@food.example.org', profile: 'Warehouse' },
    { role: 'Executive director', name: 'Helen Osei', email: 'helen@food.example.org', profile: 'Leadership' },
    { role: 'Development staff', name: 'Priyanka Shah', email: 'priyanka@food.example.org', profile: 'Leadership' },
  ],

  // User groups, in Setup › User groups. A group holds people and other
  // groups: the weekend crew goes inside the drive helpers, so the volunteer
  // in it is also in the outer group, and the access rule on Food Donations
  // that shares with the outer one reaches them. The inner group is set up
  // first, so the outer one's list of groups to go inside it offers it.
  userGroups: [
    { name: VOLUNTEER_MANAGERS, description: 'Works through volunteer sign-ups', members: ['Dana Whitfield'] },
    { name: PANTRY_GROUP, description: 'Works through pre-registrations', members: ['Grace Kim'] },
    { name: INNER_GROUP, description: 'Unloads the truck on the weekend drives', members: ['Luis Ortega'] },
    {
      name: OUTER_GROUP, description: 'Reads the heavy loads a drive brings in',
      members: ['Dana Whitfield'], groups: [INNER_GROUP],
    },
  ],

  views: [
    {
      name: 'Households served by site', object: 'distribution',
      columns: ['Visit', 'Visit date', 'Household', 'Pounds'],
      groupBy: ['Site'], totals: [{ fn: 'sum', field: 'Pounds' }],
      sharedWith: ['Pantry Staff', 'Volunteer', 'Leadership'],
    },
    {
      name: 'New households this month', object: 'household',
      columns: ['Household name', 'Primary contact', 'Zip code', 'Eligibility date'],
      filters: [{ field: 'Days since eligible', op: 'at most', value: '31' }],
      sort: { field: 'Eligibility date', direction: 'desc' },
      sharedWith: ['Pantry Staff', 'Leadership'],
    },
    {
      name: 'Households due for re-certification', object: 'household',
      columns: ['Household name', 'Primary contact', 'Eligibility date'],
      filters: [{ field: 'Days since eligible', op: 'at least', value: '365' }],
      sort: { field: 'Eligibility date', direction: 'asc' },
      sharedWith: ['Pantry Staff'],
    },
    {
      name: 'Food in by category', object: 'foodDonation',
      columns: ['Load', 'Received', 'Weight (lb)', 'Source'],
      groupBy: ['Category'], totals: [{ fn: 'sum', field: 'Weight (lb)' }],
      sharedWith: ['Warehouse', 'Leadership'],
    },
    {
      name: 'Top food donors', object: 'foodDonation',
      columns: ['Load', 'Donor', 'Donor organization', 'Weight (lb)', 'Estimated value'],
      sort: { field: 'Weight (lb)', direction: 'desc' },
      sharedWith: ['Leadership'],
    },
    {
      name: 'Food in by drive', object: 'foodDonation',
      columns: ['Load', 'Received', 'Donor', 'Donor organization', 'Weight (lb)'],
      groupBy: ['Drive'], totals: [{ fn: 'sum', field: 'Weight (lb)' }],
      sharedWith: ['Warehouse', 'Leadership'],
    },
    {
      name: 'Upcoming shifts', object: 'shift',
      columns: ['Shift', 'Site', 'Shift date', 'Role', 'Slots needed'],
      filters: [{ field: 'Days until', op: 'at least', value: '0' }, { field: 'Days until', op: 'at most', value: '14' }],
      sort: { field: 'Shift date', direction: 'asc' },
      sharedWith: ['Volunteer Manager', 'Leadership'],
    },
    {
      name: 'Unfilled shifts', object: 'shift',
      columns: ['Shift', 'Shift date', 'Role', 'Slots needed', 'Signed up', 'Places left'],
      filters: [{ field: 'Days until', op: 'at least', value: '0' }, { field: 'Places left', op: 'greater than', value: '0' }],
      sort: { field: 'Shift date', direction: 'asc' },
      sharedWith: ['Volunteer Manager', 'Leadership'],
    },
    {
      name: 'Households served this year', object: 'household',
      columns: ['Household name', 'Visits this year', 'Pounds this year', 'Last visit'],
      filters: [{ field: 'Visits this year', op: 'greater than', value: '0' }],
      sort: { field: 'Pounds this year', direction: 'desc' },
      sharedWith: ['Pantry Staff', 'Leadership'],
    },
    {
      name: 'Volunteer hours by status', object: 'shiftSignup',
      columns: ['Signup', 'Shift', 'Volunteer', 'Hours'],
      groupBy: ['Status'], totals: [{ fn: 'sum', field: 'Hours' }],
      sharedWith: ['Volunteer Manager', 'Leadership'],
    },
    {
      name: 'No-shows by volunteer', object: 'shiftSignup',
      columns: ['Signup', 'Shift', 'Volunteer'],
      filters: [{ field: 'Status', op: 'equals', value: 'noShow' }],
      groupBy: ['Volunteer'],
      sharedWith: ['Volunteer Manager', 'Leadership'],
    },
  ],

  dashboards: [
    {
      name: 'Food in and out',
      tiles: [
        { view: 'Food in by category', drawAs: 'Big number', figure: 'sum:weight', title: 'Pounds in' },
        { view: 'Households served by site', drawAs: 'Big number', figure: 'sum:pounds', title: 'Pounds out' },
        { view: 'Food in by category', drawAs: 'Pie chart', figure: 'sum:weight', title: 'Food in by category' },
        { view: 'Food in by drive', drawAs: 'Bar chart', figure: 'sum:weight', title: 'Pounds by drive' },
      ],
      sharedWith: ['Leadership', 'Warehouse'],
    },
    {
      name: 'Volunteers',
      tiles: [
        { view: 'Volunteer hours by status', drawAs: 'Bar chart', figure: 'sum:hours', title: 'Volunteer hours' },
        { view: 'No-shows by volunteer', drawAs: 'Big number', title: 'No-shows' },
        { view: 'Upcoming shifts', drawAs: 'The view’s own table', title: 'Next two weeks' },
      ],
      sharedWith: ['Volunteer Manager', 'Leadership'],
    },
  ],

  forms: [
    {
      name: 'Volunteer sign-up', slug: 'volunteer', title: 'Volunteer with us',
      questions: [
        { label: 'First name', type: 'text', required: true },
        { label: 'Last name', type: 'text', required: true },
        { label: 'Email', type: 'email', required: true },
        { label: 'Phone', type: 'phone' },
        { label: 'Shift', type: 'reference', lookupOf: 'shift', required: true, lookupShows: ['Shift', 'Shift date', 'Role'] },
        { label: 'This is my first time', name: 'firstTime', type: 'checkbox' },
        { label: 'I agree to the safety rules', name: 'safety', type: 'checkbox', required: true },
      ],
      statuses: ['New', 'Signed up', 'Done'],
      entryAccess: [worksEntries(VOLUNTEER_MANAGERS)],
      confirmation: {
        account: 'Food bank', to: 'Email', subject: 'Thanks for volunteering',
        message: 'We have your sign-up. A copy is attached, with the safety rules you agreed to. See you at your shift.',
        attachPdf: true,
      },
    },
    {
      name: 'Household pre-registration', slug: 'register', title: 'Register for food',
      questions: [
        { label: 'Your first name', name: 'firstName', type: 'text', required: true },
        { label: 'Your last name', name: 'lastName', type: 'text', required: true },
        { label: 'Phone', type: 'phone' },
        {
          label: 'Others in your household', name: 'household', type: 'repeat',
          rows: [{ label: 'Name', type: 'text', required: true }, { label: 'Age', type: 'number', required: true }],
        },
        { label: 'Zip code', name: 'zipCode', type: 'text', required: true },
        { label: 'Dietary needs', name: 'dietaryNeeds', type: 'multipicklist', options: ['Vegetarian', 'Halal', 'Kosher', 'Diabetic', 'Gluten-free', 'No pork'] },
        { label: 'Household income', name: 'incomeBand', type: 'picklist', options: ['Very low', 'Low', 'Moderate', 'Above limit'] },
        { label: 'People in the household', name: 'size', type: 'formula', formula: '1 + COUNT(household)', shownAs: 'Number' },
      ],
      statuses: ['New', 'Registered', 'Done'],
      entryAccess: [worksEntries(PANTRY_GROUP)],
    },
  ],

  homePages: [
    {
      name: 'Intake', layout: 'Two columns', profiles: ['Pantry Staff'],
      columns: [[{ view: 'New households this month' }, { view: 'Households due for re-certification' }], [{ newRecord: 'Household' }]],
    },
    {
      name: 'Pantry floor', layout: 'Two columns', profiles: ['Volunteer'],
      columns: [[{ newRecord: 'Distribution' }], [{ view: 'Households served by site' }]],
    },
    {
      name: 'Volunteer desk', layout: 'Left third', profiles: ['Volunteer Manager'],
      columns: [[{ view: 'Upcoming shifts' }], [{ dashboard: 'Volunteers' }]],
    },
    {
      name: 'Warehouse', layout: 'Two columns', profiles: ['Warehouse'],
      columns: [[{ newRecord: 'Food Donation' }], [{ view: 'Food in by category' }]],
    },
    {
      name: 'Leadership', layout: 'One column', profiles: ['Leadership'],
      columns: [[{ dashboard: 'Food in and out' }, { dashboard: 'Volunteers' }]],
    },
  ],

  // No Form entries link: the sidebar builder offers only what a profile
  // can open, and form entries are shared with groups, not profiles. Staff
  // reach their entries at /entries.
  sidebars: [
    {
      name: 'Intake', profiles: ['Pantry Staff'],
      groups: [{
        title: 'Intake',
        items: [
          { type: 'App page', title: 'Home' }, { type: 'Object', title: 'People' },
          { type: 'Object', title: 'Households' }, { type: 'Object', title: 'Distributions' },
        ],
      }],
    },
    {
      name: 'Pantry floor', profiles: ['Volunteer'],
      groups: [{ title: 'Pantry', items: [{ type: 'App page', title: 'Home' }, { type: 'Object', title: 'Households' }, { type: 'Object', title: 'Distributions' }] }],
    },
    {
      name: 'Volunteer desk', profiles: ['Volunteer Manager'],
      groups: [
        {
          title: 'Volunteers',
          items: [
            { type: 'App page', title: 'Home' }, { type: 'Object', title: 'Shifts' },
            { type: 'Object', title: 'Shift Signups' }, { type: 'Object', title: 'People' },
          ],
        },
        { title: 'Reports', items: [{ type: 'View', title: 'Upcoming shifts' }, { type: 'View', title: 'No-shows by volunteer' }] },
      ],
    },
    {
      name: 'Warehouse', profiles: ['Warehouse'],
      groups: [{
        title: 'Warehouse',
        items: [
          { type: 'App page', title: 'Home' }, { type: 'Object', title: 'Food Donations' }, { type: 'Object', title: 'Groups' },
          { type: 'Object', title: 'People' }, { type: 'View', title: 'Food in by drive' },
        ],
      }],
    },
    {
      name: 'Leadership', profiles: ['Leadership'],
      groups: [
        {
          title: 'Overview',
          items: [
            { type: 'App page', title: 'Home' }, { type: 'Object', title: 'Initiatives' }, { type: 'Object', title: 'People' },
            { type: 'Object', title: 'Groups' },
          ],
        },
        { title: 'Reports', items: [{ type: 'App page', title: 'Views' }, { type: 'App page', title: 'Dashboards' }] },
      ],
    },
  ],

  emailAccounts: [
    {
      name: 'Food bank', fromAddress: 'hello@food.example.org', fromName: 'Northside Community Food Bank',
      server: 'mail.food.example.org', profiles: ['Leadership', 'Volunteer Manager'],
    },
  ],
}
