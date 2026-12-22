import { ExportInstance, RevealFile } from '../../wailsjs/go/main/App'
import { t } from './i18n'
import { goText } from './gotext'
import { toast } from './state.svelte'

/**
 * Exports an instance as "mrpack", "curseforge" or "folder" (Windows asks where to save).
 * Returns true when a file was written, false when the user cancelled or it failed.
 */
export async function exportInstance(id: string, format: string): Promise<boolean> {
  try {
    const res = await ExportInstance(id, format)
    if (!res) return false
    if (format === 'folder') toast(t('pack.backupDone'), 'ok')
    else toast(t('pack.exported', { ref: res.referenced, ext: res.external }), 'ok')
    if (res.left.length > 0) toast(t('pack.left', { names: res.left.join(', ') }), 'info')
    RevealFile(res.path)
    return true
  } catch (e) {
    toast(goText(e), 'err')
    return false
  }
}
