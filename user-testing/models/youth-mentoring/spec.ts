// Model 2: a youth mentoring program. It pairs young people aged 10 to 18
// with trained adult volunteers for at least a year, follows each young
// person from referral to match to outcomes, and checks every mentor's
// safety clearances. Matches and check-ins are private: each match support
// specialist sees only their own, and one user group shares matches with the
// recruitment coordinators who check a mentor's file against them.
import { type ModelSpec, worksEntries } from '../../lib/spec.ts'

export const PASSWORD = 'Mentoring-staff-1!'

// The groups that work through each form's entries: a form shares its
// entries by access rules on user groups, not by profile.
export const RECRUITMENT_GROUP = 'Recruitment team'
export const PROGRAM_GROUP = 'Program staff'
export const SUPPORT_GROUP = 'Match support'
/** The group an access rule shares matches with, and the one inside it. */
export const READER_GROUP = 'Match readers'
export const CHECKER_GROUP = 'Recruitment checkers'
export const MATCH_RULE = 'Checkers read the match file'

export const INTERESTS = ['Sports', 'Art', 'Music', 'Science', 'Reading', 'Gaming', 'Cooking', 'Outdoors']

export const youthMentoring: ModelSpec = {
  name: 'Youth mentoring',

  objects: [
    {
      apiName: 'youthProfile', label: 'Youth Profile', plural: 'Youth Profiles',
      name: { label: 'Youth name' },
      fields: [
        { apiName: 'youth', label: 'Young person', type: 'reference', referenceTo: 'person', required: true },
        { apiName: 'guardian', label: 'Guardian', type: 'reference', referenceTo: 'person' },
        { apiName: 'school', label: 'School', type: 'reference', referenceTo: 'group' },
        { apiName: 'grade', label: 'Grade', type: 'number', required: true },
        { apiName: 'referralSource', label: 'Referred by', type: 'picklist', options: ['School counselor', 'Parent', 'Self', 'Agency'] },
        { apiName: 'interests', label: 'Interests', type: 'multipicklist', options: INTERESTS },
        { apiName: 'enrolledDate', label: 'Enrolled', type: 'date', required: true },
        { apiName: 'status', label: 'Status', type: 'picklist', options: ['Waiting', 'Matched', 'Closed'], required: true },
        { apiName: 'daysWaiting', label: 'Days since enrolled', type: 'formula', formula: 'DAYSBETWEEN(enrolledDate, TODAY())' },
      ],
    },
    {
      apiName: 'mentorApplication', label: 'Mentor Application', plural: 'Mentor Applications',
      name: { label: 'Application' },
      fields: [
        { apiName: 'mentor', label: 'Mentor', type: 'reference', referenceTo: 'person', required: true },
        { apiName: 'appliedDate', label: 'Applied', type: 'date', required: true },
        { apiName: 'stage', label: 'Stage', type: 'picklist', options: ['Applied', 'Interviewed', 'References', 'Background check', 'Trained', 'Approved', 'Declined'], required: true },
        { apiName: 'interviewDate', label: 'Interviewed on', type: 'date' },
        { apiName: 'trainingDate', label: 'Trained on', type: 'date' },
        { apiName: 'clearedUntil', label: 'Cleared until', type: 'date', helpText: 'The earliest date one of their background checks expires.' },
        { apiName: 'interests', label: 'Interests', type: 'multipicklist', options: INTERESTS },
        { apiName: 'availability', label: 'Availability', type: 'text' },
      ],
    },
    {
      apiName: 'backgroundCheck', label: 'Background Check', plural: 'Background Checks',
      name: { label: 'Check' },
      fields: [
        { apiName: 'application', label: 'Application', type: 'reference', referenceTo: 'mentorApplication', required: true },
        { apiName: 'checkType', label: 'Check type', type: 'picklist', options: ['Criminal', 'Driving', 'References'], required: true },
        { apiName: 'requested', label: 'Requested', type: 'date', required: true },
        { apiName: 'result', label: 'Result', type: 'picklist', options: ['Pending', 'Clear', 'Failed'], required: true },
        { apiName: 'clearedOn', label: 'Cleared on', type: 'date' },
        { apiName: 'expires', label: 'Expires', type: 'date' },
        { apiName: 'daysToExpiry', label: 'Days to expiry', type: 'formula', formula: 'DAYSBETWEEN(TODAY(), expires)' },
      ],
    },
    {
      apiName: 'match', label: 'Match', plural: 'Matches', sharing: 'private',
      name: { label: 'Match' },
      fields: [
        { apiName: 'youthProfile', label: 'Youth', type: 'reference', referenceTo: 'youthProfile', required: true },
        { apiName: 'application', label: 'Mentor application', type: 'reference', referenceTo: 'mentorApplication', required: true },
        { apiName: 'mentor', label: 'Mentor', type: 'reference', referenceTo: 'person', required: true },
        { apiName: 'startDate', label: 'Start date', type: 'date', required: true },
        { apiName: 'status', label: 'Status', type: 'picklist', options: ['Active', 'On hold', 'Closed'], required: true },
        { apiName: 'closeReason', label: 'Close reason', type: 'picklist', options: ['Moved away', 'Lost contact', 'Mentor withdrew', 'Youth withdrew', 'Completed'] },
        { apiName: 'lastCheckIn', label: 'Last check-in', type: 'date', helpText: 'Set by the specialist after each check-in.' },
        { apiName: 'lengthMonths', label: 'Length (months)', type: 'formula', formula: 'FLOOR(DAYSBETWEEN(startDate, TODAY()) / 30.4)' },
        { apiName: 'daysSinceCheckIn', label: 'Days since check-in', type: 'formula', formula: 'DAYSBETWEEN(BLANKVALUE(lastCheckIn, startDate), TODAY())' },
      ],
      rules: [
        {
          apiName: 'mentorCleared', label: 'Mentor is approved and cleared',
          condition: 'application.stage <> "approved" OR ISBLANK(application.clearedUntil) OR application.clearedUntil < TODAY()',
          message: 'Pick a mentor whose application is approved and whose background checks are current',
          field: 'Mentor application',
        },
        {
          apiName: 'closeReasonGiven', label: 'Closed matches have a reason',
          condition: 'status = "closed" AND ISBLANK(closeReason)', message: 'Give a reason for closing the match', field: 'Close reason',
        },
      ],
      // Matches are private, so a record shows to its owner and to the groups
      // these rules share it with. The specialists own them; this rule shares
      // every match with the readers group, and the recruitment checkers sit
      // inside that one, so they read - and, as the rule says, edit - a match
      // its specialist has not taken yet.
      accessRules: [
        { label: MATCH_RULE, groups: [READER_GROUP], access: 'Read and edit' },
      ],
    },
    {
      apiName: 'matchCheckIn', label: 'Match Check-in', plural: 'Match Check-ins', sharing: 'private',
      name: { label: 'Check-in' },
      fields: [
        { apiName: 'match', label: 'Match', type: 'reference', referenceTo: 'match', required: true },
        { apiName: 'checkInDate', label: 'Date', type: 'date', required: true },
        { apiName: 'contacted', label: 'Spoke with', type: 'picklist', options: ['Mentor', 'Youth', 'Guardian'], required: true },
        { apiName: 'meetings', label: 'Meetings this month', type: 'number' },
        { apiName: 'hours', label: 'Hours', type: 'number' },
        { apiName: 'safetyConcern', label: 'Safety concern', type: 'checkbox' },
        { apiName: 'notes', label: 'Notes', type: 'textarea' },
      ],
    },
    {
      apiName: 'outcomeSurvey', label: 'Outcome Survey', plural: 'Outcome Surveys',
      name: { label: 'Survey' },
      fields: [
        { apiName: 'match', label: 'Match', type: 'reference', referenceTo: 'match', required: true },
        { apiName: 'timepoint', label: 'Timepoint', type: 'picklist', options: ['Start', '6 months', '12 months'], required: true },
        { apiName: 'selfEsteem', label: 'Self-esteem', type: 'number', required: true },
        { apiName: 'schoolEngagement', label: 'School engagement', type: 'number', required: true },
        { apiName: 'trustedAdult', label: 'Trusted adult', type: 'number', required: true },
      ],
      rules: [{
        apiName: 'scoresOneToFive', label: 'Scores are 1 to 5',
        condition: 'selfEsteem < 1 OR selfEsteem > 5 OR schoolEngagement < 1 OR schoolEngagement > 5 OR trustedAdult < 1 OR trustedAdult > 5',
        message: 'Each score is from 1 to 5',
      }],
    },
  ],

  // A match counts its own check-ins and hours, and an application its
  // cleared checks and when the first of them runs out.
  rollups: [
    {
      object: 'mentorApplication',
      fields: [
        {
          apiName: 'checksCleared', label: 'Checks cleared', type: 'rollup',
          rollup: { of: 'Background Checks', fn: 'Count', filters: [{ field: 'Result', op: 'equals', value: 'clear' }] },
        },
        {
          apiName: 'clearanceEnds', label: 'Clearance ends', type: 'rollup',
          rollup: { of: 'Background Checks', fn: 'Smallest', field: 'Expires', filters: [{ field: 'Result', op: 'equals', value: 'clear' }] },
        },
      ],
    },
    {
      object: 'match',
      fields: [
        { apiName: 'checkIns', label: 'Check-ins', type: 'rollup', rollup: { of: 'Match Check-ins', fn: 'Count' } },
        { apiName: 'latestCheckIn', label: 'Latest check-in', type: 'rollup', rollup: { of: 'Match Check-ins', fn: 'Largest', field: 'Date' } },
        {
          apiName: 'hoursThisYear', label: 'Hours this year', type: 'rollup',
          rollup: { of: 'Match Check-ins', fn: 'Sum', field: 'Hours', filters: [{ field: 'Date', op: 'is this year' }] },
        },
      ],
    },
  ],

  layouts: [],

  relatedLists: {
    youthProfile: [{ child: 'Matches', columns: ['Mentor', 'Start date', 'Status'] }],
    mentorApplication: [{ child: 'Background Checks', columns: ['Check type', 'Result', 'Expires'] }, { child: 'Matches', columns: ['Youth', 'Status'] }],
    match: [{ child: 'Match Check-ins', columns: ['Date', 'Spoke with', 'Safety concern'] }, { child: 'Outcome Surveys', columns: ['Timepoint', 'Self-esteem', 'Trusted adult'] }],
  },

  profiles: [
    {
      name: 'Program Staff',
      objects: {
        People: 'creVM', Relationships: 'cred', Groups: 'rV', Tasks: 'cre', Interactions: 'cre', 'Youth Profiles': 'credVM', 'Mentor Applications': 'rV',
        'Background Checks': 'rV', Matches: 'credVM', 'Match Check-ins': 'reVM', 'Outcome Surveys': 'rV',
      },
    },
    {
      name: 'Match Support',
      objects: {
        People: 'rV', Relationships: 'r', Groups: 'r', Tasks: 'cre', Interactions: 'cre', 'Youth Profiles': 'rV', 'Mentor Applications': 'r',
        Matches: 're', 'Match Check-ins': 'cre', 'Outcome Surveys': 'cre',
      },
    },
    {
      name: 'Recruitment',
      // Matches: 're' lets the profile open and edit a match at all; the access
      // rule then decides which private ones its checkers may see.
      objects: { People: 'creV', Relationships: 'cre', Tasks: 'cre', Interactions: 'cre', 'Mentor Applications': 'creVM', 'Background Checks': 'creVM', Matches: 're' },
    },
  ],

  users: [
    { role: 'Program manager', name: 'Nadia Brooks', email: 'nadia@mentor.example.org', profile: 'Program Staff' },
    { role: 'Executive director', name: 'Owen Park', email: 'owen@mentor.example.org', profile: 'Program Staff' },
    { role: 'Match support specialist', name: 'Jamal Reed', email: 'jamal@mentor.example.org', profile: 'Match Support' },
    { role: 'Match support specialist', name: 'Ana Souza', email: 'ana@mentor.example.org', profile: 'Match Support' },
    { role: 'Recruitment coordinator', name: 'Tess Lindqvist', email: 'tess@mentor.example.org', profile: 'Recruitment' },
  ],

  // User groups, in Setup › User groups. The readers group holds the manager
  // who makes matches and, inside it, the recruitment checkers: Tess is in the
  // group inside, so the rule that shares with the outer group reaches her
  // through that nesting. The inner group comes first so the outer one's list
  // of groups to go inside it offers it.
  userGroups: [
    { name: RECRUITMENT_GROUP, description: 'Works through mentor applications', members: ['Tess Lindqvist'] },
    { name: PROGRAM_GROUP, description: 'Works through referrals', members: ['Nadia Brooks', 'Owen Park'] },
    { name: SUPPORT_GROUP, description: 'Works through check-in forms', members: ['Jamal Reed', 'Ana Souza'] },
    { name: CHECKER_GROUP, description: 'Checks a mentor file against a match', members: ['Tess Lindqvist'] },
    {
      name: READER_GROUP, description: 'Everyone who may read a match before its specialist takes it',
      members: ['Nadia Brooks'], groups: [CHECKER_GROUP],
    },
  ],

  views: [
    {
      name: 'Youth waiting to be matched', object: 'youthProfile',
      columns: ['Youth name', 'Grade', 'School', 'Interests', 'Enrolled'],
      filters: [{ field: 'Status', op: 'equals', value: 'waiting' }],
      sort: { field: 'Enrolled', direction: 'asc' },
      sharedWith: ['Program Staff'],
    },
    {
      name: 'Active matches', object: 'match',
      columns: ['Match', 'Mentor', 'Start date', 'Last check-in', 'Length (months)'],
      filters: [{ field: 'Status', op: 'equals', value: 'active' }],
      // No average length: views can't total a formula field (bug 2).
      sharedWith: ['Program Staff', 'Match Support'],
    },
    {
      name: 'Matches with no check-in this month', object: 'match',
      columns: ['Match', 'Mentor', 'Last check-in'],
      filters: [{ field: 'Status', op: 'equals', value: 'active' }, { field: 'Days since check-in', op: 'at least', value: '30' }],
      sort: { field: 'Last check-in', direction: 'asc' },
      sharedWith: ['Program Staff', 'Match Support'],
    },
    {
      name: 'Check-ins flagged with a safety concern', object: 'matchCheckIn',
      columns: ['Check-in', 'Match', 'Date', 'Notes'],
      filters: [{ field: 'Safety concern', op: 'equals', value: 'true' }],
      sort: { field: 'Date', direction: 'desc' },
      sharedWith: ['Program Staff'],
    },
    {
      name: 'Match closures by reason', object: 'match',
      columns: ['Match', 'Start date'],
      filters: [{ field: 'Status', op: 'equals', value: 'closed' }],
      groupBy: ['Close reason'],
      sharedWith: ['Program Staff'],
    },
    {
      name: 'Mentor pipeline by stage', object: 'mentorApplication',
      columns: ['Application', 'Mentor', 'Interests', 'Cleared until'],
      groupBy: ['Stage'],
      sharedWith: ['Recruitment', 'Program Staff'],
    },
    {
      name: 'Background checks expiring in 60 days', object: 'backgroundCheck',
      columns: ['Check', 'Application', 'Check type', 'Expires'],
      filters: [{ field: 'Days to expiry', op: 'at least', value: '0' }, { field: 'Days to expiry', op: 'at most', value: '60' }],
      sort: { field: 'Expires', direction: 'asc' },
      sharedWith: ['Recruitment'],
    },
    {
      name: 'Outcome scores by timepoint', object: 'outcomeSurvey',
      columns: ['Survey', 'Match', 'Self-esteem', 'School engagement', 'Trusted adult'],
      groupBy: ['Timepoint'],
      totals: [{ fn: 'avg', field: 'Self-esteem' }, { fn: 'avg', field: 'School engagement' }, { fn: 'avg', field: 'Trusted adult' }],
      sharedWith: ['Program Staff'],
    },
  ],

  dashboards: [
    {
      name: 'Program overview',
      tiles: [
        { view: 'Active matches', drawAs: 'Big number', title: 'Active matches' },
        { view: 'Youth waiting to be matched', drawAs: 'Big number', title: 'Youth waiting' },
        { view: 'Match closures by reason', drawAs: 'Bar chart', title: 'Closures by reason' },
        { view: 'Outcome scores by timepoint', drawAs: 'Column chart', figure: 'avg:trustedAdult', title: 'Trusted adult score' },
      ],
      sharedWith: ['Program Staff'],
    },
    {
      name: 'Recruitment',
      tiles: [
        { view: 'Mentor pipeline by stage', drawAs: 'Bar chart', title: 'Mentor pipeline' },
        { view: 'Background checks expiring in 60 days', drawAs: 'The view’s own table', title: 'Checks expiring' },
      ],
      sharedWith: ['Recruitment', 'Program Staff'],
    },
  ],

  forms: [
    {
      name: 'Mentor application', slug: 'mentor', title: 'Become a mentor',
      questions: [
        { label: 'First name', type: 'text', required: true },
        { label: 'Last name', type: 'text', required: true },
        { label: 'Email', type: 'email', required: true },
        { label: 'Phone', type: 'phone', required: true },
        { label: 'When are you free?', name: 'availability', type: 'textarea', required: true },
        { label: 'Your interests', name: 'interests', type: 'multipicklist', options: INTERESTS },
        {
          label: 'References', name: 'references', type: 'repeat', required: true,
          rows: [{ label: 'Name', type: 'text', required: true }, { label: 'Phone', type: 'phone', required: true }],
        },
        { label: 'I agree to background checks', name: 'consent', type: 'checkbox', required: true },
      ],
      statuses: ['New', 'Applied', 'Done'],
      entryAccess: [worksEntries(RECRUITMENT_GROUP)],
      confirmation: {
        account: 'Mentoring program', to: 'Email', subject: 'Thank you for applying to mentor',
        message: 'We have your application; a copy is attached. We will call you to set up an interview.',
        attachPdf: true,
      },
    },
    {
      name: 'Youth referral', slug: 'refer', title: 'Refer a young person',
      questions: [
        { label: "Young person's first name", name: 'youthFirst', type: 'text', required: true },
        { label: "Young person's last name", name: 'youthLast', type: 'text', required: true },
        { label: 'Grade', type: 'number', required: true },
        { label: 'School', type: 'reference', lookupOf: 'group', lookupShows: ['Name'] },
        { label: "Guardian's first name", name: 'guardianFirst', type: 'text', required: true },
        { label: "Guardian's last name", name: 'guardianLast', type: 'text', required: true },
        { label: "Guardian's email", name: 'guardianEmail', type: 'email' },
        { label: "Guardian's phone", name: 'guardianPhone', type: 'phone', required: true },
        { label: 'Why are you referring them?', name: 'reason', type: 'textarea', required: true },
      ],
      statuses: ['New', 'Enrolled', 'Done'],
      entryAccess: [worksEntries(PROGRAM_GROUP)],
    },
    {
      name: 'Monthly mentor report', slug: 'mentor-report', title: 'Monthly mentor report',
      questions: [
        // Matches are private, so a public form cannot offer them as a lookup;
        // the mentor types the match's name instead.
        { label: 'Your match', name: 'match', type: 'text', required: true },
        { label: 'Meetings this month', name: 'meetings', type: 'number', required: true },
        { label: 'Hours together', name: 'hours', type: 'number', required: true },
        { label: 'Any concerns?', name: 'concerns', type: 'picklist', options: ['No', 'Yes'], required: true },
        { label: 'Tell us about it', name: 'details', type: 'textarea', required: true, shownWhen: 'concerns = "Yes"' },
      ],
      statuses: ['New', 'Logged', 'Done'],
      entryAccess: [worksEntries(SUPPORT_GROUP)],
    },
  ],

  homePages: [
    {
      name: 'Program', layout: 'Two columns', profiles: ['Program Staff'],
      columns: [[{ view: 'Youth waiting to be matched' }, { view: 'Check-ins flagged with a safety concern' }], [{ dashboard: 'Program overview' }]],
    },
    {
      name: 'My matches', layout: 'Two columns', profiles: ['Match Support'],
      columns: [[{ view: 'Active matches' }, { view: 'Matches with no check-in this month' }], [{ newRecord: 'Match Check-in' }]],
    },
    {
      name: 'Recruitment', layout: 'Left third', profiles: ['Recruitment'],
      columns: [[{ view: 'Background checks expiring in 60 days' }], [{ dashboard: 'Recruitment' }]],
    },
  ],

  // No Form entries link: the sidebar builder offers only what a profile
  // can open, and form entries are shared with groups, not profiles. Staff
  // reach their entries at /entries.
  sidebars: [
    {
      name: 'Program', profiles: ['Program Staff'],
      groups: [
        {
          title: 'Program',
          items: [
            { type: 'App page', title: 'Home' }, { type: 'Object', title: 'Youth Profiles' },
            { type: 'Object', title: 'Matches' }, { type: 'Object', title: 'People' },
          ],
        },
        { title: 'Reports', items: [{ type: 'App page', title: 'Views' }, { type: 'App page', title: 'Dashboards' }] },
      ],
    },
    {
      name: 'Match support', profiles: ['Match Support'],
      groups: [{
        title: 'My matches',
        items: [
          { type: 'App page', title: 'Home' }, { type: 'Object', title: 'Matches' },
          { type: 'Object', title: 'Match Check-ins' }, { type: 'Object', title: 'Outcome Surveys' }, { type: 'Object', title: 'Tasks' },
        ],
      }],
    },
    {
      name: 'Recruitment', profiles: ['Recruitment'],
      groups: [{
        title: 'Recruitment',
        items: [
          { type: 'App page', title: 'Home' }, { type: 'Object', title: 'Mentor Applications' },
          { type: 'Object', title: 'Background Checks' }, { type: 'View', title: 'Mentor pipeline by stage' },
        ],
      }],
    },
  ],

  emailAccounts: [
    {
      name: 'Mentoring program', fromAddress: 'hello@mentor.example.org', fromName: 'Bright Futures Mentoring',
      server: 'mail.mentor.example.org', profiles: ['Program Staff', 'Match Support', 'Recruitment'],
    },
  ],
}
