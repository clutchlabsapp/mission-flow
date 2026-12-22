import type { Catalog } from '../types.ts'

/**
 * The words the app itself speaks, by screen, in the language everything else
 * is translated from. A screen asks for its own keys as it is converted, so
 * this file grows one screen at a time; names people give their own objects,
 * views, forms and sidebars are never in here.
 */
export const catalog: Catalog = {
  nav: {
    pinned: 'Épinglés',
    unpin: 'Désépingler {title}',
    dragHint: 'Faites glisser, ou appuyez sur Alt et une touche de flèche, pour réorganiser',
    section: { setup: 'Configuration' },
    // The server names these keys for its own sidebar chrome (nav_routes.go);
    // the title it also sends is the English a sidebar editor edits.
    group: {
      objects: 'Objets',
      plugins: 'Extensions',
      analyze: 'Analyser',
    },
    page: {
      home: 'Accueil',
      entries: 'Entrées de formulaire',
      views: 'Vues',
      dashboards: 'Tableaux de bord',
      help: 'Aide',
    },
    admin: {
      overview: 'Vue d’ensemble',
      objects: 'Gestionnaire d’objets',
      users: 'Utilisateurs',
      profiles: 'Profils',
      groups: 'Groupes d’utilisateurs',
      homePages: 'Pages d’accueil',
      sidebars: 'Barres latérales',
      branding: 'Image de marque',
      languages: 'Langues',
      email: 'E-mail',
      tokens: 'Jetons d’API',
      forms: 'Formulaires',
      import: 'Importer',
      plugins: 'Extensions',
      jobs: 'Tâches planifiées',
      recycleBin: 'Corbeille',
      audit: 'Journal d’audit',
      computer: 'Cet ordinateur',
      update: 'Mettre à jour',
    },
  },
  shell: {
    version: 'Version',
    save: 'Enregistrer',
    helpFor: 'Aide pour {label}',
    account: 'Mon compte',
    languages: 'Langues',
    role: { admin: 'Administrateur', user: 'Utilisateur' },
    menu: { label: 'Menu', show: 'Afficher le menu', hide: 'Masquer le menu' },
    pin: { pin: 'Épingler cette page au menu', unpin: 'Désépingler cette page' },
    signOut: 'Se déconnecter',
    theme: { light: 'Passer au thème clair', dark: 'Passer au thème sombre' },
  },
  account: {
    details: 'Vos informations',
    name: 'Nom',
    pronouns: 'Pronoms',
    notSaying: 'Préfère ne pas le dire',
    pronunciation: 'Prononciation du nom',
    pronunciationHint: 'Par exemple, AY-duh LUV-lis',
    pronunciationWhy: 'Comment dire votre nom, pour que les autres le prononcent correctement.',
    language: 'Langue',
    // The list is the administrator's, so a person can only choose from it.
    followBrowser: 'Suivre mon navigateur',
    languageHint: 'Les mots utilisés par l’application. Vide signifie que votre navigateur décide.',
    email: 'E-mail',
    emailHint: 'C’est ainsi que vous vous connectez. Demandez à un administrateur de le modifier.',
    saving: 'Enregistrement…',
    save: 'Enregistrer les informations',
    saved: 'Enregistré.',
    tooShort: 'Un nom doit comporter au moins deux lettres.',
    mfa: 'Connexion en deux étapes',
    // One sentence the person reads before they touch two-step sign-in, and
    // the reason it may be missing on a server that was never configured.
    mfaIntro:
      'Après votre mot de passe, vous saisissez aussi un code depuis une application sur votre téléphone, afin qu’un mot de passe volé ne suffise pas pour vous connecter en votre nom.',
    mfaUnavailable:
      'La connexion en deux étapes n’est pas encore disponible sur ce serveur : un administrateur doit configurer sa clé de chiffrement.',
    on: 'Activée',
    off: 'Désactivée',
    required: 'Votre profil l’exige.',
    // The count is the person's, so the word has to agree with it.
    codeLeft: 'code de secours restant',
    codesLeft: 'codes de secours restants',
    runningOut: 'Il vous reste peu de codes de secours. Créez-en de nouveaux.',
    // What each of the three things they can do to two-step sign-in is called
    // while they are doing it.
    setupTitle: 'Configurer la connexion en deux étapes',
    codesTitle: 'Nouveaux codes de secours',
    disableTitle: 'Désactiver la connexion en deux étapes',
    password: 'Votre mot de passe',
    continue: 'Continuer',
    cancel: 'Annuler',
    turnOff: 'Désactiver',
    setUp: 'Configurer',
    moveToNewPhone: 'Passer à un nouveau téléphone',
    newCodes: 'Nouveaux codes de secours',
    // Each change asks for the password first, so a computer left signed in
    // cannot make one on its own.
    codesWarn: 'Vos anciens codes de secours cesseront de fonctionner.',
    setupKeeps: 'Votre application actuelle continue de fonctionner jusqu’à ce que la nouvelle soit confirmée.',
    offNotice: 'La connexion en deux étapes est désactivée.',
    onNotice: 'La connexion en deux étapes est activée. Vous avez été déconnecté partout ailleurs.',
  },
  languages: {
    sub: 'Les langues dans lesquelles les gens peuvent lire l’application, et celle dans laquelle ils commencent.',
    startIn: 'Langue de départ pour les gens',
    startInWhy: 'Ce que quelqu’un voit avant de choisir lui-même. Vide signifie que chaque navigateur décide.',
    browser: 'Son navigateur décide',
    rows: 'Langues proposées',
    name: 'Nom',
    nameWhy: 'Le nom que lui donne le sélecteur de langue. Renommez-la comme vos équipes le souhaitent ; le nom voyage avec la langue.',
    onOffer: 'Les gens peuvent la choisir',
    onOfferWhy: 'Activez-la lorsque les mots sont assez bons pour vos équipes. Une langue non proposée affiche quand même sa progression ici, afin que le travail restant soit visible.',
    ready: 'Mots en place',
    readyWhy: 'La part de l’application pour laquelle cette langue a des mots. Ce qui manque s’affiche en anglais, afin qu’un écran partiellement traduit reste lisible.',
    wordsOf: '{done} sur {total}',
    englishLocked: 'L’anglais est la langue dans laquelle l’application est écrite ; il reste donc proposé et ne peut pas être désactivé.',
    saved: 'Enregistré. Les gens verront les nouveaux mots la prochaine fois qu’ils chargeront l’application.',
    revert: 'Rétablir',
    footer: 'Une langue conserve en anglais les mots qui lui manquent, afin qu’un écran partiellement traduit reste lisible. La page n’indique le nouveau langage au lecteur d’écran que lorsque tous les mots sont présents.',
  },
}