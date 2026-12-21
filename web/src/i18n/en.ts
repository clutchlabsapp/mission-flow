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
    account: 'My account',
    role: { admin: 'Administrator', user: 'User' },
    menu: { label: 'Menu', show: 'Show the menu', hide: 'Hide the menu' },
    pin: { pin: 'Pin this page to the menu', unpin: 'Unpin this page' },
    signOut: 'Sign out',
    theme: { light: 'Switch to the light theme', dark: 'Switch to the dark theme' },
  },
}
