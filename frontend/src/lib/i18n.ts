// Every UI string lives here. To add Spanish later, add an `es` block with the same keys.

const en = {
  'nav.instances': 'Instances',
  'nav.browse': 'Browse',
  'nav.settings': 'Settings',

  'common.save': 'Save',
  'common.saved': 'Saved',
  'common.cancel': 'Cancel',
  'common.close': 'Close',
  'common.loading': 'Loading…',
  'common.error': 'Something went wrong',
  'common.by': 'by',

  'instances.title': 'Instances',
  'instances.empty': 'No instances yet.',
  'instances.emptyHint': 'Create one to pick a Minecraft version and a mod loader.',

  'browse.title': 'Browse',
  'browse.placeholder': 'Search mods, modpacks, resource packs, shaders…',
  'browse.type.mod': 'Mods',
  'browse.type.modpack': 'Modpacks',
  'browse.type.resourcepack': 'Resource packs',
  'browse.type.shader': 'Shaders',
  'browse.anyVersion': 'Any version',
  'browse.anyLoader': 'Any loader',
  'browse.snapshots': 'Show snapshots',
  'browse.cfOff': 'CurseForge is off. Add your own API key in Settings to search it too.',
  'browse.mrError': 'Modrinth did not answer: {msg}',
  'browse.cfError': 'CurseForge did not answer: {msg}',
  'browse.noResults': 'Nothing found. Try other words or remove a filter.',
  'browse.loadMore': 'Load more',
  'browse.downloads': '{n} downloads',
  'browse.tag.modrinth': 'Modrinth',
  'browse.tag.curseforge': 'CurseForge',
  'browse.tag.both': 'Both',
  'browse.noDistribution': 'Author disabled third-party downloads on CurseForge',

  'settings.title': 'Settings',
  'settings.curseforge': 'CurseForge API key',
  'settings.curseforgeHint':
    'Paste your personal key from console.curseforge.com. Without a key Nexo works with Modrinth only. It is stored only on this PC.',
  'settings.curseforgeGet': 'Get a key',
  'settings.show': 'Show',
  'settings.hide': 'Hide',
  'settings.memory': 'Game memory (MB)',
  'settings.memoryHint': 'RAM given to Minecraft. 4096 MB is a good start for modded play.',
  'settings.launchMode': 'Launch mode',
  'settings.launchBridge': 'Bridge (official launcher)',
  'settings.launchDirect': 'Direct (Microsoft login, pending approval)',
  'settings.launchHint':
    'Bridge mode prepares the instance and opens the official Minecraft Launcher with it selected. You press Play there.',
  'settings.launcherDir': 'Official launcher folder',
  'settings.launcherDirHint': 'Leave empty to use %APPDATA%\\.minecraft.',
  'settings.azure': 'Azure client ID',
  'settings.azureHint': 'Used for Microsoft login once Mojang approves the app.',
  'settings.data': 'Data folder',
  'settings.openFolder': 'Open folder',
  'settings.version': 'Version',
  'settings.about':
    'Nexo is a personal, non-commercial project. Not affiliated with Mojang, Microsoft, Modrinth or CurseForge/Overwolf.',
}

export type StringKey = keyof typeof en

const languages: Record<string, Partial<Record<StringKey, string>>> = { en }

let current = 'en'

export function setLanguage(lang: string) {
  current = languages[lang] ? lang : 'en'
}

/** Translate a key, replacing {name} placeholders with values. */
export function t(key: StringKey, vars?: Record<string, string | number>): string {
  let s = languages[current]?.[key] ?? en[key] ?? key
  if (vars) for (const [k, v] of Object.entries(vars)) s = s.replaceAll(`{${k}}`, String(v))
  return s
}
