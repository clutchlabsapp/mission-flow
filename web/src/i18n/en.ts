import type { Catalog } from '../types.ts'

/**
 * The words the app itself speaks, by screen, in the language everything else
 * is translated from. A screen asks for its own keys as it is converted, so
 * this file grows one screen at a time; names people give their own objects,
 * views, forms and sidebars are never in here.
 */
export const catalog: Catalog = {
  nav: {
    pinned: 'Pinned',
    unpin: 'Unpin {title}',
    dragHint: 'Drag, or press Alt and an arrow key, to reorder',
    section: { setup: 'Setup' },
    // The server names these keys for its own sidebar chrome (nav_routes.go);
    // the title it also sends is the English a sidebar editor edits.
    group: {
      objects: 'Objects',
      plugins: 'Plugins',
      analyze: 'Analyze',
    },
    page: {
      home: 'Home',
      entries: 'Form entries',
      views: 'Views',
      dashboards: 'Dashboards',
      help: 'Help',
    },
    admin: {
      overview: 'Overview',
      objects: 'Object Manager',
      users: 'Users',
      profiles: 'Profiles',
      groups: 'User groups',
      homePages: 'Home pages',
      sidebars: 'Sidebars',
      branding: 'Branding',
      languages: 'Languages',
      email: 'Email',
      tokens: 'API Tokens',
      forms: 'Forms',
      import: 'Import',
      plugins: 'Plugins',
      jobs: 'Scheduled jobs',
      recycleBin: 'Recycle Bin',
      audit: 'Audit Log',
      computer: 'This computer',
      update: 'Update',
    },
  },
  shell: {
    version: 'Version',
    save: 'Save',
    helpFor: 'Help for {label}',
    account: 'My account',
    languages: 'Languages',
    role: { admin: 'Administrator', user: 'User' },
    menu: { label: 'Menu', show: 'Show the menu', hide: 'Hide the menu' },
    pin: { pin: 'Pin this page to the menu', unpin: 'Unpin this page' },
    signOut: 'Sign out',
    theme: { light: 'Switch to the light theme', dark: 'Switch to the dark theme' },
  },
  account: {
    details: 'Your details',
    name: 'Name',
    pronouns: 'Pronouns',
    notSaying: 'Prefer not to say',
    pronunciation: 'Name pronunciation',
    pronunciationHint: 'Such as AY-duh LUV-lis',
    pronunciationWhy: 'How to say your name, so others get it right.',
    language: 'Language',
    // The list is the administrator's, so a person can only choose from it.
    followBrowser: 'Follow my browser',
    languageHint: 'The words the app uses. Blank means your browser decides.',
    email: 'Email',
    emailHint: 'This is how you sign in. Ask an administrator to change it.',
    saving: 'Saving…',
    save: 'Save details',
    saved: 'Saved.',
    tooShort: 'A name needs at least two letters.',
    mfa: 'Two-step sign-in',
    // One sentence the person reads before they touch two-step sign-in, and
    // the reason it may be missing on a server that was never configured.
    mfaIntro:
      'After your password, you also type a code from an app on your phone, so a stolen password is not enough to sign in as you.',
    mfaUnavailable:
      'Two-step sign-in is not available on this server yet: an administrator needs to set its encryption key.',
    on: 'On',
    off: 'Off',
    required: 'Your profile requires it.',
    // The count is the person's, so the word has to agree with it.
    codeLeft: 'recovery code left',
    codesLeft: 'recovery codes left',
    runningOut: 'You are running out of recovery codes. Make new ones.',
    // What each of the three things they can do to two-step sign-in is called
    // while they are doing it.
    setupTitle: 'Set up two-step sign-in',
    codesTitle: 'New recovery codes',
    disableTitle: 'Turn off two-step sign-in',
    password: 'Your password',
    continue: 'Continue',
    cancel: 'Cancel',
    turnOff: 'Turn off',
    setUp: 'Set up',
    moveToNewPhone: 'Move to a new phone',
    newCodes: 'New recovery codes',
    // Each change asks for the password first, so a computer left signed in
    // cannot make one on its own.
    codesWarn: 'Your old recovery codes stop working.',
    setupKeeps: 'Your current app keeps working until the new one is confirmed.',
    offNotice: 'Two-step sign-in is off.',
    onNotice: 'Two-step sign-in is on. You were signed out everywhere else.',
  },
  languages: {
    sub: 'Which languages people can read the app in, and which one they start in.',
    startIn: 'Start people in',
    startInWhy: 'What someone sees before they choose for themselves. Blank means each browser decides.',
    browser: 'Their browser decides',
    rows: 'Languages on offer',
    name: 'Name',
    nameWhy: 'What the language picker calls it. Rename it however your staff would; the name travels with the language.',
    onOffer: 'People may choose it',
    onOfferWhy: 'Turn it on when the words are good enough for your people. A language not on offer still shows its progress here, so the work left is visible.',
    ready: 'Words in place',
    readyWhy: 'How much of the app this language has words for. Anything it is missing shows in English, so a partly translated screen stays readable.',
    wordsOf: '{done} of {total}',
    englishLocked: 'English is the language the app is written in, so it stays on offer and cannot be switched off.',
    saved: 'Saved. People see the new words the next time they load the app.',
    revert: 'Revert',
    footer: 'A language keeps the words it is missing in English, so a partly translated screen stays readable. The page only tells a screen reader the new language once the words are all there.',
  },
}
