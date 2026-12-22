<p align="center">
  <img src="assets/banner.png" alt="Nexo Launcher" width="100%">
</p>

<a name="english"></a>
<h1 align="center">Nexo Launcher</h1>

<p align="center"><b>English</b> · <a href="#español">Español</a></p>

> **Status: beta.** [Download Nexo beta](https://github.com/Arrambidee/Nexo-Launcher/releases/latest) (Windows 10/11, no installer). You need a Microsoft account that owns Minecraft: Java Edition. Windows may warn that the app isn't signed yet: click **More info → Run anyway**.

**Nexo** is a light, clean Minecraft: Java Edition launcher for Windows that brings **Modrinth** and **CurseForge** together.

Search once, see everything from both sites, and install it into the same instance. No more jumping between apps to finish a modpack.

## Why Nexo?

- **Mods are split across two sites.** Some only live on Modrinth, others only on CurseForge. Nexo shows you both, side by side.
- **Launchers shouldn't slow your PC down.** The CurseForge app eats a lot of memory just by being open. Nexo is built to stay small and out of your way while you play.
- **Your packs, your way.** Import or export modpacks in the format your friends use, or as a plain folder.

## Planned features

### Universal search
- One search, sent to Modrinth and CurseForge in parallel.
- Results filtered by the instance's Minecraft version and loader.
- Each result is tagged **Modrinth**, **CurseForge** or **Both**; when a mod is on both, you pick the source.
- One-click install of the latest compatible file plus required dependencies.
- Mods, modpacks, resource packs and shaders.
- If a CurseForge author has disabled third-party downloads, Nexo never downloads the file itself: it lists those files with a **Download** button that opens each one on CurseForge, then spots the file in your Downloads folder (checked by its SHA-1) and installs it into the right instance, credited to the author. Works for single mods, modpacks and updates.

### Instances
- Any Minecraft version (release, snapshot, old) with any loader: Vanilla, Fabric, Quilt, Forge, NeoForge, even if it isn't installed yet. Nexo downloads what's missing.
- Java is downloaded automatically in the version each game version needs.
- Shared cache for libraries and assets, so instances don't duplicate hundreds of MB.
- Import existing CurseForge instances.
- Right-click an instance to configure it: change its Minecraft version, loader or loader version, and give it its own RAM.
- English and Spanish interface (Settings → Language).
- Optional **Essential** switch (off by default) when creating or configuring an instance: Nexo installs the Essential mod from Modrinth to play with friends. It runs inside the game, no other launcher.
- Logs tab per instance: game logs (live while playing) and crash reports, with errors highlighted. When the game crashes, Nexo keeps its console output in `crash-reports/`.
- Console tab: the game's output live while it runs. When the game crashes, Nexo explains the likely reason in plain words (missing or wrong mod versions, duplicates, wrong loader, memory, Java, graphics driver, the mod named in the crash report) and how to fix it, with links to search the missing mods.

### Installed mods
- List with source (Modrinth, CurseForge or Manual), enable/disable, delete.
- Drag and drop `.jar` files to add manual mods. Nexo tries to identify them on Modrinth/CurseForge by file fingerprint so they can be updated later.
- Filter button (funnel): all, updates, client only, server only, client + server. Also enabled / disabled. Click any column title (name, action, env, active) to sort by it, again to flip and an "Env" icon for where each mod runs (from Modrinth's client/server info, CurseForge's Client/Server tags, or the mod's own file).

### Modpacks: import and export
| Format | Import | Export |
| --- | --- | --- |
| CurseForge (`.zip`) | Yes | Yes |
| Modrinth (`.mrpack`) | Yes | Yes |
| Plain folder | Yes | Yes (local backup) |
| Nexo share code (text) | Yes | Yes |
| CurseForge app profile code | Yes | No (made in the CurseForge app) |

- **Mods are never redistributed.** Exported packs contain references, not the mod files. Every mod is downloaded from its official platform when the pack is imported, so it counts toward the author's downloads.
- **Mixed packs:** mods that don't come from the target platform (for example, a CurseForge mod in a `.mrpack`) are listed with a link to their page. Nexo downloads them from the original platform on import.
- **Plain folder** export is a local backup of your own instance, so it includes the files. It's not meant for sharing.
- **Manual mods** are only included if you choose to.
- **Share codes:** a Nexo code is one line of text with the instance's version, loader and mod references. Paste it in Instances → Import. Nothing is uploaded and it never expires; config files are not included. Profile codes from the CurseForge app (valid 7 days) can be pasted there too. Right-click an instance card to share or export it right away.

### Updates
- Update all at once or mod by mod.
- Cross-platform notice when a newer version of a mod exists on the other platform.
- Backup of the mods folder before updating.

### Accounts and launching
- **Microsoft login**: sign in with your own Microsoft account and launch the game directly. The Azure app was approved by Mojang for the Minecraft API on December 15, 2026.
- Several Microsoft accounts: add more and switch between them from the bottom-left corner.
- **Worlds tab:** each instance lists its worlds and the servers saved in the game. Play a world, or join a server saved in the game, and the game skips the title screen. Opening a world directly needs Minecraft 1.20+; servers work on any version. Needs Microsoft sign-in.
- **Project page:** click any search result to open its page inside Nexo: the author's description, gallery, details, links and every version (filter to the ones that fit your instance and install a specific one). The author and the original Modrinth / CurseForge pages are always credited and linked.
- **Data packs:** search Modrinth and CurseForge data packs and install them into one world (Worlds → Data packs → Add, or Browse → Data packs and pick the world). Author and page are shown; remove them from the same list.
- **Bridge mode** (fallback when you are not signed in): Nexo prepares the instance, creates a profile in the official Minecraft Launcher pointing to it and selects it. You press Play there. Sign-in happens once in the official launcher.
- Only official, owned accounts are supported.

### Skins and capes
- Skin library: save skins with a name and arm model, preview them in 3D (front and back) and click one to wear it.
- Choose which of your official capes is shown.
- Requires the Microsoft login (Minecraft profile API).

## CurseForge API key

CurseForge requires an API key. Keys are personal and can't be shared, so in Nexo:

- On first run you can paste **your own** key (free at [console.curseforge.com](https://console.curseforge.com)).
- Without a key, Nexo still works with Modrinth only.
- An official third-party key has been requested; if approved, it will ship with the app.
- Builds can use a small proxy ([proxy/](proxy/README.md), a Cloudflare Worker) that keeps the key on the server, so the key is never inside the .exe.

## Roadmap

- [x] Concept and feature plan
- [x] CurseForge API key (personal)
- [x] Azure app registration
- [x] Mojang Minecraft API approval
- [ ] Official CurseForge third-party key (requested)
- [x] Universal search (Modrinth + CurseForge)
- [x] Instances: versions, loaders, Java, shared cache
- [x] Bridge mode with the official launcher
- [x] Installed mods + manual mods
- [x] Modpack import/export
- [x] Updates and cross-platform notices
- [x] Microsoft login and direct launch (tested with a real account)
- [x] Skins and capes (skin upload tested with a real account)

## Disclaimer

Nexo Launcher is a personal, non-commercial project. It is not affiliated with Mojang, Microsoft, Modrinth or CurseForge/Overwolf. Minecraft is a trademark of Mojang Studios.

---

## Español

<p align="center"><a href="#english">English</a> · <b>Español</b></p>

> **Estado: beta.** [Descarga Nexo beta](https://github.com/Arrambidee/Nexo-Launcher/releases/latest) (Windows 10/11, sin instalador). Necesitas una cuenta de Microsoft que tenga Minecraft: Java Edition. Windows puede avisar que la app aún no está firmada: da clic en **Más información → Ejecutar de todas formas**.

**Nexo** es un launcher ligero y limpio de Minecraft: Java Edition para Windows que junta **Modrinth** y **CurseForge**.

Buscas una vez, ves todo lo de los dos sitios y lo instalas en la misma instancia. Se acabó brincar entre apps para terminar un modpack.

## ¿Por qué Nexo?

- **Los mods están repartidos en dos sitios.** Algunos solo están en Modrinth y otros solo en CurseForge. Nexo te muestra los dos, lado a lado.
- **Un launcher no debería alentar tu PC.** La app de CurseForge consume mucha memoria solo por estar abierta. Nexo está hecho para ser pequeño y no estorbar mientras juegas.
- **Tus packs, a tu manera.** Importa o exporta modpacks en el formato que usan tus amigos, o como una carpeta normal.

## Funciones planeadas

### Buscador universal
- Una búsqueda que se manda a Modrinth y CurseForge en paralelo.
- Resultados filtrados por la versión y el loader de la instancia.
- Cada resultado lleva la etiqueta **Modrinth**, **CurseForge** o **Ambos**; si está en las dos, tú eliges la fuente.
- Instalación en un clic del archivo compatible más reciente y sus dependencias obligatorias.
- Mods, modpacks, resource packs y shaders.
- Si un autor de CurseForge desactivó las descargas de terceros, Nexo nunca baja el archivo por su cuenta: muestra esos archivos con un botón **Descargar** que abre cada uno en CurseForge, luego detecta el archivo en tu carpeta de Descargas (comprobado por su SHA-1) y lo instala en la instancia correcta, con crédito al autor. Funciona para mods sueltos, modpacks y actualizaciones.

### Instancias
- Cualquier versión de Minecraft (release, snapshot, viejas) con cualquier loader: Vanilla, Fabric, Quilt, Forge o NeoForge, aunque no la tengas instalada. Nexo baja lo que falte.
- Java se baja solo, en la versión que pide cada versión del juego.
- Caché compartida de librerías y assets para no duplicar cientos de MB.
- Importar instancias existentes de CurseForge.
- Clic derecho en una instancia para configurarla: cambiar la versión de Minecraft, el loader o su versión, y darle su propia RAM.
- Interfaz en inglés y español (Ajustes → Idioma).
- Interruptor opcional de **Essential** (apagado por defecto) al crear o configurar una instancia: Nexo instala el mod Essential desde Modrinth para jugar con amigos. Funciona dentro del juego, sin otro launcher.
- Pestaña de logs en cada instancia: logs del juego (en vivo mientras juegas) y reportes de crasheo, con los errores resaltados. Si el juego crashea, Nexo guarda lo que imprimió en `crash-reports/`.
- Pestaña de consola: lo que imprime el juego, en vivo mientras juegas. Si el juego crashea, Nexo explica con palabras simples la causa probable (mods faltantes o con versión equivocada, duplicados, loader equivocado, memoria, Java, driver de video, el mod que señala el crash report) y cómo arreglarlo, con enlaces para buscar los mods que faltan.

### Mods instalados
- Lista con origen (Modrinth, CurseForge o Manual), activar/desactivar y borrar.
- Arrastra archivos `.jar` para agregar mods manuales. Nexo intenta identificarlos en Modrinth/CurseForge por su huella de archivo para poder actualizarlos después.
- Botón de filtro (embudo): todos, con actualización, solo cliente, solo servidor, cliente + servidor. También activados / desactivados. Haz clic en el título de una columna (nombre, acción, entorno, activo) para ordenar por ella, otra vez para invertir y un ícono de entorno para dónde funciona cada mod (sale de los datos de Modrinth, de las etiquetas Client/Server de CurseForge o del propio archivo del mod).

### Modpacks: importar y exportar
| Formato | Importar | Exportar |
| --- | --- | --- |
| CurseForge (`.zip`) | Sí | Sí |
| Modrinth (`.mrpack`) | Sí | Sí |
| Carpeta normal | Sí | Sí (respaldo local) |
| Código de Nexo (texto) | Sí | Sí |
| Código de perfil de la app de CurseForge | Sí | No (se crea en la app de CurseForge) |

- **Nunca se redistribuyen mods.** Los packs exportados llevan referencias, no los archivos de los mods. Cada mod se baja de su plataforma oficial al importar el pack, para que cuente como descarga del autor.
- **Packs mixtos:** los mods que no son de la plataforma destino (por ejemplo, un mod de CurseForge en un `.mrpack`) van en una lista con el link a su página. Nexo los baja de su plataforma original al importar.
- **Carpeta normal:** es un respaldo local de tu propia instancia, por eso incluye los archivos. No es para compartir.
- **Mods manuales:** se incluyen solo si tú lo eliges.
- **Códigos para compartir:** un código de Nexo es una línea de texto con la versión, el loader y las referencias de los mods de la instancia. Se pega en Instancias → Importar. No se sube nada y nunca caduca; no incluye archivos de configuración. Ahí también se pueden pegar los códigos de perfil de la app de CurseForge (duran 7 días). Con clic derecho en una instancia puedes compartirla o exportarla directo.

### Actualizaciones
- Actualizar todo de golpe o mod por mod.
- Aviso cuando un mod tiene una versión más nueva en la otra plataforma.
- Respaldo de la carpeta de mods antes de actualizar.

### Cuentas y lanzamiento
- **Login de Microsoft**: inicias sesión con tu propia cuenta de Microsoft y el juego abre directo. Mojang aprobó la app de Azure para la API de Minecraft el 15 de diciembre de 2026.
- Varias cuentas de Microsoft: agrega más y cambia entre ellas desde la esquina de abajo a la izquierda.
- **Pestaña Mundos:** cada instancia muestra sus mundos y los servidores guardados en el juego. Juega un mundo, o entra a un servidor que tengas guardado en el juego, y el juego se salta la pantalla de inicio. Abrir un mundo directo necesita Minecraft 1.20 o más nuevo; los servidores funcionan en cualquier versión. Necesita sesión de Microsoft.
- **Página del proyecto:** haz clic en cualquier resultado para abrir su página dentro de Nexo: la descripción del autor, galería, detalles, enlaces y todas las versiones (filtra las que sirven para tu instancia e instala una en específico). Siempre se da crédito al autor y se enlazan las páginas originales de Modrinth / CurseForge.
- **Data packs:** busca data packs de Modrinth y CurseForge e instálalos en un mundo (Mundos → Data packs → Agregar, o Explorar → Data packs y elige el mundo). Se ve el autor y la página; se quitan desde la misma lista.
- **Modo puente** (si no has iniciado sesión): Nexo prepara la instancia, crea un perfil en el launcher oficial de Minecraft que apunta a ella y lo deja seleccionado. Tú le das Play ahí. El inicio de sesión se hace una sola vez en el launcher oficial.
- Solo se admiten cuentas oficiales con el juego comprado.

### Skins y capas
- Biblioteca de skins: guarda skins con nombre y modelo de brazos, velas en 3D (por delante y por detrás) y haz clic en una para ponértela.
- Elegir cuál de tus capas oficiales se muestra.
- Requiere el login de Microsoft (API de perfiles de Minecraft).

## API key de CurseForge

CurseForge pide una API key. Las keys son personales y no se pueden compartir, así que en Nexo:

- La primera vez puedes pegar **tu propia** key (gratis en [console.curseforge.com](https://console.curseforge.com)).
- Sin key, Nexo funciona solo con Modrinth.
- Se pidió una key oficial para apps de terceros; si la aprueban, vendrá incluida en la app.
- Las builds pueden usar un pequeño proxy ([proxy/](proxy/README.md), un Cloudflare Worker) que guarda la key en el servidor, así la key nunca va dentro del .exe.

## Roadmap

- [x] Concepto y plan de funciones
- [x] API key de CurseForge (personal)
- [x] Registro de la app en Azure
- [x] Aprobación de Mojang para la API de Minecraft
- [ ] Key oficial de CurseForge para terceros (solicitada)
- [x] Buscador universal (Modrinth + CurseForge)
- [x] Instancias: versiones, loaders, Java, caché compartida
- [x] Modo puente con el launcher oficial
- [x] Mods instalados + mods manuales
- [x] Importar/exportar modpacks
- [x] Actualizaciones y avisos entre plataformas
- [x] Login de Microsoft y lanzamiento directo (probado con una cuenta real)
- [x] Skins y capas (subida de skin probada con una cuenta real)

## Aviso

Nexo Launcher es un proyecto personal y sin fines comerciales. No está afiliado a Mojang, Microsoft, Modrinth ni CurseForge/Overwolf. Minecraft es una marca registrada de Mojang Studios.
