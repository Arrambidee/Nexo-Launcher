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
  'common.done': 'done',
  'common.confirm': 'Are you sure?',
  'common.ok': 'Yes, do it',

  'instances.title': 'Instances',
  'instances.empty': 'No instances yet.',
  'instances.emptyHint': 'Create one to pick a Minecraft version and a mod loader.',
  'instances.new': 'New instance',
  'instances.create': 'Create',
  'instances.created': '{name} created',
  'instances.name': 'Name',
  'instances.namePlaceholder': 'My modded world',
  'instances.version': 'Minecraft version',
  'instances.loader': 'Loader',
  'instances.loaderVersion': 'Loader version',
  'instances.loaderLatest': 'Recommended',
  'instances.allVersions': 'Show snapshots and old versions',
  'instances.noLoaderVersions': 'This loader has no build for that Minecraft version.',
  'instances.ready': 'Ready',
  'instances.notReady': 'Not prepared',
  'instances.prepare': 'Prepare',
  'instances.retry': 'Retry',
  'instances.openFolder': 'Open folder',
  'instances.delete': 'Delete',
  'instances.deleteConfirm': 'Delete "{name}" and all its files (worlds included)? This cannot be undone.',
  'instances.back': 'All instances',
  'instances.content': 'Content',
  'instances.noContent': 'Nothing installed yet. Use Browse to add mods.',
  'instances.browseFor': 'Add content',
  'instances.items': '{n} items',
  'instances.dependency': 'dependency',
  'instances.memory': 'Memory override (MB, 0 = global)',

  'play.button': 'Play',
  'play.hint': 'Nexo is opening the official launcher with this instance selected. Press Play there.',
  'play.noLauncherTitle': 'Official launcher not found',
  'play.noLauncher':
    'Bridge mode needs the official Minecraft Launcher. Install it from minecraft.net, sign in once with your Microsoft account, then come back. If it is installed somewhere unusual, set its path in Settings.',
  'play.getLauncher': 'Get the official launcher',
  'settings.launcherExe': 'Official launcher program',
  'settings.launcherExeHint': 'Only if Nexo cannot find it: full path to MinecraftLauncher.exe.',
  'settings.launcherFound': 'Found: {path}',
  'settings.launcherNotFound': 'Not found on this PC.',

  'content.filter': 'Filter…',
  'content.enable': 'Enable',
  'content.disable': 'Disable',
  'content.remove': 'Delete',
  'content.removeConfirm': 'Delete "{name}" from this instance? The file is removed from disk.',
  'content.identify': 'Identify {n} manual',
  'content.identifyHint': 'Look up manual files on Modrinth and CurseForge by fingerprint so they can be updated.',
  'content.identified': 'Identified {n} file(s)',
  'content.added': 'Added {n} file(s), identified {id}',
  'content.dropHint': 'Drop .jar mods or .zip resource/shader packs here to add them manually',

  'stage.metadata': 'Reading version info',
  'stage.java': 'Downloading Java',
  'stage.loader': 'Installing loader',
  'stage.libraries': 'Downloading libraries',
  'stage.assets': 'Downloading assets',
  'stage.mods': 'Downloading mods',
  'stage.bridge': 'Setting up the official launcher',
  'stage.backup': 'Backing up mods',
  'stage.launch': 'Starting the game',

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
  'browse.tag.manual': 'Manual',
  'browse.noDistribution': 'Author disabled third-party downloads on CurseForge',
  'browse.target': 'Install into',
  'browse.noTarget': 'Pick an instance',
  'browse.install': 'Install',
  'browse.installFrom': 'Install from {src}',
  'browse.installing': 'Installing…',
  'browse.installed': 'Installed {n} file(s)',
  'browse.alreadyInstalled': 'Already installed',
  'browse.manualTitle': 'Get these from their page',
  'browse.needTarget': 'Create or pick an instance first.',
  'browse.packHint': 'Modpacks are installed as a new instance.',
  'browse.installPack': 'Install pack',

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
