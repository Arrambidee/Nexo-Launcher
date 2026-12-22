import { getLanguage, t, type StringKey } from './i18n'

/*
 * The Go side writes its messages in English. This turns them into the app's language before
 * they are shown: exact sentences, sentences with values in them, and network failures
 * (which get the same plain wording in every language). Unknown text is shown as it came.
 */

const exact: Record<string, string> = {
  // Instances and jobs
  'this instance is busy with another task, wait for it to finish': 'esta instancia está ocupada con otra tarea; espera a que termine',
  'close the game before changing this instance': 'cierra el juego antes de cambiar esta instancia',
  'choose a Minecraft version': 'elige una versión de Minecraft',
  'pick a Minecraft version': 'elige una versión de Minecraft',
  'instance not found': 'no se encontró la instancia',
  'this instance is not running': 'esta instancia no está abierta',
  'the game closed with an error: open the instance\'s Console tab to see why': 'el juego se cerró por un error: abre la pestaña Consola de la instancia para ver por qué',
  'use a PNG, JPG, WEBP or GIF image': 'usa una imagen PNG, JPG, WEBP o GIF',
  'Essential needs a mod loader (Fabric, Forge or NeoForge)': 'Essential necesita un cargador de mods (Fabric, Forge o NeoForge)',
  'nothing to install': 'no hay nada que instalar',
  'project not found': 'no se encontró el proyecto',
  // Launching
  'the official Minecraft Launcher was not found: install it from minecraft.net or set its path in Settings': 'no se encontró el launcher oficial de Minecraft: instálalo desde minecraft.net o indica su ruta en Ajustes',
  'close the official Minecraft Launcher first, then press Play again': 'cierra primero el launcher oficial de Minecraft y pulsa Jugar otra vez',
  'official launcher not found': 'no se encontró el launcher oficial',
  'sign in with Microsoft in Nexo to open a world or server directly': 'inicia sesión con Microsoft en Nexo para abrir un mundo o servidor directamente',
  'opening a world straight from the launcher needs Minecraft 1.20 or newer': 'abrir un mundo desde el launcher necesita Minecraft 1.20 o posterior',
  'write a server address, like play.example.net or play.example.net:25565': 'escribe la dirección de un servidor, como play.example.net o play.example.net:25565',
  'java is needed to run the loader installer': 'hace falta Java para ejecutar el instalador del cargador',
  // Account
  'sign in with your Microsoft account first (Account page)': 'primero inicia sesión con tu cuenta de Microsoft (página Cuenta)',
  'your sign-in expired: sign in again on the Account page': 'tu sesión caducó: inicia sesión de nuevo en la página Cuenta',
  'unknown account': 'cuenta desconocida',
  'that account is not saved on this PC any more': 'esa cuenta ya no está guardada en esta PC',
  'sign in first': 'primero inicia sesión',
  'this account wears the default skin': 'esta cuenta lleva la skin predeterminada',
  'skin not found': 'no se encontró la skin',
  'set the Azure client ID in Settings first': 'primero agrega el ID de cliente de Azure en Ajustes',
  'this Microsoft account does not own Minecraft: Java Edition': 'esta cuenta de Microsoft no tiene Minecraft: Java Edition',
  'sign-in was cancelled': 'se canceló el inicio de sesión',
  'the code expired, try again': 'el código caducó; inténtalo de nuevo',
  'Xbox Live sign-in returned no user': 'Xbox Live no devolvió ningún usuario',
  "Minecraft services refused the sign-in: Nexo's app is still waiting for Mojang's approval": 'los servicios de Minecraft rechazaron el inicio de sesión: la app de Nexo todavía espera la aprobación de Mojang',
  'this account has no Minecraft profile yet: open the official launcher once to pick a name': 'esta cuenta todavía no tiene perfil de Minecraft: abre una vez el launcher oficial para elegir un nombre',
  'the skin must be a PNG image': 'la skin debe ser una imagen PNG',
  'the skin PNG could not be read': 'no se pudo leer el PNG de la skin',
  'saved sign-in could not be read: sign in again': 'no se pudo leer la sesión guardada: inicia sesión de nuevo',
  'saved sign-in is damaged: sign in again': 'la sesión guardada está dañada: inicia sesión de nuevo',
  // Mods and packs
  'no compatible file for this Minecraft version and loader': 'no hay un archivo compatible con esta versión de Minecraft y este cargador',
  'the author only allows downloads from CurseForge: download it there and Nexo installs it from your Downloads folder': 'el autor solo permite descargarlo desde CurseForge: descárgalo ahí y Nexo lo instala desde tu carpeta de Descargas',
  'the author does not allow downloads from other apps; get it from the project page': 'el autor no permite descargas desde otras apps; consíguelo en la página del proyecto',
  'the author does not allow downloads from other apps: download the pack from its page, then use Import': 'el autor no permite descargas desde otras apps: descarga el modpack desde su página y luego usa Importar',
  'this is a CurseForge pack: add your CurseForge API key in Settings to install it': 'este modpack es de CurseForge: agrega tu clave de API de CurseForge en Ajustes para instalarlo',
  'no CurseForge API key configured': 'no hay una clave de API de CurseForge configurada',
  'this modpack has no versions': 'este modpack no tiene versiones',
  'this modpack version has no file': 'esta versión del modpack no tiene archivo',
  'this modpack has no files': 'este modpack no tiene archivos',
  'not a Modrinth .mrpack or CurseForge modpack .zip': 'no es un .mrpack de Modrinth ni un .zip de modpack de CurseForge',
  'from the other platform': 'es de la otra plataforma',
  'no download from an allowed host': 'no tiene descarga desde un sitio permitido',
  'file not found on CurseForge': 'no se encontró el archivo en CurseForge',
  'this folder has no nexo-instance.json or minecraftinstance.json; create an instance and drop the mods on it instead': 'esta carpeta no tiene nexo-instance.json ni minecraftinstance.json; mejor crea una instancia y suelta los mods en ella',
  'hash mismatch': 'el archivo descargado no coincide con el original',
  // Share codes
  'this is not a valid share code': 'este no es un código válido',
  'this is not a valid share code (it may be cut off: copy the whole code)': 'este no es un código válido (puede estar cortado: copia el código completo)',
  'this code was made by a newer Nexo: update Nexo to open it': 'este código se hizo con un Nexo más nuevo: actualiza Nexo para abrirlo',
  "CurseForge doesn't know this code: check it, or ask for a new one (codes last 7 days)": 'CurseForge no reconoce este código: revísalo o pide uno nuevo (duran 7 días)',
  'CurseForge did not say where the profile is': 'CurseForge no indicó dónde está el perfil',
  'the shared profile is too big': 'el perfil compartido es demasiado grande',
  'the shared profile has no manifest.json': 'el perfil compartido no tiene manifest.json',
  // Worlds and logs
  'already in this world': 'ya está en este mundo',
  'world not found': 'no se encontró el mundo',
  'empty launch log': 'el registro del último inicio está vacío',
  'not a log file': 'no es un archivo de registro',
}

const patterns: [RegExp, string][] = [
  [/^Essential has no version for (.+) with (.+)$/, 'Essential no tiene versión para $1 con $2'],
  [/^(.+) has no version for Minecraft (.+)$/, '$1 no tiene versión para Minecraft $2'],
  [/^unknown Minecraft version (.+)$/, 'versión de Minecraft desconocida: $1'],
  [/^unknown loader (.+)$/, 'cargador desconocido: $1'],
  [/^(.+) has no files?$/, '$1 no tiene archivos'],
  [/^(.+) is not in this instance$/, '$1 no está en esta instancia'],
  [/^image is too big \(max (\d+) MB\)$/, 'la imagen es demasiado grande (máximo $1 MB)'],
  [/^a skin must be 64×64 pixels \(this image is (.+)\)$/, 'una skin debe medir 64×64 píxeles (esta imagen mide $1)'],
  [/^the author does not allow downloads from other apps; get (.+) from the project page$/, 'el autor no permite descargas desde otras apps; consigue $1 en la página del proyecto'],
  [/^(.+): only \.jar mods and \.zip resource\/shader packs can be added$/, '$1: solo se pueden agregar mods .jar y paquetes .zip de recursos o shaders'],
  [/^Mojang has no (.+) runtime for (.+)$/, 'Mojang no ofrece $1 para $2'],
  [/^unexpected download address from CurseForge: (.+)$/, 'CurseForge dio una dirección de descarga inesperada: $1'],
  [/^(.+) is not valid JSON$/, '$1 está dañado (no es un JSON válido)'],
  [/^pack is for (.+), not Minecraft$/, 'el paquete es para $1, no para Minecraft'],
  [/^loader installer failed \(see (.+)\)$/, 'falló el instalador del cargador (mira $1)'],
  [/^installer finished but (.+) was not created \(see (.+)\)$/, 'el instalador terminó, pero no se creó $1 (mira $2)'],
  [/^CurseForge answered HTTP (\d+) for this code$/, 'CurseForge respondió HTTP $1 para este código'],
]

/** Openings of wrapped errors ("backup failed, nothing was changed: <cause>"). */
const wrappers: Record<string, string> = {
  'backup failed, nothing was changed': 'falló el respaldo y no se cambió nada',
  'could not add Essential': 'no se pudo agregar Essential',
  'installer download': 'descarga del instalador',
  'could not download the skin': 'no se pudo descargar la skin',
  'downloading the shared profile': 'descarga del perfil compartido',
  'the shared profile is not a zip': 'el perfil compartido no es un zip',
  'version list': 'lista de versiones',
  'writing config': 'no se pudo guardar la configuración',
  'curseforge search': 'búsqueda en CurseForge',
  'modrinth search': 'búsqueda en Modrinth',
}

const offline = /no such host|dial tcp|connection refused|connection reset|network is unreachable|i\/o timeout|context deadline exceeded|Client\.Timeout|TLS handshake/i

function translate(msg: string): string | null {
  if (offline.test(msg)) return t('error.network')
  const status = /^https?:\/\/([^/\s]+)\S*: HTTP (\d+)/.exec(msg)
  if (status) return t('error.http', { site: status[1], code: status[2] })
  if (getLanguage() !== 'es') return null
  if (exact[msg]) return exact[msg]
  for (const [re, out] of patterns) if (re.test(msg)) return msg.replace(re, out)
  const partial = /^(\d+) updated, (\d+) failed: (.+)$/s.exec(msg)
  if (partial) return `${partial[1]} actualizados, ${partial[2]} con error: ${partial[3].split('; ').map((m) => translate(m) ?? m).join('; ')}`
  // "<mod name>: <cause>": keep the name, translate the cause.
  const cut = msg.indexOf(': ')
  if (cut > 0) {
    const head = msg.slice(0, cut)
    const start = wrappers[head] ?? translate(head)
    const tail = translate(msg.slice(cut + 2))
    if (tail || start) return `${start ?? head}: ${tail ?? msg.slice(cut + 2)}`
  }
  return null
}

/** An error or reason from Go, in the app's language. */
export function goText(e: unknown): string {
  const raw = (e instanceof Error ? e.message : String(e ?? '')).replace(/^Error: /, '').trim()
  if (!raw) return t('common.error')
  const s = translate(raw) ?? raw
  // Go errors start in lower case; on screen they are sentences.
  return /^[a-záéíóúñ]+[ ,:]/.test(s) ? s.charAt(0).toUpperCase() + s.slice(1) : s
}

const jobs: Record<string, 'install' | 'prepare' | 'update' | 'start' | 'open'> = {
  Installing: 'install', Preparing: 'prepare', Updating: 'update', Starting: 'start', Opening: 'open',
}

/** A background job's title ("Installing X"), as running, done or failed. */
export function jobText(title: string, state: 'run' | 'done' | 'fail' = 'run'): string {
  const m = /^(\w+) (.+)$/s.exec(title)
  const kind = m && jobs[m[1]]
  if (!m || !kind) return state === 'done' ? `${title}: ${t('common.done')}` : title
  return t(`job.${kind}.${state}` as StringKey, { name: m[2] })
}
