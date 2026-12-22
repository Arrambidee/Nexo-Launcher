import '@fontsource-variable/rubik/index.css'
import '@fontsource-variable/jetbrains-mono/index.css'
import '@fontsource/jersey-15/400.css'
import '@fontsource-variable/archivo-narrow/index.css'
import './app.css'
import { mount } from 'svelte'
import App from './App.svelte'
import { setLanguage } from './lib/i18n'
import { applyLook } from './lib/look.svelte'
import { ui } from './lib/state.svelte'
import { GetConfig } from '../wailsjs/go/main/App'

// Another window is in front: endless animations stop (.away in app.css).
const away = (on: boolean) => document.documentElement.classList.toggle('away', on)
window.addEventListener('blur', () => away(true))
window.addEventListener('focus', () => away(false))

// Pick the saved language before anything is drawn (changing it reloads the window).
async function start() {
  try {
    const cfg = await GetConfig()
    setLanguage(cfg.language)
    applyLook(cfg)
    // After a language change, come back to the page that asked for it.
    const view = sessionStorage.getItem('nexo.view')
    sessionStorage.removeItem('nexo.view')
    if (view === 'settings') ui.view = 'settings'
  } catch {
    setLanguage('en')
  }
  return mount(App, { target: document.getElementById('app')! })
}

export default start()
