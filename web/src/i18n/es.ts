import type { Catalog } from '../types.ts'

/**
 * The words the app itself speaks, by screen, in the language everything else
 * is translated from. A screen asks for its own keys as it is converted, so
 * this file grows one screen at a time; names people give their own objects,
 * views, forms and sidebars are never in here.
 */
export const catalog: Catalog = {
  nav: {
    pinned: 'Fijados',
    unpin: 'Desfijar {title}',
    dragHint: 'Arrastra, o pulsa Alt y una tecla de flecha, para reordenar',
    section: { setup: 'Configuración' },
    // The server names these keys for its own sidebar chrome (nav_routes.go);
    // the title it also sends is the English a sidebar editor edits.
    group: {
      objects: 'Objetos',
      plugins: 'Complementos',
      analyze: 'Analizar',
    },
    page: {
      home: 'Inicio',
      entries: 'Entradas de formulario',
      views: 'Vistas',
      dashboards: 'Paneles',
      help: 'Ayuda',
    },
    admin: {
      overview: 'Resumen',
      objects: 'Gestor de objetos',
      users: 'Usuarios',
      profiles: 'Perfiles',
      groups: 'Grupos de usuarios',
      homePages: 'Páginas de inicio',
      sidebars: 'Barras laterales',
      branding: 'Identidad de marca',
      languages: 'Idiomas',
      email: 'Correo electrónico',
      tokens: 'Tokens de API',
      forms: 'Formularios',
      import: 'Importar',
      plugins: 'Complementos',
      jobs: 'Tareas programadas',
      recycleBin: 'Papelera de reciclaje',
      audit: 'Registro de auditoría',
      computer: 'Este equipo',
      update: 'Actualizar',
    },
  },
  shell: {
    version: 'Versión',
    save: 'Guardar',
    helpFor: 'Ayuda para {label}',
    account: 'Mi cuenta',
    languages: 'Idiomas',
    role: { admin: 'Administrador', user: 'Usuario' },
    menu: { label: 'Menú', show: 'Mostrar el menú', hide: 'Ocultar el menú' },
    pin: { pin: 'Fijar esta página al menú', unpin: 'Desfijar esta página' },
    signOut: 'Cerrar sesión',
    theme: { light: 'Cambiar al tema claro', dark: 'Cambiar al tema oscuro' },
  },
  account: {
    details: 'Tus datos',
    name: 'Nombre',
    pronouns: 'Pronombres',
    notSaying: 'Prefiero no decirlo',
    pronunciation: 'Pronunciación del nombre',
    pronunciationHint: 'Por ejemplo, AY-duh LUV-lis',
    pronunciationWhy: 'Cómo se dice tu nombre, para que los demás lo pronuncien bien.',
    language: 'Idioma',
    // The list is the administrator's, so a person can only choose from it.
    followBrowser: 'Seguir mi navegador',
    languageHint: 'Las palabras que usa la aplicación. En blanco significa que decide tu navegador.',
    email: 'Correo electrónico',
    emailHint: 'Así es como inicias sesión. Pide a un administrador que lo cambie.',
    saving: 'Guardando…',
    save: 'Guardar datos',
    saved: 'Guardado.',
    tooShort: 'Un nombre necesita al menos dos letras.',
    mfa: 'Inicio de sesión en dos pasos',
    // One sentence the person reads before they touch two-step sign-in, and
    // the reason it may be missing on a server that was never configured.
    mfaIntro:
      'Después de tu contraseña, también escribes un código de una aplicación en tu teléfono, para que una contraseña robada no baste para iniciar sesión como tú.',
    mfaUnavailable:
      'El inicio de sesión en dos pasos aún no está disponible en este servidor: un administrador necesita configurar su clave de cifrado.',
    on: 'Activado',
    off: 'Desactivado',
    required: 'Tu perfil lo exige.',
    // The count is the person's, so the word has to agree with it.
    codeLeft: 'código de recuperación restante',
    codesLeft: 'códigos de recuperación restantes',
    runningOut: 'Te quedan pocos códigos de recuperación. Crea nuevos.',
    // What each of the three things they can do to two-step sign-in is called
    // while they are doing it.
    setupTitle: 'Configurar el inicio de sesión en dos pasos',
    codesTitle: 'Nuevos códigos de recuperación',
    disableTitle: 'Desactivar el inicio de sesión en dos pasos',
    password: 'Tu contraseña',
    continue: 'Continuar',
    cancel: 'Cancelar',
    turnOff: 'Desactivar',
    setUp: 'Configurar',
    moveToNewPhone: 'Cambiar a un teléfono nuevo',
    newCodes: 'Nuevos códigos de recuperación',
    // Each change asks for the password first, so a computer left signed in
    // cannot make one on its own.
    codesWarn: 'Tus códigos de recuperación anteriores dejarán de funcionar.',
    setupKeeps: 'Tu aplicación actual sigue funcionando hasta que se confirme la nueva.',
    offNotice: 'El inicio de sesión en dos pasos está desactivado.',
    onNotice: 'El inicio de sesión en dos pasos está activado. Se cerró tu sesión en todos los demás dispositivos.',
  },
  languages: {
    sub: 'En qué idiomas puede la gente leer la aplicación y en cuál empieza.',
    startIn: 'Idioma inicial para la gente',
    startInWhy: 'Lo que alguien ve antes de elegir por sí mismo. En blanco significa que decide cada navegador.',
    browser: 'Lo decide su navegador',
    rows: 'Idiomas disponibles',
    name: 'Nombre',
    nameWhy: 'Cómo lo llama el selector de idiomas. Renómbralo como prefiera tu personal; el nombre viaja con el idioma.',
    onOffer: 'La gente puede elegirlo',
    onOfferWhy: 'Actívalo cuando las palabras sean lo bastante buenas para tu gente. Un idioma no disponible sigue mostrando su progreso aquí, para que el trabajo pendiente sea visible.',
    ready: 'Palabras en su sitio',
    readyWhy: 'Cuánto de la aplicación tiene palabras este idioma. Lo que le falte se muestra en inglés, para que una pantalla parcialmente traducida siga siendo legible.',
    wordsOf: '{done} de {total}',
    englishLocked: 'El inglés es el idioma en que está escrita la aplicación, así que sigue disponible y no se puede desactivar.',
    saved: 'Guardado. La gente verá las nuevas palabras la próxima vez que cargue la aplicación.',
    revert: 'Revertir',
    footer: 'Un idioma conserva en inglés las palabras que le faltan, para que una pantalla parcialmente traducida siga siendo legible. La página solo indica al lector de pantalla el nuevo idioma cuando todas las palabras están presentes.',
  },
}