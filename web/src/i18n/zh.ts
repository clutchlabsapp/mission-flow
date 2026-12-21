import type { Catalog } from '../types.ts'

/**
 * The words the app itself speaks, by screen, in the language everything else
 * is translated from. A screen asks for its own keys as it is converted, so
 * this file grows one screen at a time; names people give their own objects,
 * views, forms and sidebars are never in here.
 */
export const catalog: Catalog = {
  nav: {
    pinned: '已固定',
    unpin: '取消固定 {title}',
    dragHint: '拖动，或按 Alt 加方向键，以重新排序',
    section: { setup: '设置' },
    // The server names these keys for its own sidebar chrome (nav_routes.go);
    // the title it also sends is the English a sidebar editor edits.
    group: {
      objects: '对象',
      plugins: '插件',
      analyze: '分析',
    },
    page: {
      home: '首页',
      entries: '表单条目',
      views: '视图',
      dashboards: '仪表板',
      help: '帮助',
    },
    admin: {
      overview: '概览',
      objects: '对象管理器',
      users: '用户',
      profiles: '配置文件',
      groups: '用户组',
      homePages: '主页',
      sidebars: '侧边栏',
      branding: '品牌标识',
      languages: '语言',
      email: '电子邮件',
      tokens: 'API 令牌',
      forms: '表单',
      import: '导入',
      plugins: '插件',
      jobs: '计划任务',
      recycleBin: '回收站',
      audit: '审计日志',
      computer: '此电脑',
      update: '更新',
    },
  },
  shell: {
    version: '版本',
    save: '保存',
    helpFor: '{label} 的帮助',
    account: '我的账户',
    languages: '语言',
    role: { admin: '管理员', user: '用户' },
    menu: { label: '菜单', show: '显示菜单', hide: '隐藏菜单' },
    pin: { pin: '将此页面固定到菜单', unpin: '取消固定此页面' },
    signOut: '退出登录',
    theme: { light: '切换到浅色主题', dark: '切换到深色主题' },
  },
  account: {
    details: '您的详细信息',
    name: '姓名',
    pronouns: '代词',
    notSaying: '不愿透露',
    pronunciation: '姓名发音',
    pronunciationHint: '例如 AY-duh LUV-lis',
    pronunciationWhy: '您的名字怎么读，以便他人读对。',
    language: '语言',
    // The list is the administrator's, so a person can only choose from it.
    followBrowser: '跟随我的浏览器',
    languageHint: '应用使用的文字。留空表示由您的浏览器决定。',
    email: '电子邮件',
    emailHint: '这是您登录的方式。请让管理员更改它。',
    saving: '正在保存…',
    save: '保存详细信息',
    saved: '已保存。',
    tooShort: '姓名至少需要两个字母。',
    mfa: '两步登录',
    // One sentence the person reads before they touch two-step sign-in, and
    // the reason it may be missing on a server that was never configured.
    mfaIntro:
      '输入密码后，您还需输入手机上某个应用生成的一次性代码，这样即使密码被盗，他人也无法冒充您登录。',
    mfaUnavailable:
      '此服务器尚未提供两步登录：管理员需要设置其加密密钥。',
    on: '已开启',
    off: '已关闭',
    required: '您的配置文件要求启用。',
    // The count is the person's, so the word has to agree with it.
    codeLeft: '个恢复代码剩余',
    codesLeft: '个恢复代码剩余',
    runningOut: '您的恢复代码快用完了。请生成新的。',
    // What each of the three things they can do to two-step sign-in is called
    // while they are doing it.
    setupTitle: '设置两步登录',
    codesTitle: '新的恢复代码',
    disableTitle: '关闭两步登录',
    password: '您的密码',
    continue: '继续',
    cancel: '取消',
    turnOff: '关闭',
    setUp: '设置',
    moveToNewPhone: '换到新手机',
    newCodes: '新的恢复代码',
    // Each change asks for the password first, so a computer left signed in
    // cannot make one on its own.
    codesWarn: '您的旧恢复代码将停止使用。',
    setupKeeps: '在确认新应用之前，您当前的应用仍可继续使用。',
    offNotice: '两步登录已关闭。',
    onNotice: '两步登录已开启。您已在其他所有设备上退出登录。',
  },
  languages: {
    sub: '人们可以用哪些语言阅读应用，以及他们从哪种语言开始。',
    startIn: '人们的起始语言',
    startInWhy: '人们在自行选择之前看到的内容。留空表示由各浏览器决定。',
    browser: '由其浏览器决定',
    rows: '提供的语言',
    name: '名称',
    nameWhy: '语言选择器对它的称呼。可按您员工的习惯重命名；名称随语言一起保留。',
    onOffer: '人们可以选择它',
    onOfferWhy: '当文字对您的员工来说足够好时再开启。未提供的语言仍会在此显示其进度，以便看到剩余的工作。',
    ready: '文字已就位',
    readyWhy: '该语言已覆盖应用的比例。缺少的内容会以英文显示，因此部分翻译的屏幕仍可阅读。',
    wordsOf: '{done} / {total}',
    englishLocked: '英语是应用的编写语言，因此它始终保持提供且无法关闭。',
    saved: '已保存。人们下次加载应用时将看到新文字。',
    revert: '恢复',
    footer: '语言缺少的文字会保留英文，因此部分翻译的屏幕仍可阅读。只有当所有文字都已就位时，页面才会向屏幕阅读器告知新语言。',
  },
}